// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | DUAL-TRANSPORT MCP SERVER & WEB HUD    | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/bridge_mcp.go                                            | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.bridge_mcp                                                            | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 3 - Dual-Transport MCP Server, REST API & Companion HUD           | || [M.2] LAYER     ||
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
// || | @role          Expose Stdio MCP (PC Control Center), HTTP /mcp (Phone), Bidirectional REST API & Web HUD        | || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | JSON-RPC 2.0 + net/http with constant-time Bearer auth       | || [M.5] PROFILE   ||
// || | @scale         O(1) JSON-RPC dispatch + bounded 320 KiB HTTP request body ceilings                              | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:bridge class:go_metadata.pkg schema_tier:standard layer:3 zero_deps:true cgo:false        | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: substrate/airlock, types | out: Stdio MCP, :8777 HTTP /mcp, REST API & Web HUD               | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Asymmetric MCP Tools: 12 on OriginLocalPC (--stdio), 7 phone-safe on OriginRemotePhone.       | || [M.6] INVAR 2   ||
// || |                3. Zero remote /apply or /approve HTTP routes; constant-time Bearer auth on remote calls.        | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Malachi 3:1                                                                                    : || [Z:-1] KJV (0)  ||
// ||   :   "Behold, I will send my messenger, and he shall prepare the way before me: and the LORD, whom ye seek,      : || [Z:-1] KJV_TXT  ||
// ||   :   shall suddenly come to his temple, even the messenger of the covenant, whom ye delight in: behold, he       : || [Z:-1] KJV_TXT2 ||
// ||   :   shall come, saith the LORD of hosts." [C95.36[-00--]]                                                       : || [Z:-1] KJV_TXT3 ||
// ||   : @scripture_web Malachi 2:7                                                                                    : || [Z:-1] WEB (+1) ||
// ||   :   "For the priest's lips should keep knowledge, and they should seek the law at his mouth; for he is the      : || [Z:-1] WEB_TXT  ||
// ||   :   messenger of Yahweh of Armies." [C95.25[--++0]]                                                             : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C95.36[-00--]] (Malachi 3:1) | [C95.25[--++0]] (Malachi 2:7) dual-witness anchor              : || [Z:-1] ANCHOR   ||
// ||   : @principle     A faithful messenger keeps asymmetric PC and phone gates cleanly bounded on every channel.     : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:800cd0317c7fe4b200883821:8d26e364e122b33825a6fee31cbaef2e1a8df995c1f370f5      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Gives Silas native MCP tools on the PC IDE while serving your phone a live Web HUD   : || [M.8] HUMAN     ||
// ||   :     and API on faithnet.lan:8777 (or tunnel) without exposing PC-final keys or raw shell execution pipes.     : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Implements MCP JSON-RPC 2.0 (2025-03-26) over auto-framed Stdio JSONL /        : || [M.8] INTERMED  ||
// ||   :     Content-Length plus Streamable HTTP `/mcp`, bidirectional REST routes, and Gemini Live token minting.     : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep `net/http` bridge enforcing strict 12-vs-7 asymmetric tool   : || [M.8] ENGINE    ||
// ||   :     manifests, bounded 320 KiB bodies, constant-time Bearer auth, and Block 4 executable 16B Proof Sheet.     : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | MCP Bridge Intake & Schemas    | [Z:+1] OPEN       || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-3 MCP bridge & HUD pins & PODs (`substrate/bridge_mcp.go`).  | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Pure Go stdlib imports only (net/http, json, bufio, os, time).       | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & Corridor     : Rev 5, `ModuleIDBridgeMCP`, JSON-RPC codes, 12-vs-7 tool counts.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `MCPRequest`, `MCPResponse`, `MCPError`, tools & 16B Proof Sheet.    | || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Opens `substrate/bridge_mcp.go` Layer-3 Stdio MCP, Streamable HTTP /mcp, REST API & Companion HUD.  | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and anchors `package substrate` cleanly inside Block 2 O.1.             | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Wraps `airlock.go` with asymmetric 12-PC vs 7-phone tool manifests and bounded HTTP bodies.         | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File substrate/bridge_mcp.go serves Stdio MCP, HTTP /mcp, REST API & the Companion Web HUD.                       // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go 1.26 stdlib packages (`net/http`, `encoding/json`, `bufio`, `os`, `time`).      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Runs both PC Stdio MCP and phone HTTP companion server without external web frameworks or CGO.      | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Caps HTTP bodies at 320 KiB and enforces constant-time Bearer token auth on every remote route.     | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "bufio"                                                                                                          // | || [O.2] STD_BUFIO ||
    "bytes"                                                                                                          // | || [O.2] STD_BYTES ||
    "encoding/json"                                                                                                  // | || [O.2] STD_JSON  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "net/http"                                                                                                       // | || [O.2] STD_HTTP  ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "strconv"                                                                                                        // | || [O.2] STD_STRC  ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
    "time"                                                                                                           // | || [O.2] STD_TIME  ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, JSON-RPC Codes, Asymmetric Counts & Corridor Pins | Z=0 PINS ]---------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks Rev 5, `ModuleIDBridgeMCP`, MCP protocol rev, JSON-RPC error codes & 12-vs-7 tool pins.       | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees asymmetric PC-vs-Phone tool parity and 320 KiB body ceilings statically before serving.  | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyBridgeMCPCalipers()` inside Block 4.        | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: ABI Revision, JSON-RPC Protocol Pins & Diagnostic Codes ([MIN/REQ]) ]------------------------------ | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Logical Anchor, MCP Protocol, Asymmetric Counts & Diagnostic Pins ] - - - - - - - - - - -  | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDBridgeMCP is the movement-resilient logical ID for substrate/bridge_mcp.                              // | || [O.3] DOC_MID   ||
    ModuleIDBridgeMCP string = "cog.agent.tools.cpi_si_cli.bridge_mcp"                                             // ==| || [PIN] MOD_ID    ||
    // mcpServerName..mcpToolCountRemotePhone pin JSON-RPC 2.0 MCP server and asymmetric limits.                     // | || [O.3] DOC_MCP   ||
    mcpServerName           = "cpisi-airlock-control-center"                                                         // | || [PIN] MCP_NAME  ||
    mcpDefaultProtocolVer   = "2025-03-26"                                                                           // | || [PIN] MCP_VER   ||
    maxMCPHTTPBodyBytes     = 320 * 1024                                                                           // ==| || [PIN] BODY320   ||
    mcpErrParse             = -32700                                                                                 // | || [ERR] RPC_PRS   ||
    mcpErrInvalidRequest    = -32600                                                                                 // | || [ERR] RPC_REQ   ||
    mcpErrMethodNotFound    = -32601                                                                                 // | || [ERR] RPC_MTH   ||
    mcpErrInvalidParams     = -32602                                                                                 // | || [ERR] RPC_PRM   ||
    mcpErrInternal          = -32603                                                                                 // | || [ERR] RPC_INT   ||
    mcpSessionHeaderName    = "Mcp-Session-Id"                                                                       // | || [PIN] HDR_SID   ||
    mcpContentTypeJSON      = "application/json; charset=utf-8"                                                      // | || [PIN] CT_JSON   ||
    mcpToolCountLocalPC     = 12                                                                                   // ==| || [PIN] PC_12     ||
    mcpToolCountRemotePhone = 7                                                                                    // ==| || [PIN] PH_7      ||
    // BridgeMCPInterfaceRev..BridgeMCPErrTripwire lock the canonical Rev-5 corridor & fault codes.                  // | || [O.3] DOC_REV   ||
    BridgeMCPInterfaceRev uint32 = 5                                                                               // ==| || [PIN] REV=5     ||
    BridgeMCPWordMinBits  uint32 = 16                                                                                // | || [PIN] W_MIN=16  ||
    BridgeMCPWordMaxBits  uint32 = 64                                                                                // | || [PIN] W_MAX=64  ||
    BridgeMCPTritMinLanes uint32 = 8                                                                                 // | || [PIN] T_MIN=8   ||
    BridgeMCPTritMaxLanes uint32 = 32                                                                                // | || [PIN] T_MAX=32  ||
    BridgeMCPFallbackMin  uint32 = 16                                                                                // | || [PIN] MIN_CAP   ||
    BridgeMCPIdealCap     uint32 = 64                                                                                // | || [DFLT] IDEAL=64 ||
    BridgeMCPMaxCap       uint32 = 256                                                                               // | || [PIN] MAX_CAP   ||
    BridgeMCPBufferCap    uint32 = BridgeMCPIdealCap                                                                 // | || [DFLT] BUF_CAP  ||
    BridgeMCPErrOk        uint16 = 0                                                                                 // | || [ERR] OK=0      ||
    BridgeMCPErrFault     uint16 = 1                                                                                 // | || [ERR] FAULT=1   ||
    BridgeMCPErrTripwire  uint16 = 2                                                                               // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: JSON-RPC 2.0 Wire Schemas, FlightCard & 16B Proof Sheet | Z=0 ONTOLOGY ]-------------------------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `MCPRequest`, `MCPResponse`, `MCPError`, tool/resource PODs & 16B `BridgeMCPProofSheet`.   | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps JSON-RPC 2.0 wire envelopes and MCP schema types cleanly decoupled from transport handlers.   | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Pure Go wire structs and T4 enums with zero socket I/O inside Block 2.                              | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: MCP Wire Structs, T4 Enums, Flight Card & 16B Proof Sheet ([STD]) ]-------------------------------- | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: JSON-RPC Structs, T4 Enums, Flight Card & Proof Sheet ] - - - - - - - - - - - - - - - - -  | || [GRP] O.4.1.a   ||
// MCPRequest models one incoming JSON-RPC 2.0 request or notification.                                              // | || [O.4] DOC_REQ   ||
type MCPRequest struct {                                                                                             // | || [O.4] TYPE_REQ  ||
    JSONRPC string          `json:"jsonrpc"`                                                                         // | || [POD] REQ_VER   ||
    ID      json.RawMessage `json:"id,omitempty"`                                                                    // | || [POD] REQ_ID    ||
    Method  string          `json:"method"`                                                                          // | || [POD] REQ_MTH   ||
    Params  json.RawMessage `json:"params,omitempty"`                                                                // | || [POD] REQ_PRM   ||
}                                                                                                                    // | || [POD] REQ_END   ||
// MCPResponse models one outgoing JSON-RPC 2.0 result or error envelope.                                            // | || [O.4] DOC_RESP  ||
type MCPResponse struct {                                                                                            // | || [O.4] TYPE_RESP ||
    JSONRPC string          `json:"jsonrpc"`                                                                         // | || [POD] RSP_VER   ||
    ID      json.RawMessage `json:"id,omitempty"`                                                                    // | || [POD] RSP_ID    ||
    Result  any             `json:"result,omitempty"`                                                                // | || [POD] RSP_RES   ||
    Error   *MCPError       `json:"error,omitempty"`                                                                 // | || [POD] RSP_ERR   ||
}                                                                                                                    // | || [POD] RSP_END   ||
// MCPError models a standard JSON-RPC 2.0 error object.                                                             // | || [O.4] DOC_MERR  ||
type MCPError struct {                                                                                               // | || [O.4] TYPE_MERR ||
    Code    int    `json:"code"`                                                                                     // | || [POD] ERR_CODE  ||
    Message string `json:"message"`                                                                                  // | || [POD] ERR_MSG   ||
}                                                                                                                    // | || [POD] ERR_END   ||
type mcpToolDef struct {                                                                                             // | || [O.4] TYPE_TD   ||
    Name        string         `json:"name"`                                                                         // | || [POD] TD_NAME   ||
    Description string         `json:"description"`                                                                  // | || [POD] TD_DESC   ||
    InputSchema map[string]any `json:"inputSchema"`                                                                  // | || [POD] TD_SCH    ||
}                                                                                                                    // | || [POD] TD_END    ||
type mcpTextContent struct {                                                                                         // | || [O.4] TYPE_TC   ||
    Type string `json:"type"`                                                                                        // | || [POD] TC_TYPE   ||
    Text string `json:"text"`                                                                                        // | || [POD] TC_TEXT   ||
}                                                                                                                    // | || [POD] TC_END    ||
type mcpCallResult struct {                                                                                          // | || [O.4] TYPE_CR   ||
    Content           []mcpTextContent `json:"content"`                                                              // | || [POD] CR_CONT   ||
    StructuredContent any              `json:"structuredContent,omitempty"`                                          // | || [POD] CR_STR    ||
    IsError           bool             `json:"isError,omitempty"`                                                    // | || [POD] CR_ERR    ||
}                                                                                                                    // | || [POD] CR_END    ||
type mcpResourceDef struct {                                                                                         // | || [O.4] TYPE_RD   ||
    URI         string `json:"uri"`                                                                                  // | || [POD] RD_URI    ||
    Name        string `json:"name"`                                                                                 // | || [POD] RD_NAME   ||
    Description string `json:"description"`                                                                          // | || [POD] RD_DESC   ||
    MimeType    string `json:"mimeType"`                                                                             // | || [POD] RD_MIME   ||
}                                                                                                                    // | || [POD] RD_END    ||
type memHTTPWriter struct {                                                                                          // | || [O.4] TYPE_MHW  ||
    header http.Header                                                                                               // | || [POD] MHW_HDR   ||
    code   int                                                                                                       // | || [POD] MHW_CODE  ||
    body   bytes.Buffer                                                                                              // | || [POD] MHW_BODY  ||
}                                                                                                                    // | || [POD] MHW_END   ||
// BridgeMCPStatusCode models Quad-State T4 verdicts for substrate/bridge_mcp preflight gates.                       // | || [O.4] DOC_SC    ||
type BridgeMCPStatusCode int8                                                                                        // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    BridgeMCPStatusHalt     BridgeMCPStatusCode = -2                                                                 // | || [NULL] HALT     ||
    BridgeMCPStatusRollback BridgeMCPStatusCode = -1                                                                 // | || [-1] ROLLBACK   ||
    BridgeMCPStatusAwait    BridgeMCPStatusCode = 0                                                                  // | || [0] AWAIT       ||
    BridgeMCPStatusProceed  BridgeMCPStatusCode = 1                                                                // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// BridgeMCPFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                           // | || [O.4] DOC_FC    ||
type BridgeMCPFlightCard struct {                                                                                    // | || [O.4] FC_DEF    ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    DarCode   uint32                                                                                                 // | || [POD] DAR       ||
    MacroCPI  int8                                                                                                   // | || [POD] MACRO     ||
    MicroSI   int8                                                                                                   // | || [POD] MICRO     ||
    Reserved  uint16                                                                                                 // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// BridgeMCPProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                        // | || [O.4] DOC_PS    ||
type BridgeMCPProofSheet struct {                                                                                    // | || [O.4] PS_DEF    ||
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
// ErrBridgeMCPPrecondition signals a rejected bridge_mcp commit or halt [E-BRG-0601..0602].                         // | || [O.4] DOC_ERR   ||
var ErrBridgeMCPPrecondition = errors.New("substrate/bridge_mcp precondition or proof sheet failed")                 // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Defines the asymmetric PC (12 tools) vs phone (7 tools) MCP contract before serving.   : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Keeps JSON-RPC 2.0 structs, 320 KiB body caps, and tool schemas purely           : || [O.5] INTERMED  ||
// ||   :   declarative in Block 2 while Stdio/HTTP dispatchers, REST routes, and the Web HUD live inside Block 3.      : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-3 dual-transport MCP intake aligned with                 : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` and Track 0 T4 polarity ahead of Block 4 calipers and Block 5 Flight Card execution.       : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=true | read_only=false | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Dual-Transport MCP Server & Web HUD       | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] MCP Catalog/RPC | [B.2] Stdio/HTTP/HUD | [B.3] Protocol | [B.4] WHY/Contr.   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Zero-dep Layer-3 Stdio MCP, Streamable HTTP /mcp, REST API & Companion Web HUD.         | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   MCP Catalog & RPC    : 12-PC vs 7-phone tool catalog, resources & `HandleMCPRequest`.        | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Stdio, HTTP & HUD    : Framed Stdio server, authenticated HTTP mux, REST routes & Web HUD.   | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector    : `BridgeMCPProtocolStatus` mapping `*MCPResponse` onto T4 polarity.    | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY     : Asymmetric origin-gated MCP Y-Space free of test/main leakage.        | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Asymmetric MCP Catalog & JSON-RPC 2.0 Dispatcher | Z=0 MCP_RPC ]------------------------------+ || [B.1] MCP_RPC   ||
// || | DOC: WHAT - Exposes 12 PC tools vs 7 phone-safe tools, 3 resources & origin-gated `HandleMCPRequest` dispatch.  | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Hard-blocks PC-only apply/approve tools from remote phone origins with audit log entries.           | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Enforces JSON-RPC 2.0 (`2025-03-26` & `2024-11-05`) over zero-dep `encoding/json` envelopes.        | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Asymmetric Tool/Resource Definitions & Request Dispatcher ([MIN/REQ]) ]---------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: 12-vs-7 Tool Manifest, Resources & JSON-RPC Dispatch ] - - - - - - - - - - - - - - - - - - | || [GRP] B.1.1.a   ||
func mcpToolsForOrigin(origin string) []mcpToolDef {                                                                 // | || [B.1] FN_MTFO   ||
    strProp := func(desc string) map[string]any {                                                                    // | || [B.1] MT_SP1    ||
        return map[string]any{"type": "string", "description": desc}                                                 // | || [B.1] MT_SP2    ||
    }                                                                                                                // | || [B.1] MT_SPE    ||
    phoneSafe := []mcpToolDef{                                                                                       // | || [B.1] MT_PS     ||
        {                                                                                                            // | || [B.1] MT_T1     ||
            Name:        "cpisi_bridge_status",                                                                      // | || [B.1] MT_T1N    ||
            Description: "Inspect Phone <-> PC T4 Airlock queue counts, host RAM headroom, " +                       // | || [B.1] MT_T1D1   ||
                "safe allowlist verbs, and bridge posture.",                                                         // | || [B.1] MT_T1D2   ||
            InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},                           // | || [B.1] MT_T1S    ||
        },                                                                                                           // | || [B.1] MT_T1E    ||
        {                                                                                                            // | || [B.1] MT_T2     ||
            Name:        "cpisi_phone_pass_through",                                                                 // | || [B.1] MT_T2N    ||
            Description: "Tier 1 (+1:CLEAR): Send a Light-IDE doc, plan, or note unhindered " +                      // | || [B.1] MT_T2D1   ||
                "into _PHONE_REVIEW/docs_and_plans/ and scratchpads/active/.",                                       // | || [B.1] MT_T2D2   ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_T2S    ||
                "type": "object",                                                                                    // | || [B.1] MT_T2S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_T2S2   ||
                    "title":     strProp("Short doc or note title"),                                                 // | || [B.1] MT_T2S3   ||
                    "body":      strProp("Markdown plan, note, or voice transcript"),                                // | || [B.1] MT_T2S4   ||
                    "device_id": strProp("Optional mobile device label"),                                            // | || [B.1] MT_T2S5   ||
                },                                                                                                   // | || [B.1] MT_T2S6   ||
                "required": []string{"body"},                                                                        // | || [B.1] MT_T2S7   ||
            },                                                                                                       // | || [B.1] MT_T2SE   ||
        },                                                                                                           // | || [B.1] MT_T2E    ||
        {                                                                                                            // | || [B.1] MT_T3     ||
            Name:        "cpisi_phone_gated_action",                                                                 // | || [B.1] MT_T3N    ||
            Description: "Tier 2 (0:CATCH): Run a Ring-1 safe workspace verb or simple additive " +                  // | || [B.1] MT_T3D1   ||
                "install, or queue a Ring-2 PC escalation ticket. Ring-3 Zero-Brick hard-blocks.",                   // | || [B.1] MT_T3D2   ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_T3S    ||
                "type": "object",                                                                                    // | || [B.1] MT_T3S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_T3S2   ||
                    "action_verb": strProp("Workspace verb (status, watchman, bridge-sync)"),                        // | || [B.1] MT_T3S3   ||
                    "cmd_args": map[string]any{                                                                      // | || [B.1] MT_T3S4   ||
                        "type":        "array",                                                                      // | || [B.1] MT_T3S5   ||
                        "items":       map[string]any{"type": "string"},                                             // | || [B.1] MT_T3S6   ||
                        "description": "Optional argv for additive installs or escalated PC cmds",                   // | || [B.1] MT_T3S7   ||
                    },                                                                                               // | || [B.1] MT_T3S8   ||
                    "title":     strProp("Optional summary for gated ticket"),                                       // | || [B.1] MT_T3S9   ||
                    "rationale": strProp("Why this action is requested"),                                            // | || [B.1] MT_T3S10  ||
                    "device_id": strProp("Optional mobile device label"),                                            // | || [B.1] MT_T3S11  ||
                },                                                                                                   // | || [B.1] MT_T3S12  ||
            },                                                                                                       // | || [B.1] MT_T3SE   ||
        },                                                                                                           // | || [B.1] MT_T3E    ||
        {                                                                                                            // | || [B.1] MT_T4     ||
            Name:        "cpisi_phone_stage_change",                                                                 // | || [B.1] MT_T4N    ||
            Description: "Tier 3 (0:AWAIT): Stage a phone script or modified repo file copy " +                      // | || [B.1] MT_T4D1   ||
                "into _PHONE_REVIEW/<target_path> with base_sha256 lock; " +                                         // | || [B.1] MT_T4D2A  ||
                "live repo stays untouched.",                                                                        // | || [B.1] MT_T4D2B  ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_T4S    ||
                "type": "object",                                                                                    // | || [B.1] MT_T4S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_T4S2   ||
                    "target_path":      strProp("Repo-relative target path"),                                        // | || [B.1] MT_T4S3   ||
                    "proposed_content": strProp("Full proposed file content"),                                       // | || [B.1] MT_T4S4   ||
                    "title":            strProp("Short change summary"),                                             // | || [B.1] MT_T4S5   ||
                    "rationale":        strProp("Why this change is proposed"),                                      // | || [B.1] MT_T4S6   ||
                    "device_id":        strProp("Optional mobile device label"),                                     // | || [B.1] MT_T4S7   ||
                },                                                                                                   // | || [B.1] MT_T4S8   ||
                "required": []string{"target_path", "proposed_content"},                                             // | || [B.1] MT_T4S9   ||
            },                                                                                                       // | || [B.1] MT_T4SE   ||
        },                                                                                                           // | || [B.1] MT_T4E    ||
        {                                                                                                            // | || [B.1] MT_T5     ||
            Name:        "cpisi_phone_poll_outbox",                                                                  // | || [B.1] MT_T5N    ||
            Description: "Read outbound PC -> Phone cards, build receipts, and staged verdicts.",                    // | || [B.1] MT_T5D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_T5S    ||
                "type": "object",                                                                                    // | || [B.1] MT_T5S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_T5S2   ||
                    "unacked_only": map[string]any{                                                                  // | || [B.1] MT_T5S3   ||
                        "type": "boolean", "description": "Only return unacknowledged cards",                        // | || [B.1] MT_T5S4   ||
                    },                                                                                               // | || [B.1] MT_T5S5   ||
                    "limit": map[string]any{                                                                         // | || [B.1] MT_T5S6   ||
                        "type": "integer", "description": "Max cards to return (default 25)",                        // | || [B.1] MT_T5S7   ||
                    },                                                                                               // | || [B.1] MT_T5S8   ||
                },                                                                                                   // | || [B.1] MT_T5S9   ||
            },                                                                                                       // | || [B.1] MT_T5SE   ||
        },                                                                                                           // | || [B.1] MT_T5E    ||
        {                                                                                                            // | || [B.1] MT_T6     ||
            Name:        "cpisi_phone_ack_outbox",                                                                   // | || [B.1] MT_T6N    ||
            Description: "Tier 1 (+1:CLEAR): Acknowledge receipt of a PC -> Phone outbox card.",                     // | || [B.1] MT_T6D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_T6S    ||
                "type": "object",                                                                                    // | || [B.1] MT_T6S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_T6S2   ||
                    "outbox_id": strProp("Outbox message ID to acknowledge"),                                        // | || [B.1] MT_T6S3   ||
                    "device_id": strProp("Mobile device label"),                                                     // | || [B.1] MT_T6S4   ||
                    "note":      strProp("Optional reply note"),                                                     // | || [B.1] MT_T6S5   ||
                },                                                                                                   // | || [B.1] MT_T6S6   ||
                "required": []string{"outbox_id"},                                                                   // | || [B.1] MT_T6S7   ||
            },                                                                                                       // | || [B.1] MT_T6SE   ||
        },                                                                                                           // | || [B.1] MT_T6E    ||
        {                                                                                                            // | || [B.1] MT_T7     ||
            Name:        "cpisi_list_staged_and_gates",                                                              // | || [B.1] MT_T7N    ||
            Description: "List Tier-3 staged critical changes and Tier-2B pending gate tickets.",                    // | || [B.1] MT_T7D    ||
            InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},                           // | || [B.1] MT_T7S    ||
        },                                                                                                           // | || [B.1] MT_T7E    ||
    }                                                                                                                // | || [B.1] MT_PSE    ||
    if origin != OriginLocalPC {                                                                                     // | || [B.1] MT_OR     ||
        return phoneSafe                                                                                             // | || [B.1] MT_ORR    ||
    }                                                                                                                // | || [B.1] MT_ORE    ||
    pcOnly := []mcpToolDef{                                                                                          // | || [B.1] MT_PC     ||
        {                                                                                                            // | || [B.1] MT_P1     ||
            Name:        "cpisi_pc_send_to_phone",                                                                   // | || [B.1] MT_P1N    ||
            Description: "PC-ONLY: Dispatch a message, status card, or notice to Phone outbox.",                     // | || [B.1] MT_P1D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_P1S    ||
                "type": "object",                                                                                    // | || [B.1] MT_P1S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_P1S2   ||
                    "title":    strProp("Card headline"),                                                            // | || [B.1] MT_P1S3   ||
                    "body":     strProp("Plain-English card message"),                                               // | || [B.1] MT_P1S4   ||
                    "kind":     strProp("chat_message|status_update|gate_prompt|build_receipt"),                     // | || [B.1] MT_P1S5   ||
                    "t4_state": strProp("T4 tag (CLEAR:AWAIT, +1:PROCEED, 0:CATCH)"),                                // | || [B.1] MT_P1S6   ||
                    "priority": strProp("normal|high"),                                                              // | || [B.1] MT_P1S7   ||
                },                                                                                                   // | || [B.1] MT_P1S8   ||
                "required": []string{"title", "body"},                                                               // | || [B.1] MT_P1S9   ||
            },                                                                                                       // | || [B.1] MT_P1SE   ||
        },                                                                                                           // | || [B.1] MT_P1E    ||
        {                                                                                                            // | || [B.1] MT_P2     ||
            Name:        "cpisi_pc_inspect_staged",                                                                  // | || [B.1] MT_P2N    ||
            Description: "PC-ONLY: Inspect proposed content, overlay path & base_sha256 drift.",                     // | || [B.1] MT_P2D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_P2S    ||
                "type":       "object",                                                                              // | || [B.1] MT_P2S1   ||
                "properties": map[string]any{"stage_id": strProp("Staged bundle ID (stg_...)")},                     // | || [B.1] MT_P2S2   ||
                "required":   []string{"stage_id"},                                                                  // | || [B.1] MT_P2S3   ||
            },                                                                                                       // | || [B.1] MT_P2SE   ||
        },                                                                                                           // | || [B.1] MT_P2E    ||
        {                                                                                                            // | || [B.1] MT_P3     ||
            Name:        "cpisi_pc_verify_staged",                                                                   // | || [B.1] MT_P3N    ||
            Description: "PC-ONLY: Verify staged _PHONE_REVIEW/ syntax & conflict markers.",                         // | || [B.1] MT_P3D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_P3S    ||
                "type":       "object",                                                                              // | || [B.1] MT_P3S1   ||
                "properties": map[string]any{"stage_id": strProp("Staged bundle ID (stg_...)")},                     // | || [B.1] MT_P3S2   ||
                "required":   []string{"stage_id"},                                                                  // | || [B.1] MT_P3S3   ||
            },                                                                                                       // | || [B.1] MT_P3SE   ||
        },                                                                                                           // | || [B.1] MT_P3E    ||
        {                                                                                                            // | || [B.1] MT_P4     ||
            Name:        "cpisi_pc_decide_staged",                                                                   // | || [B.1] MT_P4N    ||
            Description: "PC-FINAL ACTION: Apply or reject a Tier-3 staged change & notify phone.",                  // | || [B.1] MT_P4D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_P4S    ||
                "type": "object",                                                                                    // | || [B.1] MT_P4S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_P4S2   ||
                    "stage_id": strProp("Staged bundle ID (stg_...)"),                                               // | || [B.1] MT_P4S3   ||
                    "decision": map[string]any{                                                                      // | || [B.1] MT_P4S4   ||
                        "type": "string", "enum": []string{"apply", "reject"},                                       // | || [B.1] MT_P4S5   ||
                    },                                                                                               // | || [B.1] MT_P4S6   ||
                    "reason": strProp("Review rationale logged to phone outbox"),                                    // | || [B.1] MT_P4S7   ||
                    "force": map[string]any{                                                                         // | || [B.1] MT_P4S8   ||
                        "type": "boolean", "description": "Override base_sha256 drift on PC only",                   // | || [B.1] MT_P4S9   ||
                    },                                                                                               // | || [B.1] MT_P4S10  ||
                },                                                                                                   // | || [B.1] MT_P4S11  ||
                "required": []string{"stage_id", "decision"},                                                        // | || [B.1] MT_P4S12  ||
            },                                                                                                       // | || [B.1] MT_P4SE   ||
        },                                                                                                           // | || [B.1] MT_P4E    ||
        {                                                                                                            // | || [B.1] MT_P5     ||
            Name:        "cpisi_pc_decide_gate",                                                                     // | || [B.1] MT_P5N    ||
            Description: "PC-FINAL ACTION: Approve or reject a Tier-2B phone gate ticket.",                          // | || [B.1] MT_P5D    ||
            InputSchema: map[string]any{                                                                             // | || [B.1] MT_P5S    ||
                "type": "object",                                                                                    // | || [B.1] MT_P5S1   ||
                "properties": map[string]any{                                                                        // | || [B.1] MT_P5S2   ||
                    "gate_id": strProp("Gate ticket ID (gate_...)"),                                                 // | || [B.1] MT_P5S3   ||
                    "decision": map[string]any{                                                                      // | || [B.1] MT_P5S4   ||
                        "type": "string", "enum": []string{"approve", "reject"},                                     // | || [B.1] MT_P5S5   ||
                    },                                                                                               // | || [B.1] MT_P5S6   ||
                    "reason": strProp("Decision note logged to phone outbox"),                                       // | || [B.1] MT_P5S7   ||
                },                                                                                                   // | || [B.1] MT_P5S8   ||
                "required": []string{"gate_id", "decision"},                                                         // | || [B.1] MT_P5S9   ||
            },                                                                                                       // | || [B.1] MT_P5SE   ||
        },                                                                                                           // | || [B.1] MT_P5E    ||
    }                                                                                                                // | || [B.1] MT_PCE    ||
    return append(phoneSafe, pcOnly...)                                                                              // | || [B.1] MT_RET    ||
}                                                                                                                    // | || [B.1] FN_MTFOE  ||
func mcpResourceDefs() []mcpResourceDef {                                                                            // | || [B.1] FN_MRD    ||
    return []mcpResourceDef{                                                                                         // | || [B.1] MRD_LS    ||
        {                                                                                                            // | || [B.1] MRD_1     ||
            URI: "cpisi://airlock/status", Name: "CPI-SI Airlock Status",                                            // | || [B.1] MRD_1A    ||
            Description: "Live JSON snapshot of bidirectional Phone <-> PC queues and headroom.",                    // | || [B.1] MRD_1B    ||
            MimeType: "application/json",                                                                            // | || [B.1] MRD_1C    ||
        },                                                                                                           // | || [B.1] MRD_1E    ||
        {                                                                                                            // | || [B.1] MRD_2     ||
            URI: "cpisi://airlock/outbox", Name: "PC-to-Phone Outbox Live Sheet",                                    // | || [B.1] MRD_2A    ||
            Description: "Markdown digest of outbound PC -> Phone cards and review items.",                          // | || [B.1] MRD_2B    ||
            MimeType: "text/markdown",                                                                               // | || [B.1] MRD_2C    ||
        },                                                                                                           // | || [B.1] MRD_2E    ||
        {                                                                                                            // | || [B.1] MRD_3     ||
            URI: "cpisi://airlock/staged", Name: "Tier-3 Staged Phone Changes",                                      // | || [B.1] MRD_3A    ||
            Description: "JSON manifest list of incoming critical changes staged for PC review.",                    // | || [B.1] MRD_3B    ||
            MimeType: "application/json",                                                                            // | || [B.1] MRD_3C    ||
        },                                                                                                           // | || [B.1] MRD_3E    ||
    }                                                                                                                // | || [B.1] MRD_LE    ||
}                                                                                                                    // | || [B.1] FN_MRDE   ||
// HandleMCPRequest dispatches one MCP JSON-RPC 2.0 call with strict origin gating.                                  // | || [B.1] DOC_HMR   ||
func HandleMCPRequest(cfg AirlockConfig, origin string, req MCPRequest) *MCPResponse {                               // | || [B.1] FN_HMR    ||
    isNotification := len(bytes.TrimSpace(req.ID)) == 0                                                              // | || [B.1] HMR_NT    ||
    if req.JSONRPC != "" && req.JSONRPC != "2.0" {                                                                   // | || [B.1] HMR_VR    ||
        if isNotification {                                                                                          // | || [B.1] HMR_VN    ||
            return nil                                                                                               // | || [B.1] HMR_VNR   ||
        }                                                                                                            // | || [B.1] HMR_VNE   ||
        return mcpErrResp(req.ID, mcpErrInvalidRequest, "jsonrpc must be 2.0")                                       // | || [B.1] HMR_VER   ||
    }                                                                                                                // | || [B.1] HMR_VRE   ||
    if strings.TrimSpace(req.Method) == "" {                                                                         // | || [B.1] HMR_MT    ||
        if isNotification {                                                                                          // | || [B.1] HMR_MN    ||
            return nil                                                                                               // | || [B.1] HMR_MNR   ||
        }                                                                                                            // | || [B.1] HMR_MNE   ||
        return mcpErrResp(req.ID, mcpErrInvalidRequest, "method is required")                                        // | || [B.1] HMR_MER   ||
    }                                                                                                                // | || [B.1] HMR_MTE   ||
    switch req.Method {                                                                                              // | || [B.1] HMR_SW    ||
    case "initialize":                                                                                               // | || [B.1] HMR_IN    ||
        protoVer := mcpDefaultProtocolVer                                                                            // | || [B.1] HMR_PV    ||
        var initParams struct {                                                                                      // | || [B.1] HMR_IP    ||
            ProtocolVersion string `json:"protocolVersion"`                                                          // | || [B.1] HMR_IPV   ||
        }                                                                                                            // | || [B.1] HMR_IPE   ||
        if len(req.Params) > 0 && json.Unmarshal(req.Params, &initParams) == nil {                                   // | || [B.1] HMR_IU    ||
            if initParams.ProtocolVersion == "2025-03-26" ||                                                         // | || [B.1] HMR_IV1   ||
                initParams.ProtocolVersion == "2024-11-05" {                                                         // | || [B.1] HMR_IV2   ||
                protoVer = initParams.ProtocolVersion                                                                // | || [B.1] HMR_IVS   ||
            }                                                                                                        // | || [B.1] HMR_IVE   ||
        }                                                                                                            // | || [B.1] HMR_IUE   ||
        inst := fmt.Sprintf("CPI-SI 4-Tier T4 Airlock MCP (%s). Minor items pass unhindered; "+                      // | || [B.1] HMR_IS1   ||
            "gated actions run behind sandbox/tickets; critical file edits stage for PC review; "+                   // | || [B.1] HMR_IS2   ||
            "PC holds final apply/approve authority.", origin)                                                       // | || [B.1] HMR_IS3   ||
        return mcpOKResp(req.ID, map[string]any{                                                                     // | || [B.1] HMR_IR    ||
            "protocolVersion": protoVer,                                                                             // | || [B.1] HMR_IR1   ||
            "capabilities": map[string]any{                                                                          // | || [B.1] HMR_IR2A  ||
                "tools": map[string]any{}, "resources": map[string]any{},                                            // | || [B.1] HMR_IR2B  ||
            },                                                                                                       // | || [B.1] HMR_IR2C  ||
            "serverInfo":      map[string]any{"name": mcpServerName, "version": "0.2.0-dev"},                        // | || [B.1] HMR_IR3   ||
            "instructions":    inst,                                                                                 // | || [B.1] HMR_IR4   ||
        })                                                                                                           // | || [B.1] HMR_IRE   ||
    case "notifications/initialized", "notifications/cancelled":                                                     // | || [B.1] HMR_NF    ||
        return nil                                                                                                   // | || [B.1] HMR_NFR   ||
    case "ping":                                                                                                     // | || [B.1] HMR_PG    ||
        if isNotification {                                                                                          // | || [B.1] HMR_PN    ||
            return nil                                                                                               // | || [B.1] HMR_PNR   ||
        }                                                                                                            // | || [B.1] HMR_PNE   ||
        return mcpOKResp(req.ID, map[string]any{})                                                                   // | || [B.1] HMR_PR    ||
    case "tools/list":                                                                                               // | || [B.1] HMR_TL    ||
        return mcpOKResp(req.ID, map[string]any{"tools": mcpToolsForOrigin(origin)})                                 // | || [B.1] HMR_TLR   ||
    case "tools/call":                                                                                               // | || [B.1] HMR_TC    ||
        var params struct {                                                                                          // | || [B.1] HMR_TP    ||
            Name      string         `json:"name"`                                                                   // | || [B.1] HMR_TPN   ||
            Arguments map[string]any `json:"arguments"`                                                              // | || [B.1] HMR_TPA   ||
        }                                                                                                            // | || [B.1] HMR_TPE   ||
        if err := json.Unmarshal(req.Params, &params); err != nil ||                                                 // | || [B.1] HMR_TU1   ||
            strings.TrimSpace(params.Name) == "" {                                                                   // | || [B.1] HMR_TU2   ||
            return mcpErrResp(req.ID, mcpErrInvalidParams, "tools/call requires name and arguments")                 // | || [B.1] HMR_TUR   ||
        }                                                                                                            // | || [B.1] HMR_TUE   ||
        return mcpOKResp(req.ID, executeMCPTool(cfg, origin, params.Name, params.Arguments))                         // | || [B.1] HMR_TCR   ||
    case "resources/list":                                                                                           // | || [B.1] HMR_RL    ||
        return mcpOKResp(req.ID, map[string]any{"resources": mcpResourceDefs()})                                     // | || [B.1] HMR_RLR   ||
    case "resources/read":                                                                                           // | || [B.1] HMR_RR    ||
        var params struct {                                                                                          // | || [B.1] HMR_RP    ||
            URI string `json:"uri"`                                                                                  // | || [B.1] HMR_RPU   ||
        }                                                                                                            // | || [B.1] HMR_RPE   ||
        if err := json.Unmarshal(req.Params, &params); err != nil ||                                                 // | || [B.1] HMR_RU1   ||
            strings.TrimSpace(params.URI) == "" {                                                                    // | || [B.1] HMR_RU2   ||
            return mcpErrResp(req.ID, mcpErrInvalidParams, "resources/read requires uri")                            // | || [B.1] HMR_RUR   ||
        }                                                                                                            // | || [B.1] HMR_RUE   ||
        contents, err := readMCPResource(cfg, params.URI)                                                            // | || [B.1] HMR_RCL   ||
        if err != nil {                                                                                              // | || [B.1] HMR_RER   ||
            return mcpErrResp(req.ID, mcpErrInvalidParams, err.Error())                                              // | || [B.1] HMR_RERR  ||
        }                                                                                                            // | || [B.1] HMR_REX   ||
        return mcpOKResp(req.ID, map[string]any{"contents": contents})                                               // | || [B.1] HMR_RRR   ||
    default:                                                                                                         // | || [B.1] HMR_DF    ||
        if isNotification {                                                                                          // | || [B.1] HMR_DN    ||
            return nil                                                                                               // | || [B.1] HMR_DNR   ||
        }                                                                                                            // | || [B.1] HMR_DNE   ||
        msg := fmt.Sprintf("method %q not supported", req.Method)                                                    // | || [B.1] HMR_DM    ||
        return mcpErrResp(req.ID, mcpErrMethodNotFound, msg)                                                         // | || [B.1] HMR_DR    ||
    }                                                                                                                // | || [B.1] HMR_SWE   ||
}                                                                                                                    // | || [B.1] FN_HMRE   ||
func executeMCPTool(cfg AirlockConfig, origin, name string, args map[string]any) mcpCallResult {                     // | || [B.1] FN_EMT    ||
    if args == nil {                                                                                                 // | || [B.1] EMT_A0    ||
        args = map[string]any{}                                                                                      // | || [B.1] EMT_AM    ||
    }                                                                                                                // | || [B.1] EMT_A0E   ||
    if strings.HasPrefix(name, "cpisi_pc_") && origin != OriginLocalPC {                                             // | || [B.1] EMT_PC    ||
        msg := fmt.Sprintf("-1:ROLLBACK PC_FINAL_ONLY: tool %q requires local_pc origin "+                           // | || [B.1] EMT_PM1   ||
            "(remote_phone denied)", name)                                                                           // | || [B.1] EMT_PM2   ||
        recordAirlockAudit(cfg, origin, "mcp_pc_tool_denied",                                                        // | || [B.1] EMT_PA1   ||
            AirlockTierBlocked, "-1:ROLLBACK", msg)                                                                  // | || [B.1] EMT_PA2   ||
        return mcpErrorToolResult(msg)                                                                               // | || [B.1] EMT_PR    ||
    }                                                                                                                // | || [B.1] EMT_PCE   ||
    switch name {                                                                                                    // | || [B.1] EMT_SW    ||
    case "cpisi_bridge_status":                                                                                      // | || [B.1] EMT_C1    ||
        st, err := GetAirlockStatus(cfg)                                                                             // | || [B.1] EMT_C1G   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C1E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C1R   ||
        }                                                                                                            // | || [B.1] EMT_C1X   ||
        return mcpJSONToolResult(st, false)                                                                          // | || [B.1] EMT_C1O   ||
    case "cpisi_phone_pass_through":                                                                                 // | || [B.1] EMT_C2    ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.1] EMT_C2S   ||
            Kind: "note", Title: argString(args, "title"),                                                           // | || [B.1] EMT_C2A   ||
            Body: argString(args, "body"), DeviceID: argString(args, "device_id"),                                   // | || [B.1] EMT_C2B   ||
        })                                                                                                           // | || [B.1] EMT_C2C   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C2E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C2R   ||
        }                                                                                                            // | || [B.1] EMT_C2X   ||
        return mcpJSONToolResult(rec, rec.Tier == AirlockTierBlocked)                                                // | || [B.1] EMT_C2O   ||
    case "cpisi_phone_gated_action":                                                                                 // | || [B.1] EMT_C3    ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.1] EMT_C3S   ||
            Kind: "action", ActionVerb: argString(args, "action_verb"),                                              // | || [B.1] EMT_C3A   ||
            CmdArgs: argStringSlice(args, "cmd_args"), Title: argString(args, "title"),                              // | || [B.1] EMT_C3B   ||
            Rationale: argString(args, "rationale"), DeviceID: argString(args, "device_id"),                         // | || [B.1] EMT_C3C   ||
        })                                                                                                           // | || [B.1] EMT_C3D   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C3E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C3R   ||
        }                                                                                                            // | || [B.1] EMT_C3X   ||
        return mcpJSONToolResult(rec, rec.Tier == AirlockTierBlocked)                                                // | || [B.1] EMT_C3O   ||
    case "cpisi_phone_stage_change":                                                                                 // | || [B.1] EMT_C4    ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.1] EMT_C4S   ||
            Kind: "stage", TargetPath: argString(args, "target_path"),                                               // | || [B.1] EMT_C4A   ||
            ProposedContent: argString(args, "proposed_content"),                                                    // | || [B.1] EMT_C4B   ||
            Title: argString(args, "title"), Rationale: argString(args, "rationale"),                                // | || [B.1] EMT_C4C   ||
            DeviceID: argString(args, "device_id"),                                                                  // | || [B.1] EMT_C4D   ||
        })                                                                                                           // | || [B.1] EMT_C4F   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C4E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C4R   ||
        }                                                                                                            // | || [B.1] EMT_C4X   ||
        return mcpJSONToolResult(rec, rec.Tier == AirlockTierBlocked)                                                // | || [B.1] EMT_C4O   ||
    case "cpisi_phone_poll_outbox":                                                                                  // | || [B.1] EMT_C5    ||
        lim := argInt(args, "limit", airlockDefaultLimit)                                                            // | || [B.1] EMT_C5L   ||
        items, err := ListOutboxMessages(cfg, argBool(args, "unacked_only"), lim)                                    // | || [B.1] EMT_C5S   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C5E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C5R   ||
        }                                                                                                            // | || [B.1] EMT_C5X   ||
        return mcpJSONToolResult(map[string]any{"count": len(items), "outbox": items}, false)                        // | || [B.1] EMT_C5O   ||
    case "cpisi_phone_ack_outbox":                                                                                   // | || [B.1] EMT_C6    ||
        rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                     // | || [B.1] EMT_C6S   ||
            Kind: "ack", OutboxID: argString(args, "outbox_id"),                                                     // | || [B.1] EMT_C6A   ||
            DeviceID: argString(args, "device_id"), Body: argString(args, "note"),                                   // | || [B.1] EMT_C6B   ||
        })                                                                                                           // | || [B.1] EMT_C6C   ||
        if err != nil {                                                                                              // | || [B.1] EMT_C6E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_C6R   ||
        }                                                                                                            // | || [B.1] EMT_C6X   ||
        return mcpJSONToolResult(rec, rec.T4State != "+1:CLEAR")                                                     // | || [B.1] EMT_C6O   ||
    case "cpisi_list_staged_and_gates":                                                                              // | || [B.1] EMT_C7    ||
        staged, _ := ListStagedChanges(cfg)                                                                          // | || [B.1] EMT_C7S   ||
        gates, _ := ListGateTickets(cfg)                                                                             // | || [B.1] EMT_C7G   ||
        return mcpJSONToolResult(map[string]any{                                                                     // | || [B.1] EMT_C7R   ||
            "staged_count": len(staged), "staged": staged,                                                           // | || [B.1] EMT_C7A   ||
            "gates_count": len(gates), "gates": gates,                                                               // | || [B.1] EMT_C7B   ||
        }, false)                                                                                                    // | || [B.1] EMT_C7O   ||
    case "cpisi_pc_send_to_phone":                                                                                   // | || [B.1] EMT_P1    ||
        msg, err := SendPCMessageToPhone(cfg, origin, OutboxMessage{                                                 // | || [B.1] EMT_P1S   ||
            Title: argString(args, "title"), Body: argString(args, "body"),                                          // | || [B.1] EMT_P1A   ||
            Kind: argString(args, "kind"), T4State: argString(args, "t4_state"),                                     // | || [B.1] EMT_P1B   ||
            Priority: argString(args, "priority"),                                                                   // | || [B.1] EMT_P1C   ||
        })                                                                                                           // | || [B.1] EMT_P1D   ||
        if err != nil {                                                                                              // | || [B.1] EMT_P1E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_P1R   ||
        }                                                                                                            // | || [B.1] EMT_P1X   ||
        return mcpJSONToolResult(msg, false)                                                                         // | || [B.1] EMT_P1O   ||
    case "cpisi_pc_inspect_staged":                                                                                  // | || [B.1] EMT_P2    ||
        det, err := InspectStagedChange(cfg, argString(args, "stage_id"))                                            // | || [B.1] EMT_P2S   ||
        if err != nil {                                                                                              // | || [B.1] EMT_P2E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_P2R   ||
        }                                                                                                            // | || [B.1] EMT_P2X   ||
        return mcpJSONToolResult(det, false)                                                                         // | || [B.1] EMT_P2O   ||
    case "cpisi_pc_verify_staged":                                                                                   // | || [B.1] EMT_P3    ||
        vRec, err := VerifyStagedChange(cfg, argString(args, "stage_id"))                                            // | || [B.1] EMT_P3S   ||
        if err != nil {                                                                                              // | || [B.1] EMT_P3E   ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_P3R   ||
        }                                                                                                            // | || [B.1] EMT_P3X   ||
        return mcpJSONToolResult(vRec, !vRec.Passed)                                                                 // | || [B.1] EMT_P3O   ||
    case "cpisi_pc_decide_staged":                                                                                   // | || [B.1] EMT_P4    ||
        rec, err := DecideStagedChange(cfg, origin, argString(args, "stage_id"),                                     // | || [B.1] EMT_P4S1  ||
            argString(args, "decision"), argString(args, "reason"), argBool(args, "force"))                          // | || [B.1] EMT_P4S2  ||
        if err != nil {                                                                                              // | || [B.1] EMT_P4E   ||
            if rec != nil {                                                                                          // | || [B.1] EMT_P4N   ||
                return mcpJSONToolResult(rec, true)                                                                  // | || [B.1] EMT_P4NR  ||
            }                                                                                                        // | || [B.1] EMT_P4NE  ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_P4R   ||
        }                                                                                                            // | || [B.1] EMT_P4X   ||
        return mcpJSONToolResult(rec, false)                                                                         // | || [B.1] EMT_P4O   ||
    case "cpisi_pc_decide_gate":                                                                                     // | || [B.1] EMT_P5    ||
        rec, err := DecideGateTicket(cfg, origin, argString(args, "gate_id"),                                        // | || [B.1] EMT_P5S1  ||
            argString(args, "decision"), argString(args, "reason"))                                                  // | || [B.1] EMT_P5S2  ||
        if err != nil {                                                                                              // | || [B.1] EMT_P5E   ||
            if rec != nil {                                                                                          // | || [B.1] EMT_P5N   ||
                return mcpJSONToolResult(rec, true)                                                                  // | || [B.1] EMT_P5NR  ||
            }                                                                                                        // | || [B.1] EMT_P5NE  ||
            return mcpErrorToolResult(err.Error())                                                                   // | || [B.1] EMT_P5R   ||
        }                                                                                                            // | || [B.1] EMT_P5X   ||
        return mcpJSONToolResult(rec, false)                                                                         // | || [B.1] EMT_P5O   ||
    default:                                                                                                         // | || [B.1] EMT_DF    ||
        return mcpErrorToolResult(fmt.Sprintf("unknown MCP tool %q", name))                                          // | || [B.1] EMT_DR    ||
    }                                                                                                                // | || [B.1] EMT_SWE   ||
}                                                                                                                    // | || [B.1] FN_EMTE   ||
func readMCPResource(cfg AirlockConfig, uri string) ([]map[string]any, error) {                                      // | || [B.1] FN_RMR    ||
    switch uri {                                                                                                     // | || [B.1] RMR_SW    ||
    case "cpisi://airlock/status":                                                                                   // | || [B.1] RMR_C1    ||
        st, err := GetAirlockStatus(cfg)                                                                             // | || [B.1] RMR_S1    ||
        if err != nil {                                                                                              // | || [B.1] RMR_E1    ||
            return nil, err                                                                                          // | || [B.1] RMR_R1    ||
        }                                                                                                            // | || [B.1] RMR_X1    ||
        raw, _ := json.MarshalIndent(st, "", "  ")                                                                   // | || [B.1] RMR_J1    ||
        item := map[string]any{"uri": uri, "mimeType": "application/json", "text": string(raw)}                      // | || [B.1] RMR_I1    ||
        return []map[string]any{item}, nil                                                                           // | || [B.1] RMR_O1    ||
    case "cpisi://airlock/outbox":                                                                                   // | || [B.1] RMR_C2    ||
        p, err := RenderOutboxMarkdown(cfg)                                                                          // | || [B.1] RMR_S2    ||
        if err != nil {                                                                                              // | || [B.1] RMR_E2    ||
            return nil, err                                                                                          // | || [B.1] RMR_R2    ||
        }                                                                                                            // | || [B.1] RMR_X2    ||
        raw, err := os.ReadFile(p)                                                                                   // | || [B.1] RMR_RD    ||
        if err != nil {                                                                                              // | || [B.1] RMR_E2B   ||
            return nil, err                                                                                          // | || [B.1] RMR_R2B   ||
        }                                                                                                            // | || [B.1] RMR_X2B   ||
        item := map[string]any{"uri": uri, "mimeType": "text/markdown", "text": string(raw)}                         // | || [B.1] RMR_I2    ||
        return []map[string]any{item}, nil                                                                           // | || [B.1] RMR_O2    ||
    case "cpisi://airlock/staged":                                                                                   // | || [B.1] RMR_C3    ||
        items, err := ListStagedChanges(cfg)                                                                         // | || [B.1] RMR_S3    ||
        if err != nil {                                                                                              // | || [B.1] RMR_E3    ||
            return nil, err                                                                                          // | || [B.1] RMR_R3    ||
        }                                                                                                            // | || [B.1] RMR_X3    ||
        raw, _ := json.MarshalIndent(items, "", "  ")                                                                // | || [B.1] RMR_J3    ||
        item := map[string]any{"uri": uri, "mimeType": "application/json", "text": string(raw)}                      // | || [B.1] RMR_I3    ||
        return []map[string]any{item}, nil                                                                           // | || [B.1] RMR_O3    ||
    default:                                                                                                         // | || [B.1] RMR_DF    ||
        return nil, fmt.Errorf("unknown resource URI %q", uri)                                                       // | || [B.1] RMR_DR    ||
    }                                                                                                                // | || [B.1] RMR_SWE   ||
}                                                                                                                    // | || [B.1] FN_RMRE   ||
func mcpOKResp(id json.RawMessage, result any) *MCPResponse {                                                        // | || [B.1] FN_OKR    ||
    return &MCPResponse{JSONRPC: "2.0", ID: id, Result: result}                                                      // | || [B.1] OKR_RET   ||
}                                                                                                                    // | || [B.1] FN_OKRE   ||
func mcpErrResp(id json.RawMessage, code int, msg string) *MCPResponse {                                             // | || [B.1] FN_ERR    ||
    return &MCPResponse{JSONRPC: "2.0", ID: id, Error: &MCPError{Code: code, Message: msg}}                          // | || [B.1] ERR_RET   ||
}                                                                                                                    // | || [B.1] FN_ERRE   ||
func mcpJSONToolResult(v any, isErr bool) mcpCallResult {                                                            // | || [B.1] FN_JTR    ||
    raw, _ := json.MarshalIndent(v, "", "  ")                                                                        // | || [B.1] JTR_M     ||
    return mcpCallResult{                                                                                            // | || [B.1] JTR_R1    ||
        Content: []mcpTextContent{{Type: "text", Text: string(raw)}},                                                // | || [B.1] JTR_R2    ||
        StructuredContent: v, IsError: isErr,                                                                        // | || [B.1] JTR_R3    ||
    }                                                                                                                // | || [B.1] JTR_RE    ||
}                                                                                                                    // | || [B.1] FN_JTRE   ||
func mcpErrorToolResult(msg string) mcpCallResult {                                                                  // | || [B.1] FN_ETR    ||
    return mcpCallResult{Content: []mcpTextContent{{Type: "text", Text: msg}}, IsError: true}                        // | || [B.1] ETR_RET   ||
}                                                                                                                    // | || [B.1] FN_ETRE   ||
func argString(m map[string]any, key string) string {                                                                // | || [B.1] FN_AS     ||
    v, ok := m[key]                                                                                                  // | || [B.1] AS_G      ||
    if !ok || v == nil {                                                                                             // | || [B.1] AS_0      ||
        return ""                                                                                                    // | || [B.1] AS_0R     ||
    }                                                                                                                // | || [B.1] AS_0E     ||
    if s, ok := v.(string); ok {                                                                                     // | || [B.1] AS_S      ||
        return s                                                                                                     // | || [B.1] AS_SR     ||
    }                                                                                                                // | || [B.1] AS_SE     ||
    return fmt.Sprint(v)                                                                                             // | || [B.1] AS_RET    ||
}                                                                                                                    // | || [B.1] FN_ASE    ||
func argBool(m map[string]any, key string) bool {                                                                    // | || [B.1] FN_AB     ||
    v, ok := m[key]                                                                                                  // | || [B.1] AB_G      ||
    if !ok || v == nil {                                                                                             // | || [B.1] AB_0      ||
        return false                                                                                                 // | || [B.1] AB_0R     ||
    }                                                                                                                // | || [B.1] AB_0E     ||
    if b, ok := v.(bool); ok {                                                                                       // | || [B.1] AB_B      ||
        return b                                                                                                     // | || [B.1] AB_BR     ||
    }                                                                                                                // | || [B.1] AB_BE     ||
    return false                                                                                                     // | || [B.1] AB_RET    ||
}                                                                                                                    // | || [B.1] FN_ABE    ||
func argStringSlice(m map[string]any, key string) []string {                                                         // | || [B.1] FN_ASS    ||
    v, ok := m[key]                                                                                                  // | || [B.1] ASS_G     ||
    if !ok || v == nil {                                                                                             // | || [B.1] ASS_0     ||
        return nil                                                                                                   // | || [B.1] ASS_0R    ||
    }                                                                                                                // | || [B.1] ASS_0E    ||
    switch s := v.(type) {                                                                                           // | || [B.1] ASS_SW    ||
    case []string:                                                                                                   // | || [B.1] ASS_C1    ||
        return append([]string(nil), s...)                                                                           // | || [B.1] ASS_C1R   ||
    case []any:                                                                                                      // | || [B.1] ASS_C2    ||
        out := make([]string, 0, len(s))                                                                             // | || [B.1] ASS_MK    ||
        for _, item := range s {                                                                                     // | || [B.1] ASS_LP    ||
            if str := strings.TrimSpace(fmt.Sprint(item)); str != "" {                                               // | || [B.1] ASS_CK    ||
                out = append(out, str)                                                                               // | || [B.1] ASS_AP    ||
            }                                                                                                        // | || [B.1] ASS_CKE   ||
        }                                                                                                            // | || [B.1] ASS_LPE   ||
        return out                                                                                                   // | || [B.1] ASS_C2R   ||
    }                                                                                                                // | || [B.1] ASS_SWE   ||
    return nil                                                                                                       // | || [B.1] ASS_RET   ||
}                                                                                                                    // | || [B.1] FN_ASSE   ||
func argInt(m map[string]any, key string, def int) int {                                                             // | || [B.1] FN_AI     ||
    v, ok := m[key]                                                                                                  // | || [B.1] AI_G      ||
    if !ok || v == nil {                                                                                             // | || [B.1] AI_0      ||
        return def                                                                                                   // | || [B.1] AI_0R     ||
    }                                                                                                                // | || [B.1] AI_0E     ||
    switch n := v.(type) {                                                                                           // | || [B.1] AI_SW     ||
    case float64:                                                                                                    // | || [B.1] AI_C1     ||
        if int(n) > 0 {                                                                                              // | || [B.1] AI_F1     ||
            return int(n)                                                                                            // | || [B.1] AI_FR     ||
        }                                                                                                            // | || [B.1] AI_F1E    ||
    case int:                                                                                                        // | || [B.1] AI_C2     ||
        if n > 0 {                                                                                                   // | || [B.1] AI_I1     ||
            return n                                                                                                 // | || [B.1] AI_IR     ||
        }                                                                                                            // | || [B.1] AI_I1E    ||
    }                                                                                                                // | || [B.1] AI_SWE    ||
    return def                                                                                                       // | || [B.1] AI_RET    ||
}                                                                                                                    // | || [B.1] FN_AIE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Stdio MCP, Authenticated HTTP REST, Streamable /mcp & HUD | Z=0 TRANSPORTS ]----------------+ || [B.2] TRANSPORT ||
// || | DOC: WHAT - Serves auto-framed Stdio MCP, Bearer-gated HTTP REST routes, `/mcp` JSON-RPC & Companion Web HUD.   | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps remote HTTP strictly phone-safe (zero PC-final apply/approve routes) with 320 KiB body caps.  | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Uses zero-dep `bufio.Reader` + `net/http` handlers plus an in-memory ResponseWriter for Block 4.    | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Auto-Framed Stdio Server, Authenticated HTTP Mux & Web HUD ([MIN/REQ]) ]--------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: Stdio/HTTP Transports, Auth Middleware & Zero-Dep Companion HUD ] - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// ServeMCPStdio runs the MCP JSON-RPC 2.0 server over stdin/stdout cleanly.                                         // | || [B.2] DOC_SMS   ||
func ServeMCPStdio(cfg AirlockConfig, origin string, stdin io.Reader, stdout io.Writer) error {                      // | || [B.2] FN_SMS    ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [B.2] SMS_IN    ||
        return err                                                                                                   // | || [B.2] SMS_IR    ||
    }                                                                                                                // | || [B.2] SMS_IE    ||
    br := bufio.NewReaderSize(stdin, 64*1024)                                                                        // | || [B.2] SMS_BR    ||
    for {                                                                                                            // | || [B.2] SMS_LP    ||
        payload, useCL, err := readNextMCPFrame(br)                                                                  // | || [B.2] SMS_RF    ||
        if err != nil {                                                                                              // | || [B.2] SMS_RE    ||
            if errors.Is(err, io.EOF) {                                                                              // | || [B.2] SMS_EOF   ||
                return nil                                                                                           // | || [B.2] SMS_ER0   ||
            }                                                                                                        // | || [B.2] SMS_EOFE  ||
            return err                                                                                               // | || [B.2] SMS_RER   ||
        }                                                                                                            // | || [B.2] SMS_REE   ||
        if len(bytes.TrimSpace(payload)) == 0 {                                                                      // | || [B.2] SMS_E0    ||
            continue                                                                                                 // | || [B.2] SMS_E0C   ||
        }                                                                                                            // | || [B.2] SMS_E0E   ||
        var req MCPRequest                                                                                           // | || [B.2] SMS_REQ   ||
        if uerr := json.Unmarshal(payload, &req); uerr != nil {                                                      // | || [B.2] SMS_UNM   ||
            eResp := mcpErrResp(json.RawMessage("null"), mcpErrParse, "invalid JSON-RPC frame")                      // | || [B.2] SMS_ER1   ||
            _ = writeMCPFrame(stdout, eResp, useCL)                                                                  // | || [B.2] SMS_WR1   ||
            continue                                                                                                 // | || [B.2] SMS_UC    ||
        }                                                                                                            // | || [B.2] SMS_UNME  ||
        resp := HandleMCPRequest(cfg, origin, req)                                                                   // | || [B.2] SMS_HD    ||
        if resp == nil {                                                                                             // | || [B.2] SMS_RN    ||
            continue                                                                                                 // | || [B.2] SMS_RNC   ||
        }                                                                                                            // | || [B.2] SMS_RNE   ||
        if werr := writeMCPFrame(stdout, resp, useCL); werr != nil {                                                 // | || [B.2] SMS_WR    ||
            return werr                                                                                              // | || [B.2] SMS_WRE   ||
        }                                                                                                            // | || [B.2] SMS_WRX   ||
    }                                                                                                                // | || [B.2] SMS_LPE   ||
}                                                                                                                    // | || [B.2] FN_SMSE   ||
func readNextMCPFrame(br *bufio.Reader) ([]byte, bool, error) {                                                      // | || [B.2] FN_RMF    ||
    for {                                                                                                            // | || [B.2] RMF_LP    ||
        line, err := br.ReadString('\n')                                                                             // | || [B.2] RMF_RD    ||
        if err != nil && len(line) == 0 {                                                                            // | || [B.2] RMF_RE    ||
            return nil, false, err                                                                                   // | || [B.2] RMF_RR    ||
        }                                                                                                            // | || [B.2] RMF_RX    ||
        trimmed := strings.TrimSpace(line)                                                                           // | || [B.2] RMF_TR    ||
        if trimmed == "" {                                                                                           // | || [B.2] RMF_E0    ||
            if err != nil {                                                                                          // | || [B.2] RMF_E0E   ||
                return nil, false, err                                                                               // | || [B.2] RMF_E0R   ||
            }                                                                                                        // | || [B.2] RMF_E0X   ||
            continue                                                                                                 // | || [B.2] RMF_CT    ||
        }                                                                                                            // | || [B.2] RMF_E02   ||
        if strings.HasPrefix(strings.ToLower(trimmed), "content-length:") {                                          // | || [B.2] RMF_CL    ||
            val := strings.TrimSpace(trimmed[len("content-length:"):])                                               // | || [B.2] RMF_VAL   ||
            n, perr := strconv.Atoi(val)                                                                             // | || [B.2] RMF_AT    ||
            if perr != nil || n < 0 || n > maxMCPHTTPBodyBytes {                                                     // | || [B.2] RMF_BD    ||
                return nil, true, fmt.Errorf("invalid Content-Length %q", val)                                       // | || [B.2] RMF_BDR   ||
            }                                                                                                        // | || [B.2] RMF_BDE   ||
            for {                                                                                                    // | || [B.2] RMF_HL    ||
                hdr, herr := br.ReadString('\n')                                                                     // | || [B.2] RMF_HR    ||
                if herr != nil {                                                                                     // | || [B.2] RMF_HE    ||
                    return nil, true, herr                                                                           // | || [B.2] RMF_HER   ||
                }                                                                                                    // | || [B.2] RMF_HX    ||
                if strings.TrimSpace(hdr) == "" {                                                                    // | || [B.2] RMF_HB    ||
                    break                                                                                            // | || [B.2] RMF_HBK   ||
                }                                                                                                    // | || [B.2] RMF_HBE   ||
            }                                                                                                        // | || [B.2] RMF_HLE   ||
            body := make([]byte, n)                                                                                  // | || [B.2] RMF_MK    ||
            if _, rerr := io.ReadFull(br, body); rerr != nil {                                                       // | || [B.2] RMF_RF    ||
                return nil, true, rerr                                                                               // | || [B.2] RMF_RFR   ||
            }                                                                                                        // | || [B.2] RMF_RFX   ||
            return body, true, nil                                                                                   // | || [B.2] RMF_OK    ||
        }                                                                                                            // | || [B.2] RMF_CLE   ||
        return []byte(trimmed), false, nil                                                                           // | || [B.2] RMF_JL    ||
    }                                                                                                                // | || [B.2] RMF_LPE   ||
}                                                                                                                    // | || [B.2] FN_RMFE   ||
func writeMCPFrame(w io.Writer, resp *MCPResponse, useContentLength bool) error {                                    // | || [B.2] FN_WMF    ||
    raw, err := json.Marshal(resp)                                                                                   // | || [B.2] WMF_JM    ||
    if err != nil {                                                                                                  // | || [B.2] WMF_JE    ||
        return err                                                                                                   // | || [B.2] WMF_JR    ||
    }                                                                                                                // | || [B.2] WMF_JX    ||
    if useContentLength {                                                                                            // | || [B.2] WMF_CL    ||
        _, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(raw), raw)                                       // | || [B.2] WMF_CLW   ||
        return err                                                                                                   // | || [B.2] WMF_CLR   ||
    }                                                                                                                // | || [B.2] WMF_CLE   ||
    _, err = fmt.Fprintf(w, "%s\n", raw)                                                                             // | || [B.2] WMF_JLW   ||
    return err                                                                                                       // | || [B.2] WMF_RET   ||
}                                                                                                                    // | || [B.2] FN_WMFE   ||
// NewAirlockHTTPMux builds the full HTTP router with zero remote PC-final apply/approve paths.                      // | || [B.2] DOC_NAHM  ||
func NewAirlockHTTPMux(cfg AirlockConfig) *http.ServeMux {                                                           // | || [B.2] FN_NAHM   ||
    mux := http.NewServeMux()                                                                                        // | || [B.2] MUX_NEW   ||
    mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {                                        // | || [B.2] MUX_HZ    ||
        writeHTTPJSON(w, http.StatusOK, map[string]any{                                                              // | || [B.2] HZ_W1     ||
            "ok": true, "service": mcpServerName, "version": "0.2.0-dev", "t4": "CLEAR:AWAIT",                       // | || [B.2] HZ_W2     ||
        })                                                                                                           // | || [B.2] HZ_W3     ||
    })                                                                                                               // | || [B.2] MUX_HZE   ||
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {                                               // | || [B.2] MUX_RT    ||
        if r.URL.Path != "/" {                                                                                       // | || [B.2] RT_404    ||
            http.NotFound(w, r)                                                                                      // | || [B.2] RT_NF     ||
            return                                                                                                   // | || [B.2] RT_NFR    ||
        }                                                                                                            // | || [B.2] RT_404E   ||
        w.Header().Set("Content-Type", "text/html; charset=utf-8")                                                   // | || [B.2] RT_CT     ||
        w.Header().Set("Cache-Control", "no-store")                                                                  // | || [B.2] RT_CC     ||
        _, _ = io.WriteString(w, companionWebHUDHTML())                                                              // | || [B.2] RT_HUD    ||
    })                                                                                                               // | || [B.2] MUX_RTE   ||
    requireAuth := func(next http.HandlerFunc) http.HandlerFunc {                                                    // | || [B.2] MUX_RA    ||
        return func(w http.ResponseWriter, r *http.Request) {                                                        // | || [B.2] RA_FN     ||
            tok := extractBearerToken(r)                                                                             // | || [B.2] RA_TK     ||
            if !VerifyAirlockToken(cfg.AirlockRoot, tok) {                                                           // | || [B.2] RA_VF     ||
                recordAirlockAudit(cfg, OriginRemotePhone, "http_auth_denied",                                       // | || [B.2] RA_AD1    ||
                    AirlockTierBlocked, "-1:ROLLBACK", r.Method+" "+r.URL.Path)                                      // | || [B.2] RA_AD2    ||
                w.Header().Set("WWW-Authenticate", `Bearer realm="cpisi-airlock"`)                                   // | || [B.2] RA_HDR    ||
                writeHTTPJSON(w, http.StatusUnauthorized, map[string]any{                                            // | || [B.2] RA_401    ||
                    "error":    "unauthorized: valid Bearer pairing token required",                                 // | || [B.2] RA_401E   ||
                    "t4_state": "-1:ROLLBACK",                                                                       // | || [B.2] RA_401T   ||
                })                                                                                                   // | || [B.2] RA_401X   ||
                return                                                                                               // | || [B.2] RA_RET    ||
            }                                                                                                        // | || [B.2] RA_VFE    ||
            next(w, r)                                                                                               // | || [B.2] RA_NX     ||
        }                                                                                                            // | || [B.2] RA_FNE    ||
    }                                                                                                                // | || [B.2] MUX_RAE   ||
    mux.HandleFunc("/api/v1/status", requireAuth(func(w http.ResponseWriter, r *http.Request) {                      // | || [B.2] MUX_ST    ||
        if r.Method != http.MethodGet {                                                                              // | || [B.2] ST_M      ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                            // | || [B.2] ST_405A   ||
                map[string]string{"error": "GET required"})                                                          // | || [B.2] ST_405B   ||
            return                                                                                                   // | || [B.2] ST_MR     ||
        }                                                                                                            // | || [B.2] ST_ME     ||
        st, err := GetAirlockStatus(cfg)                                                                             // | || [B.2] ST_GET    ||
        if err != nil {                                                                                              // | || [B.2] ST_ER     ||
            writeHTTPJSON(w, http.StatusInternalServerError,                                                         // | || [B.2] ST_500A   ||
                map[string]string{"error": err.Error()})                                                             // | || [B.2] ST_500B   ||
            return                                                                                                   // | || [B.2] ST_ERR    ||
        }                                                                                                            // | || [B.2] ST_EX     ||
        writeHTTPJSON(w, http.StatusOK, st)                                                                          // | || [B.2] ST_OK     ||
    }))                                                                                                              // | || [B.2] MUX_STE   ||
    mux.HandleFunc("/api/v1/phone-to-pc", requireAuth(func(w http.ResponseWriter, r *http.Request) {                 // | || [B.2] MUX_P2P   ||
        if r.Method != http.MethodPost {                                                                             // | || [B.2] P2P_M     ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                            // | || [B.2] P2P_405   ||
                map[string]string{"error": "POST required"})                                                         // | || [B.2] P2P_405B  ||
            return                                                                                                   // | || [B.2] P2P_MR    ||
        }                                                                                                            // | || [B.2] P2P_ME    ||
        body, err := io.ReadAll(io.LimitReader(r.Body, maxMCPHTTPBodyBytes))                                         // | || [B.2] P2P_RD    ||
        if err != nil {                                                                                              // | || [B.2] P2P_RE    ||
            writeHTTPJSON(w, http.StatusBadRequest,                                                                  // | || [B.2] P2P_400   ||
                map[string]string{"error": "unable to read body"})                                                   // | || [B.2] P2P_400B  ||
            return                                                                                                   // | || [B.2] P2P_RR    ||
        }                                                                                                            // | || [B.2] P2P_RX    ||
        var req PhoneIngressRequest                                                                                  // | || [B.2] P2P_RQ    ||
        if err := json.Unmarshal(body, &req); err != nil {                                                           // | || [B.2] P2P_UNM   ||
            writeHTTPJSON(w, http.StatusBadRequest,                                                                  // | || [B.2] P2P_400J  ||
                map[string]string{"error": "invalid JSON payload"})                                                  // | || [B.2] P2P_400JB ||
            return                                                                                                   // | || [B.2] P2P_UR    ||
        }                                                                                                            // | || [B.2] P2P_UX    ||
        rec, err := SubmitPhoneRequest(cfg, req)                                                                     // | || [B.2] P2P_SUB   ||
        if err != nil {                                                                                              // | || [B.2] P2P_SE    ||
            writeHTTPJSON(w, http.StatusInternalServerError,                                                         // | || [B.2] P2P_500A  ||
                map[string]string{"error": err.Error()})                                                             // | || [B.2] P2P_500B  ||
            return                                                                                                   // | || [B.2] P2P_SR    ||
        }                                                                                                            // | || [B.2] P2P_SX    ||
        status := http.StatusOK                                                                                      // | || [B.2] P2P_ST    ||
        if rec.Tier == AirlockTierBlocked {                                                                          // | || [B.2] P2P_BLK   ||
            status = http.StatusForbidden                                                                            // | || [B.2] P2P_403   ||
        } else if rec.Tier == AirlockTierStagedReview || rec.Status == GateStatusPending {                           // | || [B.2] P2P_STG   ||
            status = http.StatusAccepted                                                                             // | || [B.2] P2P_202   ||
        }                                                                                                            // | || [B.2] P2P_STE   ||
        writeHTTPJSON(w, status, rec)                                                                                // | || [B.2] P2P_OK    ||
    }))                                                                                                              // | || [B.2] MUX_P2PE  ||
    mux.HandleFunc("/api/v1/pc-to-phone", requireAuth(func(w http.ResponseWriter, r *http.Request) {                 // | || [B.2] MUX_C2P   ||
        if r.Method != http.MethodGet {                                                                              // | || [B.2] C2P_M     ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                            // | || [B.2] C2P_405A  ||
                map[string]string{"error": "GET required"})                                                          // | || [B.2] C2P_405B  ||
            return                                                                                                   // | || [B.2] C2P_MR    ||
        }                                                                                                            // | || [B.2] C2P_ME    ||
        unacked := r.URL.Query().Get("unacked_only") == "true"                                                       // | || [B.2] C2P_UA    ||
        limit := airlockDefaultLimit                                                                                 // | || [B.2] C2P_LIM   ||
        if q := r.URL.Query().Get("limit"); q != "" {                                                                // | || [B.2] C2P_Q     ||
            if n, err := strconv.Atoi(q); err == nil && n > 0 && n <= 100 {                                          // | || [B.2] C2P_AT    ||
                limit = n                                                                                            // | || [B.2] C2P_SET   ||
            }                                                                                                        // | || [B.2] C2P_ATE   ||
        }                                                                                                            // | || [B.2] C2P_QE    ||
        items, err := ListOutboxMessages(cfg, unacked, limit)                                                        // | || [B.2] C2P_LS    ||
        if err != nil {                                                                                              // | || [B.2] C2P_LE    ||
            writeHTTPJSON(w, http.StatusInternalServerError,                                                         // | || [B.2] C2P_500A  ||
                map[string]string{"error": err.Error()})                                                             // | || [B.2] C2P_500B  ||
            return                                                                                                   // | || [B.2] C2P_LR    ||
        }                                                                                                            // | || [B.2] C2P_LX    ||
        writeHTTPJSON(w, http.StatusOK, map[string]any{"count": len(items), "outbox": items})                        // | || [B.2] C2P_OK    ||
    }))                                                                                                              // | || [B.2] MUX_C2PE  ||
    mux.HandleFunc("/api/v1/pc-to-phone/ack",                                                                        // | || [B.2] MUX_ACK1  ||
        requireAuth(func(w http.ResponseWriter, r *http.Request) {                                                   // | || [B.2] MUX_ACK2  ||
            if r.Method != http.MethodPost {                                                                         // | || [B.2] ACK_M     ||
                writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                        // | || [B.2] ACK_405   ||
                    map[string]string{"error": "POST required"})                                                     // | || [B.2] ACK_405B  ||
                return                                                                                               // | || [B.2] ACK_MR    ||
            }                                                                                                        // | || [B.2] ACK_ME    ||
            body, _ := io.ReadAll(io.LimitReader(r.Body, 32*1024))                                                   // | || [B.2] ACK_RD    ||
            var req struct {                                                                                         // | || [B.2] ACK_RQ    ||
                OutboxID string `json:"outbox_id"`                                                                   // | || [B.2] ACK_OID   ||
                ID       string `json:"id"`                                                                          // | || [B.2] ACK_ID    ||
                DeviceID string `json:"device_id"`                                                                   // | || [B.2] ACK_DID   ||
                Note     string `json:"note"`                                                                        // | || [B.2] ACK_NT    ||
            }                                                                                                        // | || [B.2] ACK_RQE   ||
            if err := json.Unmarshal(body, &req); err != nil {                                                       // | || [B.2] ACK_UNM   ||
                writeHTTPJSON(w, http.StatusBadRequest,                                                              // | || [B.2] ACK_400   ||
                    map[string]string{"error": "invalid JSON payload"})                                              // | || [B.2] ACK_400B  ||
                return                                                                                               // | || [B.2] ACK_UR    ||
            }                                                                                                        // | || [B.2] ACK_UX    ||
            oid := strings.TrimSpace(req.OutboxID)                                                                   // | || [B.2] ACK_OI    ||
            if oid == "" {                                                                                           // | || [B.2] ACK_O0    ||
                oid = strings.TrimSpace(req.ID)                                                                      // | || [B.2] ACK_O1    ||
            }                                                                                                        // | || [B.2] ACK_O0E   ||
            rec, err := SubmitPhoneRequest(cfg, PhoneIngressRequest{                                                 // | || [B.2] ACK_SUB   ||
                Kind: "ack", OutboxID: oid, DeviceID: req.DeviceID, Body: req.Note,                                  // | || [B.2] ACK_SB2   ||
            })                                                                                                       // | || [B.2] ACK_SB3   ||
            if err != nil {                                                                                          // | || [B.2] ACK_SE    ||
                writeHTTPJSON(w, http.StatusInternalServerError,                                                     // | || [B.2] ACK_500   ||
                    map[string]string{"error": err.Error()})                                                         // | || [B.2] ACK_500B  ||
                return                                                                                               // | || [B.2] ACK_SR    ||
            }                                                                                                        // | || [B.2] ACK_SX    ||
            writeHTTPJSON(w, http.StatusOK, rec)                                                                     // | || [B.2] ACK_OK    ||
        }))                                                                                                          // | || [B.2] MUX_ACKE  ||
    mux.HandleFunc("/api/v1/staged", requireAuth(func(w http.ResponseWriter, r *http.Request) {                      // | || [B.2] MUX_STG   ||
        if r.Method != http.MethodGet {                                                                              // | || [B.2] STG_M     ||
            errMsg := "GET required (apply/reject are PC-final only)"                                                // | || [B.2] STG_405M  ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": errMsg})                        // | || [B.2] STG_405   ||
            return                                                                                                   // | || [B.2] STG_MR    ||
        }                                                                                                            // | || [B.2] STG_ME    ||
        items, err := ListStagedChanges(cfg)                                                                         // | || [B.2] STG_LS    ||
        if err != nil {                                                                                              // | || [B.2] STG_LE    ||
            writeHTTPJSON(w, http.StatusInternalServerError,                                                         // | || [B.2] STG_500A  ||
                map[string]string{"error": err.Error()})                                                             // | || [B.2] STG_500B  ||
            return                                                                                                   // | || [B.2] STG_LR    ||
        }                                                                                                            // | || [B.2] STG_LX    ||
        writeHTTPJSON(w, http.StatusOK, map[string]any{"count": len(items), "staged": items})                        // | || [B.2] STG_OK    ||
    }))                                                                                                              // | || [B.2] MUX_STGE  ||
    mux.HandleFunc("/api/v1/gates", requireAuth(func(w http.ResponseWriter, r *http.Request) {                       // | || [B.2] MUX_GT    ||
        if r.Method != http.MethodGet {                                                                              // | || [B.2] GT_M      ||
            errMsg := "GET required (approve/reject are PC-final only)"                                              // | || [B.2] GT_405M   ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": errMsg})                        // | || [B.2] GT_405    ||
            return                                                                                                   // | || [B.2] GT_MR     ||
        }                                                                                                            // | || [B.2] GT_ME     ||
        items, err := ListGateTickets(cfg)                                                                           // | || [B.2] GT_LS     ||
        if err != nil {                                                                                              // | || [B.2] GT_LE     ||
            writeHTTPJSON(w, http.StatusInternalServerError,                                                         // | || [B.2] GT_500A   ||
                map[string]string{"error": err.Error()})                                                             // | || [B.2] GT_500B   ||
            return                                                                                                   // | || [B.2] GT_LR     ||
        }                                                                                                            // | || [B.2] GT_LX     ||
        writeHTTPJSON(w, http.StatusOK, map[string]any{"count": len(items), "gates": items})                         // | || [B.2] GT_OK     ||
    }))                                                                                                              // | || [B.2] MUX_GTE   ||
    mux.HandleFunc("/api/v1/live-token", requireAuth(func(w http.ResponseWriter, r *http.Request) {                  // | || [B.2] MUX_LT    ||
        if r.Method != http.MethodPost {                                                                             // | || [B.2] LT_M      ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                            // | || [B.2] LT_405    ||
                map[string]string{"error": "POST required"})                                                         // | || [B.2] LT_405B   ||
            return                                                                                                   // | || [B.2] LT_MR     ||
        }                                                                                                            // | || [B.2] LT_ME     ||
        dryRun := r.URL.Query().Get("dry_run") == "true"                                                             // | || [B.2] LT_DR     ||
        rec, err := MintGeminiLiveEphemeralToken(cfg, dryRun)                                                        // | || [B.2] LT_MNT    ||
        if err != nil {                                                                                              // | || [B.2] LT_ER     ||
            writeHTTPJSON(w, http.StatusBadGateway, rec)                                                             // | || [B.2] LT_502    ||
            return                                                                                                   // | || [B.2] LT_ERR    ||
        }                                                                                                            // | || [B.2] LT_EX     ||
        writeHTTPJSON(w, http.StatusOK, rec)                                                                         // | || [B.2] LT_OK     ||
    }))                                                                                                              // | || [B.2] MUX_LTE   ||
    mux.HandleFunc("/mcp", requireAuth(NewMCPHTTPHandler(cfg, OriginRemotePhone)))                                   // | || [B.2] MUX_MCP   ||
    return mux                                                                                                       // | || [B.2] MUX_RET   ||
}                                                                                                                    // | || [B.2] FN_NAHME  ||
// NewMCPHTTPHandler implements MCP Streamable HTTP (2025-03-26) over JSON.                                          // | || [B.2] DOC_NMH   ||
func NewMCPHTTPHandler(cfg AirlockConfig, origin string) http.HandlerFunc {                                          // | || [B.2] FN_NMH    ||
    return func(w http.ResponseWriter, r *http.Request) {                                                            // | || [B.2] NMH_FN    ||
        switch r.Method {                                                                                            // | || [B.2] NMH_SW    ||
        case http.MethodDelete:                                                                                      // | || [B.2] NMH_DEL   ||
            w.WriteHeader(http.StatusOK)                                                                             // | || [B.2] NMH_200   ||
            return                                                                                                   // | || [B.2] NMH_DR    ||
        case http.MethodGet:                                                                                         // | || [B.2] NMH_GET   ||
            errMsg := "use POST /mcp with JSON-RPC 2.0 payloads (stateless Streamable HTTP)"                         // | || [B.2] NMH_GM    ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": errMsg})                        // | || [B.2] NMH_405G  ||
            return                                                                                                   // | || [B.2] NMH_GR    ||
        case http.MethodPost:                                                                                        // | || [B.2] NMH_POST  ||
        default:                                                                                                     // | || [B.2] NMH_DEF   ||
            writeHTTPJSON(w, http.StatusMethodNotAllowed,                                                            // | || [B.2] NMH_405   ||
                map[string]string{"error": "POST required"})                                                         // | || [B.2] NMH_405B  ||
            return                                                                                                   // | || [B.2] NMH_DFR   ||
        }                                                                                                            // | || [B.2] NMH_SWE   ||
        body, err := io.ReadAll(io.LimitReader(r.Body, maxMCPHTTPBodyBytes))                                         // | || [B.2] NMH_RD    ||
        if err != nil {                                                                                              // | || [B.2] NMH_RE    ||
            eResp := mcpErrResp(json.RawMessage("null"), mcpErrParse, "read error")                                  // | || [B.2] NMH_RE1   ||
            writeHTTPJSON(w, http.StatusBadRequest, eResp)                                                           // | || [B.2] NMH_RE2   ||
            return                                                                                                   // | || [B.2] NMH_RR    ||
        }                                                                                                            // | || [B.2] NMH_RX    ||
        trimmed := bytes.TrimSpace(body)                                                                             // | || [B.2] NMH_TR    ||
        if len(trimmed) == 0 {                                                                                       // | || [B.2] NMH_E0    ||
            eResp := mcpErrResp(json.RawMessage("null"), mcpErrParse, "empty body")                                  // | || [B.2] NMH_E01   ||
            writeHTTPJSON(w, http.StatusBadRequest, eResp)                                                           // | || [B.2] NMH_E02   ||
            return                                                                                                   // | || [B.2] NMH_E0R   ||
        }                                                                                                            // | || [B.2] NMH_E0X   ||
        sid := r.Header.Get(mcpSessionHeaderName)                                                                    // | || [B.2] NMH_SID   ||
        if sid == "" {                                                                                               // | || [B.2] NMH_S0    ||
            sid = makeAirlockID("mcp")                                                                               // | || [B.2] NMH_SMK   ||
        }                                                                                                            // | || [B.2] NMH_S0E   ||
        w.Header().Set(mcpSessionHeaderName, sid)                                                                    // | || [B.2] NMH_SHD   ||
        if trimmed[0] == '[' {                                                                                       // | || [B.2] NMH_BAT   ||
            var batch []MCPRequest                                                                                   // | || [B.2] NMH_BV    ||
            if err := json.Unmarshal(trimmed, &batch); err != nil {                                                  // | || [B.2] NMH_BU    ||
                eResp := mcpErrResp(json.RawMessage("null"), mcpErrParse, "invalid batch JSON")                      // | || [B.2] NMH_BU1   ||
                writeHTTPJSON(w, http.StatusBadRequest, eResp)                                                       // | || [B.2] NMH_BU2   ||
                return                                                                                               // | || [B.2] NMH_BUR   ||
            }                                                                                                        // | || [B.2] NMH_BUX   ||
            var responses []*MCPResponse                                                                             // | || [B.2] NMH_BRS   ||
            for _, req := range batch {                                                                              // | || [B.2] NMH_BLP   ||
                if resp := HandleMCPRequest(cfg, origin, req); resp != nil {                                         // | || [B.2] NMH_BH    ||
                    responses = append(responses, resp)                                                              // | || [B.2] NMH_BA    ||
                }                                                                                                    // | || [B.2] NMH_BHE   ||
            }                                                                                                        // | || [B.2] NMH_BLPE  ||
            if len(responses) == 0 {                                                                                 // | || [B.2] NMH_B0    ||
                w.WriteHeader(http.StatusAccepted)                                                                   // | || [B.2] NMH_202   ||
                return                                                                                               // | || [B.2] NMH_B0R   ||
            }                                                                                                        // | || [B.2] NMH_B0E   ||
            writeHTTPJSON(w, http.StatusOK, responses)                                                               // | || [B.2] NMH_BOK   ||
            return                                                                                                   // | || [B.2] NMH_BR    ||
        }                                                                                                            // | || [B.2] NMH_BATE  ||
        var single MCPRequest                                                                                        // | || [B.2] NMH_SG    ||
        if err := json.Unmarshal(trimmed, &single); err != nil {                                                     // | || [B.2] NMH_SU    ||
            eResp := mcpErrResp(json.RawMessage("null"), mcpErrParse, "invalid JSON-RPC object")                     // | || [B.2] NMH_SU1   ||
            writeHTTPJSON(w, http.StatusBadRequest, eResp)                                                           // | || [B.2] NMH_SU2   ||
            return                                                                                                   // | || [B.2] NMH_SUR   ||
        }                                                                                                            // | || [B.2] NMH_SUX   ||
        resp := HandleMCPRequest(cfg, origin, single)                                                                // | || [B.2] NMH_SH    ||
        if resp == nil {                                                                                             // | || [B.2] NMH_SN    ||
            w.WriteHeader(http.StatusAccepted)                                                                       // | || [B.2] NMH_S202  ||
            return                                                                                                   // | || [B.2] NMH_SNR   ||
        }                                                                                                            // | || [B.2] NMH_SNE   ||
        writeHTTPJSON(w, http.StatusOK, resp)                                                                        // | || [B.2] NMH_OK    ||
    }                                                                                                                // | || [B.2] NMH_FNE   ||
}                                                                                                                    // | || [B.2] FN_NMHE   ||
// ServeAirlockHTTP listens on bindAddr and serves the HUD, REST API & /mcp cleanly.                                 // | || [B.2] DOC_SAH   ||
func ServeAirlockHTTP(cfg AirlockConfig, bindAddr string, out io.Writer) error {                                     // | || [B.2] FN_SAH    ||
    _, masked, err := EnsureAirlockToken(cfg.AirlockRoot, false)                                                     // | || [B.2] SAH_TK    ||
    if err != nil {                                                                                                  // | || [B.2] SAH_TE    ||
        return err                                                                                                   // | || [B.2] SAH_TR    ||
    }                                                                                                                // | || [B.2] SAH_TX    ||
    srv := &http.Server{                                                                                             // | || [B.2] SAH_S1    ||
        Addr: bindAddr, Handler: NewAirlockHTTPMux(cfg),                                                             // | || [B.2] SAH_S2    ||
        ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,                                          // | || [B.2] SAH_S3    ||
        WriteTimeout: 130 * time.Second, IdleTimeout: 60 * time.Second,                                              // | || [B.2] SAH_S4    ||
    }                                                                                                                // | || [B.2] SAH_SE    ||
    _, _ = fmt.Fprintf(out, "CPI_SI_AIRLOCK_HTTP_READY bind=%s token=%s mcp=/mcp hud=/\n",                           // | || [B.2] SAH_W1    ||
        bindAddr, masked)                                                                                            // | || [B.2] SAH_W2    ||
    return srv.ListenAndServe()                                                                                      // | || [B.2] SAH_RET   ||
}                                                                                                                    // | || [B.2] FN_SAHE   ||
func extractBearerToken(r *http.Request) string {                                                                    // | || [B.2] FN_EBT    ||
    auth := strings.TrimSpace(r.Header.Get("Authorization"))                                                         // | || [B.2] EBT_A     ||
    if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {                                                     // | || [B.2] EBT_B     ||
        return strings.TrimSpace(auth[7:])                                                                           // | || [B.2] EBT_BR    ||
    }                                                                                                                // | || [B.2] EBT_BE    ||
    return strings.TrimSpace(r.Header.Get("X-CPISI-Token"))                                                          // | || [B.2] EBT_RET   ||
}                                                                                                                    // | || [B.2] FN_EBTE   ||
func writeHTTPJSON(w http.ResponseWriter, code int, v any) {                                                         // | || [B.2] FN_WHJ    ||
    w.Header().Set("Content-Type", mcpContentTypeJSON)                                                               // | || [B.2] WHJ_CT    ||
    w.Header().Set("Cache-Control", "no-store")                                                                      // | || [B.2] WHJ_CC    ||
    w.WriteHeader(code)                                                                                              // | || [B.2] WHJ_CD    ||
    _ = json.NewEncoder(w).Encode(v)                                                                                 // | || [B.2] WHJ_ENC   ||
}                                                                                                                    // | || [B.2] FN_WHJE   ||
func companionWebHUDHTML() string {                                                                                  // | || [B.2] FN_HUD    ||
    return "<!doctype html>\n<html lang=\"en\">\n<head>\n<meta charset=\"utf-8\">\n" +                               // | || [B.2] HUD_01    ||
        "<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">\n" +                                // | || [B.2] HUD_02    ||
        "<title>CPI-SI Light IDE Companion (&lt;-&gt; Full PC IDE)</title>\n<style>\n" +                             // | || [B.2] HUD_03    ||
        ":root{--bg:#0d1117;--card:#161b22;--bd:#30363d;--fg:#e6edf3;--mut:#8b949e;" +                               // | || [B.2] HUD_04    ||
        "--ok:#3fb950;--aw:#d29922;--rb:#f85149;--acc:#58a6ff}\n" +                                                  // | || [B.2] HUD_05    ||
        "*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--fg);" +                              // | || [B.2] HUD_06    ||
        "font:15px/1.45 system-ui,-apple-system,sans-serif;padding:14px}\n" +                                        // | || [B.2] HUD_07    ||
        ".wrap{max-width:860px;margin:0 auto}.hdr{display:flex;justify-content:space-between;" +                     // | || [B.2] HUD_08    ||
        "align-items:center;flex-wrap:wrap;gap:8px;margin-bottom:12px}\n" +                                          // | || [B.2] HUD_09    ||
        ".badge{padding:4px 10px;border-radius:999px;font-size:12px;font-weight:700;" +                              // | || [B.2] HUD_10    ||
        "background:#1f2937;border:1px solid var(--bd)}\n" +                                                         // | || [B.2] HUD_11    ||
        ".card{background:var(--card);border:1px solid var(--bd);border-radius:10px;" +                              // | || [B.2] HUD_12    ||
        "padding:14px;margin-bottom:12px}\n" +                                                                       // | || [B.2] HUD_13    ||
        "h1{font-size:18px;margin:0}h2{font-size:15px;margin:0 0 8px;color:var(--acc)}\n" +                          // | || [B.2] HUD_14    ||
        "input,textarea,select{width:100%;background:#0b0f14;color:var(--fg);" +                                     // | || [B.2] HUD_15    ||
        "border:1px solid var(--bd);border-radius:8px;padding:9px;margin:5px 0 10px;" +                              // | || [B.2] HUD_16    ||
        "font:inherit}\ntextarea{min-height:82px;font-family:ui-monospace,monospace;" +                              // | || [B.2] HUD_17    ||
        "font-size:13px}\nbutton{background:#238636;color:#fff;border:0;border-radius:8px;" +                        // | || [B.2] HUD_18    ||
        "padding:9px 14px;font-weight:600;cursor:pointer;margin-right:6px}\n" +                                      // | || [B.2] HUD_19    ||
        "button.sec{background:#21262d;border:1px solid var(--bd)}\n" +                                              // | || [B.2] HUD_20    ||
        "pre{background:#0b0f14;border:1px solid var(--bd);border-radius:8px;padding:10px;" +                        // | || [B.2] HUD_21    ||
        "overflow:auto;font-size:12px;max-height:260px}\n" +                                                         // | || [B.2] HUD_22    ||
        ".row{display:grid;grid-template-columns:1fr 1fr;gap:10px}" +                                                // | || [B.2] HUD_23    ||
        "@media(max-width:640px){.row{grid-template-columns:1fr}}\n" +                                               // | || [B.2] HUD_24    ||
        ".mut{color:var(--mut);font-size:12px}\n</style>\n</head>\n<body>\n<div class=\"wrap\">\n" +                 // | || [B.2] HUD_25    ||
        "  <div class=\"hdr\">\n    <h1>CPI-SI Light IDE Companion (&lt;-&gt; Full PC IDE)</h1>\n" +                 // | || [B.2] HUD_26    ||
        "    <span class=\"badge\" id=\"posture\">0:AWAIT (UNPAIRED)</span>\n  </div>\n" +                           // | || [B.2] HUD_27    ||
        "  <div class=\"card\">\n    <h2>Pairing Token (Session-Only Memory)</h2>\n" +                               // | || [B.2] HUD_28    ||
        "    <input id=\"tok\" type=\"password\" " +                                                                 // | || [B.2] HUD_29    ||
        "placeholder=\"Paste token from PC: cpisi-airlock --token --reveal\">\n" +                                   // | || [B.2] HUD_30    ||
        "    <button onclick=\"saveTok()\">Pair &amp; Refresh</button>\n" +                                          // | || [B.2] HUD_31    ||
        "    <button class=\"sec\" onclick=\"refreshAll()\">Refresh Status + Outbox</button>\n" +                    // | || [B.2] HUD_32    ||
        "    <p class=\"mut\">Pocket Light IDE (80-90% Docs &amp; Planning -&gt; " +                                 // | || [B.2] HUD_33    ||
        "_PHONE_REVIEW/docs_and_plans/, 10-20% Scripts &amp; Repo Copies -&gt; " +                                   // | || [B.2] HUD_34    ||
        "_PHONE_REVIEW/&lt;path&gt;). Non-Regression Law: safe verbs &amp; simple additive " +                       // | || [B.2] HUD_35    ||
        "installs run cleanly; escalated commands queue for PC review; Zero-Brick hard-blocks." +                    // | || [B.2] HUD_36    ||
        "</p>\n  </div>\n  <div class=\"row\">\n    <div class=\"card\">\n" +                                        // | || [B.2] HUD_37    ||
        "      <h2>Docs &amp; Planning (+1:CLEAR Unhindered)</h2>\n" +                                               // | || [B.2] HUD_38    ||
        "      <input id=\"nTitle\" placeholder=\"Doc, plan, or field note title\">\n" +                             // | || [B.2] HUD_39    ||
        "      <textarea id=\"nBody\" placeholder=\"Outline, note, or voice transcript...\">" +                      // | || [B.2] HUD_40    ||
        "</textarea>\n      <button onclick=\"sendNote()\">Send to _PHONE_REVIEW/docs_and_plans/" +                  // | || [B.2] HUD_41    ||
        "</button>\n    </div>\n    <div class=\"card\">\n" +                                                        // | || [B.2] HUD_42    ||
        "      <h2>Ring-1 Safe / Ring-2 Escalated PC Action</h2>\n      <select id=\"verb\">\n" +                    // | || [B.2] HUD_43    ||
        "        <option value=\"status\">status (Ring-1 Auto-Safe)</option>\n" +                                    // | || [B.2] HUD_44    ||
        "        <option value=\"bios-audit\">bios-audit (Ring-1 Auto-Safe)</option>\n" +                            // | || [B.2] HUD_45    ||
        "        <option value=\"watchman\">watchman (Ring-1 Auto-Safe)</option>\n" +                                // | || [B.2] HUD_46    ||
        "        <option value=\"airlock-staged\">airlock-staged (Ring-1 Auto-Safe)</option>\n" +                    // | || [B.2] HUD_47    ||
        "        <option value=\"links-check\">links-check (Ring-1 Auto-Safe)</option>\n" +                          // | || [B.2] HUD_48    ||
        "        <option value=\"bridge-status\">bridge-status (Ring-1 Auto-Safe)</option>\n" +                      // | || [B.2] HUD_49    ||
        "        <option value=\"bridge-pull\">bridge-pull (Ring-1 Auto-Safe)</option>\n" +                          // | || [B.2] HUD_50    ||
        "        <option value=\"tui-status\">tui-status (Ring-1 Auto-Safe)</option>\n" +                            // | || [B.2] HUD_51    ||
        "        <option value=\"bridge-sync\">bridge-sync (Ring-2 PC Gate Ticket)</option>\n" +                     // | || [B.2] HUD_52    ||
        "        <option value=\"build\">build (Ring-2 PC Gate Ticket)</option>\n" +                                 // | || [B.2] HUD_53    ||
        "        <option value=\"\">-- Custom Command Args Below --</option>\n      </select>\n" +                   // | || [B.2] HUD_54    ||
        "      <input id=\"aCmd\" placeholder=\"Optional cmd args (e.g., go install tool)\">\n" +                    // | || [B.2] HUD_55    ||
        "      <input id=\"aRat\" placeholder=\"Rationale (optional)\">\n" +                                         // | || [B.2] HUD_56    ||
        "      <button onclick=\"runAction()\">Dispatch Action</button>\n    </div>\n  </div>\n" +                   // | || [B.2] HUD_57    ||
        "  <div class=\"card\">\n" +                                                                                 // | || [B.2] HUD_58    ||
        "    <h2>Stage Script or Repo File Copy into _PHONE_REVIEW/ (0:AWAIT)</h2>\n" +                              // | || [B.2] HUD_59    ||
        "    <input id=\"sPath\" placeholder=\"Repo-relative path (e.g., scripts/helper.sh)\">\n" +                  // | || [B.2] HUD_60    ||
        "    <input id=\"sTitle\" placeholder=\"Short change summary\">\n" +                                         // | || [B.2] HUD_61    ||
        "    <textarea id=\"sBody\" placeholder=\"Full script or modified file copy\"></textarea>" +                 // | || [B.2] HUD_62    ||
        "\n    <button onclick=\"stageChange()\">Stage Copy in _PHONE_REVIEW/</button>\n" +                          // | || [B.2] HUD_63    ||
        "  </div>\n  <div class=\"card\">\n    <h2>PC -&gt; Phone Outbox &amp; Live Receipt</h2>" +                  // | || [B.2] HUD_64    ||
        "\n    <pre id=\"out\">Pair above to load PC status and outbox cards.</pre>\n  </div>\n" +                   // | || [B.2] HUD_65    ||
        "</div>\n<script>\nconst $=id=>document.getElementById(id);\n" +                                             // | || [B.2] HUD_66    ||
        "if(sessionStorage.cpisiTok)$('tok').value=sessionStorage.cpisiTok;\n" +                                     // | || [B.2] HUD_67    ||
        "function hdr(){return {'Content-Type':'application/json'," +                                                // | || [B.2] HUD_68    ||
        "'Authorization':'Bearer '+(sessionStorage.cpisiTok||'')};}\n" +                                             // | || [B.2] HUD_69    ||
        "async function api(p,o){const r=await fetch(p,o);const t=await r.text();" +                                 // | || [B.2] HUD_70    ||
        "try{return {s:r.status,d:JSON.parse(t)};}catch{return {s:r.status,d:t};}}\n" +                              // | || [B.2] HUD_71    ||
        "async function saveTok(){sessionStorage.cpisiTok=$('tok').value.trim();" +                                  // | || [B.2] HUD_72    ||
        "await refreshAll();}\nasync function refreshAll(){\n" +                                                     // | || [B.2] HUD_73    ||
        "  const st=await api('/api/v1/status',{headers:hdr()});\n" +                                                // | || [B.2] HUD_74    ||
        "  const ob=await api('/api/v1/pc-to-phone?limit=10',{headers:hdr()});\n" +                                  // | || [B.2] HUD_75    ||
        "  if(st.s===200){$('posture').textContent=st.d.t4_posture+' | review='+" +                                  // | || [B.2] HUD_76    ||
        "st.d.pending_staged_count+' gates='+st.d.pending_gates_count;}\n" +                                         // | || [B.2] HUD_77    ||
        "  $('out').textContent=JSON.stringify({status:st.d,outbox:ob.d},null,2);\n}\n" +                            // | || [B.2] HUD_78    ||
        "async function sendNote(){\n  const b={kind:'note',title:$('nTitle').value," +                              // | || [B.2] HUD_79    ||
        "body:$('nBody').value,device_id:'light-ide-hud'};\n" +                                                      // | || [B.2] HUD_80    ||
        "  const r=await api('/api/v1/phone-to-pc',{method:'POST',headers:hdr()," +                                  // | || [B.2] HUD_81    ||
        "body:JSON.stringify(b)});\n  $('out').textContent=JSON.stringify(r.d,null,2);\n}\n" +                       // | || [B.2] HUD_82    ||
        "async function runAction(){\n  const rawCmd=$('aCmd').value.trim();\n" +                                    // | || [B.2] HUD_83    ||
        "  const p={kind:'action',action_verb:$('verb').value,rationale:$('aRat').value," +                          // | || [B.2] HUD_84    ||
        "device_id:'light-ide-hud'};\n" +                                                                            // | || [B.2] HUD_85    ||
        "  if(rawCmd){p.action_verb='';p.cmd_args=rawCmd.split(/\\s+/);}\n" +                                        // | || [B.2] HUD_86    ||
        "  const r=await api('/api/v1/phone-to-pc',{method:'POST',headers:hdr()," +                                  // | || [B.2] HUD_87    ||
        "body:JSON.stringify(p)});\n  $('out').textContent=JSON.stringify(r.d,null,2);\n}\n" +                       // | || [B.2] HUD_88    ||
        "async function stageChange(){\n  const b={kind:'stage',target_path:$('sPath').value," +                     // | || [B.2] HUD_89    ||
        "title:$('sTitle').value,proposed_content:$('sBody').value,device_id:'light-ide-hud'};\n" +                  // | || [B.2] HUD_90    ||
        "  const r=await api('/api/v1/phone-to-pc',{method:'POST',headers:hdr()," +                                  // | || [B.2] HUD_91    ||
        "body:JSON.stringify(b)});\n  $('out').textContent=JSON.stringify(r.d,null,2);\n}\n" +                       // | || [B.2] HUD_92    ||
        "</script>\n</body>\n</html>\n"                                                                              // | || [B.2] HUD_93    ||
}                                                                                                                    // | || [B.2] FN_HUDE   ||
func newMemHTTPWriter() *memHTTPWriter {                                                                             // | || [B.2] FN_MHW    ||
    return &memHTTPWriter{header: make(http.Header), code: http.StatusOK}                                            // | || [B.2] MHW_RET   ||
}                                                                                                                    // | || [B.2] FN_MHWE   ||
func (m *memHTTPWriter) Header() http.Header         { return m.header }                                             // | || [B.2] MHW_HDR   ||
func (m *memHTTPWriter) WriteHeader(statusCode int)  { m.code = statusCode }                                         // | || [B.2] MHW_WH    ||
func (m *memHTTPWriter) Write(p []byte) (int, error) { return m.body.Write(p) }                                      // | || [B.2] MHW_WR    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Bridge MCP Protocol Selector | Z=0 PROTOCOL ]--------------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Projects an optional `*MCPResponse` cleanly onto Quad-State `BridgeMCPStatusCode`.                  | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Feeds Block 4 `BridgeMCPTriadGate` & 16B `BridgeMCPProofSheet` without spawning sockets.            | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil yields `0:AWAIT`; JSON-RPC error yields `-1:ROLLBACK`; clean response yields `+1:PROCEED`.      | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State MCP Response Evaluator ([MIN/REQ]) ]---------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: MCPResponse to T4 Polarity Projection ] - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// BridgeMCPProtocolStatus projects an optional MCPResponse onto BridgeMCPStatusCode cleanly.                        // | || [B.3] DOC_BMPS  ||
func BridgeMCPProtocolStatus(resp *MCPResponse) BridgeMCPStatusCode {                                                // | || [B.3] FN_BMPS   ||
    if resp == nil {                                                                                                 // | || [B.3] CHK_NIL   ||
        return BridgeMCPStatusAwait                                                                                  // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if resp.Error != nil {                                                                                           // | || [B.3] CHK_ERR   ||
        return BridgeMCPStatusRollback                                                                               // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_ERR   ||
    return BridgeMCPStatusProceed                                                                                  // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_BMPSE  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Bridges local PC IDE and remote mobile HUD safely with zero remote PC-final apply.     : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs 12-PC vs 7-phone MCP JSON-RPC 2.0 dispatch with Bearer-gated REST routes   : || [B.4] INTERMED  ||
// ||   :   and a zero-dep Companion Web HUD cleanly inside `B.1..B.3` free of raw multiline backtick walls.            : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Deterministic Layer-3 Y-Space dual-transport MCP engine                 : || [B.4] ENGINE    ||
// ||   :   (`class=go_body.pkg`, `no_leak=true`) feeding Block 4 calipers & 16B Proof Sheets cleanly.                  : || [B.4] ENGINE+   ||
// ||   : @body_contract class=go_body.pkg | archetype=operational | subsystems=3 | zero_deps=true | cgo=false          : || [B.4] CONTRACT  ||
// ||   : @body_contract+ no_leak=true | audience=tri | schema_tier=standard | subsections=3 | groups=3                 : || [B.4] CONTRACT+ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [B.4] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 4: AUDIT PROCEDURES BLOCK | [V&V] T4 INTERLOCK | AUDIT --> CLOSING | Bridge MCP 4x4 DAR      | [Z:+1] AUDIT   || [Z:+1] AUDIT    ||
// || Level 2 Rooms: [A.0] Index | [A.1] Verify | [A.2] Validate | [A.3] Triad+DAR | [A.4] Emerge | [A.5] Proof | [A.6]   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ A.0: QA INDEX & Cell-Level 4x4 DAR Map (A.0 -> A.1..A.6 | AUDIT --> CLOSING) | Z=0 BENCH ]------------------+ || [A.0] QA_INDEX  ||
// || | - [class] go_audit.pkg : Zero-dep Go 1.26 Layer-3 4x4 DAR bench, Signal Triad, DAR map & 16B Proof Sheet.       | || [A.0] HOST_CLS  ||
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyBridgeMCPCalipers` pinning Rev 5, 12-vs-7 tool counts & body cap.     | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `BridgeMCPBoundsProbe` & `PreflightBridgeMCP` proving auth & tool denial.    | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `BridgeMCPTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.   | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/bridge_mcp_test.go`).| || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildBridgeMCPProofSheet` (16B POD, 1x eval, earned baton).      | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (nil resp) | -1:ROLLBACK (RPC error) | NULL:HALT (pin/tempdir fail).         | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Bridge MCP Calipers) | Z=0 CALIBERS ]-------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDBridgeMCP`, 12-PC vs 7-Phone counts, 320 KiB cap & T4 polarity pins.       | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps asymmetric origin boundaries invariant ahead of live Stdio/HTTP request dispatch.             | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure predicate evaluated first inside `BuildBridgeMCPProofSheet` without binding sockets.           | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, Asymmetric Tool Count & T4 Polarity Calipers ] - - - - - - - - - - - - - - - - - | || [GRP] A.1.1.a   ||
// VerifyBridgeMCPCalipers returns true iff all immutable Block 2 MCP bounds remain consistent.                      // | || [A.1] DOC_CAL   ||
func VerifyBridgeMCPCalipers() bool {                                                                                // | || [A.1] FN_CAL    ||
    return BridgeMCPInterfaceRev == 5 && ModuleIDBridgeMCP != "" &&                                                  // | || [A.1] REV_PIN   ||
        mcpToolCountLocalPC == 12 && mcpToolCountRemotePhone == 7 &&                                                 // | || [A.1] CNT_PIN   ||
        maxMCPHTTPBodyBytes == 320*1024 &&                                                                           // | || [A.1] BODY_PIN  ||
        (BridgeMCPWordMinBits/2) == BridgeMCPTritMinLanes &&                                                         // | || [A.1] LAD_MIN   ||
        (BridgeMCPTritMaxLanes*2) == BridgeMCPWordMaxBits &&                                                         // | || [A.1] LAD_MAX   ||
        BridgeMCPFallbackMin > 0 && BridgeMCPFallbackMin <= BridgeMCPIdealCap &&                                     // | || [A.1] ENV_LO    ||
        BridgeMCPIdealCap <= BridgeMCPMaxCap && BridgeMCPBufferCap >= BridgeMCPFallbackMin &&                        // | || [A.1] ENV_HI    ||
        BridgeMCPBufferCap <= BridgeMCPMaxCap && BridgeMCPErrOk == 0 &&                                              // | || [A.1] CORR_MAX  ||
        BridgeMCPErrFault != 0 && BridgeMCPErrTripwire != 0 &&                                                       // | || [A.1] ERR_PIN   ||
        BridgeMCPStatusProceed == 1 && BridgeMCPStatusAwait == 0 &&                                                  // | || [A.1] T4_HI     ||
        BridgeMCPStatusRollback == -1 && BridgeMCPStatusHalt == -2                                                 // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Hermetic In-Memory MCP & HTTP Probe) | Z=0 RUNTIME PROBE ]----------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `BridgeMCPBoundsProbe` and 4-section `PreflightBridgeMCP()` inside an auto-cleaned tempdir.    | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves MCP initialize, 12-vs-7 asymmetry, 401 Bearer gate, 202 notification & REST round-trip.      | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses in-memory `memHTTPWriter` with zero open ports and cleans tempDir via `defer os.RemoveAll`.    | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Tempdir Preflight Self-Audit ([MIN/REQ]) ]--------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Asymmetric Tool Verification & Bearer Auth Denial Trap ] - - - - - - - - - - - - - - - - - | || [GRP] A.2.1.a   ||
// BridgeMCPBoundsProbe checks capVal against [BridgeMCPFallbackMin..BridgeMCPMaxCap].                               // | || [A.2] DOC_BP    ||
func BridgeMCPBoundsProbe(capVal uint32) BridgeMCPStatusCode {                                                       // | || [A.2] FN_BP     ||
    if capVal < BridgeMCPFallbackMin || capVal > BridgeMCPMaxCap {                                                   // | || [A.2] BP_CHK    ||
        return BridgeMCPStatusRollback                                                                               // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return BridgeMCPStatusProceed                                                                                    // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightBridgeMCP runs a 4-section hermetic audit of MCP + HTTP handlers in a clean tempdir.                     // | || [A.2] DOC_PBM   ||
// @triggers tests/unit/substrate/bridge_mcp_test.go                                                                 // | || [A.2] DOC_PBM2  ||
func PreflightBridgeMCP() CheckResult {                                                                              // | || [A.2] FN_PBM    ||
    const check = "bridge_mcp_preflight_4section"                                                                    // | || [A.2] PBM_CHK   ||
    tempDir, err := os.MkdirTemp("", "cpisi-mcp-preflight-*")                                                        // | || [A.2] PBM_TMP   ||
    if err != nil {                                                                                                  // | || [A.2] PBM_TERR  ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, err.Error())                                    // | || [A.2] PBM_TRET  ||
    }                                                                                                                // | || [A.2] PBM_TE    ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PBM_DEF   ||
    agentsDir := filepath.Join(tempDir, "omnicode", ".agents")                                                       // | || [A.2] PBM_AD    ||
    _ = os.MkdirAll(filepath.Join(agentsDir, "scratchpads", "active"), 0o755)                                        // | || [A.2] PBM_MK    ||
    airRoot := filepath.Join(tempDir, "target", "companion_airlock")                                                 // | || [A.2] PBM_AR    ||
    cfg, err := ResolveAirlockConfig(agentsDir, tempDir, airRoot)                                                    // | || [A.2] PBM_CFG   ||
    if err != nil {                                                                                                  // | || [A.2] PBM_CE    ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, err.Error())                                    // | || [A.2] PBM_CF    ||
    }                                                                                                                // | || [A.2] PBM_CX    ||
    if _, err := InitAirlock(cfg); err != nil {                                                                      // | || [A.2] PBM_IN    ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, err.Error())                                    // | || [A.2] PBM_IF    ||
    }                                                                                                                // | || [A.2] PBM_IE    ||
    rawTok, _, err := EnsureAirlockToken(cfg.AirlockRoot, false)                                                     // | || [A.2] PBM_TK    ||
    if err != nil {                                                                                                  // | || [A.2] PBM_TKE   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, err.Error())                                    // | || [A.2] PBM_TKF   ||
    }                                                                                                                // | || [A.2] PBM_TKX   ||
    initResp := HandleMCPRequest(cfg, OriginLocalPC, MCPRequest{                                                     // | || [A.2] PBM_S1    ||
        JSONRPC: "2.0", ID: json.RawMessage("1"), Method: "initialize",                                              // | || [A.2] PBM_S1A   ||
        Params: json.RawMessage(`{"protocolVersion":"2025-03-26"}`),                                                 // | || [A.2] PBM_S1B   ||
    })                                                                                                               // | || [A.2] PBM_S1E   ||
    if initResp == nil || initResp.Error != nil {                                                                    // | || [A.2] PBM_S1C   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, "Sec 1 initialize failed")                      // | || [A.2] PBM_S1F   ||
    }                                                                                                                // | || [A.2] PBM_S1CE  ||
    pcTools := mcpToolsForOrigin(OriginLocalPC)                                                                      // | || [A.2] PBM_PC    ||
    phoneTools := mcpToolsForOrigin(OriginRemotePhone)                                                               // | || [A.2] PBM_PH    ||
    if len(pcTools) != mcpToolCountLocalPC || len(phoneTools) != mcpToolCountRemotePhone {                           // | || [A.2] PBM_AS    ||
        msg := fmt.Sprintf("Sec 1 tool asymmetry mismatch: pc=%d phone=%d",                                          // | || [A.2] PBM_AM1   ||
            len(pcTools), len(phoneTools))                                                                           // | || [A.2] PBM_AM2   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, msg)                                            // | || [A.2] PBM_AF    ||
    }                                                                                                                // | || [A.2] PBM_ASE   ||
    mux := NewAirlockHTTPMux(cfg)                                                                                    // | || [A.2] PBM_MX    ||
    w401 := newMemHTTPWriter()                                                                                       // | || [A.2] PBM_W4    ||
    req401, _ := http.NewRequest(http.MethodGet, "/api/v1/status", nil)                                              // | || [A.2] PBM_R4    ||
    mux.ServeHTTP(w401, req401)                                                                                      // | || [A.2] PBM_SV4   ||
    if w401.code != http.StatusUnauthorized {                                                                        // | || [A.2] PBM_C4    ||
        msg := fmt.Sprintf("Sec 2 expected 401, got %d", w401.code)                                                  // | || [A.2] PBM_M4    ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, msg)                                            // | || [A.2] PBM_F4    ||
    }                                                                                                                // | || [A.2] PBM_C4E   ||
    denyParams := `{"name":"cpisi_pc_decide_staged",` +                                                              // | || [A.2] PBM_DP1   ||
        `"arguments":{"stage_id":"stg_1","decision":"apply"}}`                                                       // | || [A.2] PBM_DP2   ||
    denyResp := HandleMCPRequest(cfg, OriginRemotePhone, MCPRequest{                                                 // | || [A.2] PBM_DN    ||
        JSONRPC: "2.0", ID: json.RawMessage("2"), Method: "tools/call",                                              // | || [A.2] PBM_DNA   ||
        Params: json.RawMessage(denyParams),                                                                         // | || [A.2] PBM_DNB   ||
    })                                                                                                               // | || [A.2] PBM_DNE   ||
    if denyResp == nil || denyResp.Result == nil {                                                                   // | || [A.2] PBM_DNC   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check,                                                 // | || [A.2] PBM_DNF1  ||
            "Sec 2 remote PC-tool call returned empty response")                                                     // | || [A.2] PBM_DNF2  ||
    }                                                                                                                // | || [A.2] PBM_DNCE  ||
    callRes, ok := denyResp.Result.(mcpCallResult)                                                                   // | || [A.2] PBM_CR    ||
    if !ok || !callRes.IsError {                                                                                     // | || [A.2] PBM_CRC   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check,                                                 // | || [A.2] PBM_CRF1  ||
            "Sec 2 remote PC-tool call was not marked isError")                                                      // | || [A.2] PBM_CRF2  ||
    }                                                                                                                // | || [A.2] PBM_CRE   ||
    w202 := newMemHTTPWriter()                                                                                       // | || [A.2] PBM_W2    ||
    notifBody := `{"jsonrpc":"2.0","method":"notifications/initialized"}`                                            // | || [A.2] PBM_NB    ||
    reqNotif, _ := http.NewRequest(http.MethodPost, "/mcp", strings.NewReader(notifBody))                            // | || [A.2] PBM_RN    ||
    reqNotif.Header.Set("Authorization", "Bearer "+rawTok)                                                           // | || [A.2] PBM_RH    ||
    mux.ServeHTTP(w202, reqNotif)                                                                                    // | || [A.2] PBM_SVN   ||
    if w202.code != http.StatusAccepted {                                                                            // | || [A.2] PBM_CN    ||
        msg := fmt.Sprintf("Sec 3 expected 202 for notification, got %d", w202.code)                                 // | || [A.2] PBM_MN    ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, msg)                                            // | || [A.2] PBM_FN    ||
    }                                                                                                                // | || [A.2] PBM_CNE   ||
    wNote := newMemHTTPWriter()                                                                                      // | || [A.2] PBM_WN    ||
    noteBody := `{"kind":"note","title":"Preflight","body":"hello pc","device_id":"phone"}`                          // | || [A.2] PBM_NTB   ||
    reqNote, _ := http.NewRequest(http.MethodPost, "/api/v1/phone-to-pc",                                            // | || [A.2] PBM_RNT1  ||
        strings.NewReader(noteBody))                                                                                 // | || [A.2] PBM_RNT2  ||
    reqNote.Header.Set("Authorization", "Bearer "+rawTok)                                                            // | || [A.2] PBM_RNH   ||
    mux.ServeHTTP(wNote, reqNote)                                                                                    // | || [A.2] PBM_SVNT  ||
    noteOK := wNote.code == http.StatusOK &&                                                                         // | || [A.2] PBM_CNT1  ||
        strings.Contains(wNote.body.String(), AirlockTierPassThrough)                                                // | || [A.2] PBM_CNT2  ||
    if !noteOK {                                                                                                     // | || [A.2] PBM_CNT   ||
        msg := fmt.Sprintf("Sec 4 REST note failed: %d %s", wNote.code, wNote.body.String())                         // | || [A.2] PBM_MNT   ||
        return CheckFail(SeverityCritical, ModuleIDBridgeMCP, check, msg)                                            // | || [A.2] PBM_FNT   ||
    }                                                                                                                // | || [A.2] PBM_CNTE  ||
    return CheckPass(ModuleIDBridgeMCP, check,                                                                       // | || [A.2] PBM_OK1   ||
        "Dual-transport MCP (12 PC / 7 Phone) & Bearer HTTP API passed all 4 gates.")                              // ==| || [A.2] PBM_OK2   ||
}                                                                                                                    // | || [A.2] FN_PBME   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `BridgeMCPTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.     | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`BridgeMCPStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.   | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyBridgeMCPCalipers`, `PreflightBridgeMCP` & `BridgeMCPProtocolStatus` cleanly.       | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// BridgeMCPTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                        // | || [A.3] DOC_TG    ||
func BridgeMCPTriadGate(resp *MCPResponse) BridgeMCPStatusCode {                                                     // | || [A.3] FN_TG     ||
    if !VerifyBridgeMCPCalipers() || !PreflightBridgeMCP().IsPass() {                                                // | || [A.3] TG_WIRE   ||
        return BridgeMCPStatusHalt                                                                                   // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return BridgeMCPProtocolStatus(resp)                                                                           // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pins@R20 | A.2=preflight_mcp@R10 | A.3=mcp_triad_gate@R15 | A.4=bridge_mcp_test@R5           | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-3 MCP bridge cleanly to `tests/unit/substrate/bridge_mcp_test.go` under `-race`.        | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `bridge_mcp_test.go` Command & Scope ] - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestBridgeMCP` | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildBridgeMCPFlightCard + IsReady)      | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `BridgeMCPProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.   | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildBridgeMCPProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >=0`.| || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildBridgeMCPProofSheet synthesizes a 16-byte BridgeMCPProofSheet once (1x) across Sec 1..Sec 4.                 // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= BridgeMCPStatusAwait.                 // | || [A.5] DOC_PS2   ||
func BuildBridgeMCPProofSheet(resp *MCPResponse) BridgeMCPProofSheet {                                               // | || [A.5] FN_PS     ||
    s1 := int8(BridgeMCPStatusRollback)                                                                              // | || [A.5] PS_S1A    ||
    if VerifyBridgeMCPCalipers() {                                                                                   // | || [A.5] PS_S1B    ||
        s1 = int8(BridgeMCPStatusProceed)                                                                            // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(BridgeMCPStatusRollback)                                                                              // | || [A.5] PS_S2A    ||
    if PreflightBridgeMCP().IsPass() {                                                                               // | || [A.5] PS_S2B    ||
        s2 = int8(BridgeMCPStatusProceed)                                                                            // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(BridgeMCPProtocolStatus(resp))                                                                        // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(BridgeMCPStatusHalt)                                                                               // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(BridgeMCPStatusAwait) {                                                                            // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(BridgeMCPStatusRollback)                                                                        // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(BridgeMCPStatusProceed)                                                                      // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(BridgeMCPStatusHalt) {                                                                      // | || [A.5] PS_VLD    ||
        validity = int8(BridgeMCPStatusHalt)                                                                         // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(BridgeMCPStatusRollback)                                                                       // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(BridgeMCPStatusProceed)                                                                     // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(BridgeMCPStatusAwait) {                                                          // | || [A.5] PS_SDD    ||
        soundness = int8(BridgeMCPStatusAwait)                                                                       // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := BridgeMCPErrFault                                                                                         // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(BridgeMCPStatusAwait) {                                                                 // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = BridgeMCPErrOk                                                                                         // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(BridgeMCPStatusHalt) {                                                                      // | || [A.5] PS_HLT    ||
        esc = BridgeMCPErrTripwire                                                                                   // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return BridgeMCPProofSheet{                                                                                      // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                                // | || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Verifies MCP tool asymmetry and Bearer token auth without opening any network ports.   : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `VerifyBridgeMCPCalipers()`, `PreflightBridgeMCP()`, `BridgeMCPTriadGate`, : || [A.6] INTERMED  ||
// ||   :   and 16B `BuildBridgeMCPProofSheet()` cleanly under `go_audit.pkg` with zero side effects on live repos.     : || [A.6] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Complete Layer-3 4x4 DAR cell with O(1) `DAR_MAP`, Signal Triad,        : || [A.6] ENGINE    ||
// ||   :   `tempDir`-scoped cleanup, and monotone T4 Proof Sheet ahead of Block 5 Flight Card execution.               : || [A.6] ENGINE+   ||
// ||   : @audit_contract class=go_audit.pkg | archetype=go_pkg_qa | domain=bridge | subsystems=3                       : || [A.6] CONTRACT  ||
// ||   : @audit_contract+ verify=calipers | validate=go_test_race | self_audit=true | four_sections=true               : || [A.6] CONTRACT+ ||
// ||   : @audit_contract+ live_assertions=true | proof_sheet=true | dar_table=true | dar_cell=true                     : || [A.6] CONTR_3   ||
// ||   : @audit_contract+ signal_triad=true | t4_tripwires=true | bounds_checked=true | non_destructive=true           : || [A.6] CONTR_4   ||
// ||   : @audit_contract+ zero_deps=true | cgo=false | no_leak=true | audience=tri | schema_tier=standard              : || [A.6] CONTR_5   ||
// ||   : @audit_contract+ subsections=5 | groups=5                                                                     : || [A.6] CONTR_6   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [A.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 5: CLOSING BLOCK | [OUTRO] Z-SPACE | CLOSING --> RETURN | Bridge MCP Card & V2 3rd Key       | [Z:+1] CLOSING || [Z:+1] CLOSING  ||
// || Level 2 Chambers: [C.0] Index | [C.1] PLAY | [C.2] PROJECT | [C.3] RECORD | [C.4] COMMIT | [C.5] WITNESS            || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ C.0: Closing Index & Action-Reel Map (C.0 -> C.1..C.5 | CLOSING --> RETURN) | Z=0 INDEX ]-------------------+ || [C.0] INDEX     ||
// || | - [class] go_closing.pkg : Zero-dep Go 1.26 Layer-3 Sandwich Flight Card, Commit Gate & 3rd Key (`bridge_mcp`). | || [C.0] HOST_CLS  ||
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildBridgeMCPFlightCard`, `ExecuteBridgeMCPProcedure`, Ready.  | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `BridgeMCPModuleID`, `BridgeMCPSealed` & Block 4 A.5 proof ref.  | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitBridgeMCP`, `CommitBridgeMCP` & `@closing_contract`.   | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildBridgeMCPProofSheet` once (1x), stamps `BridgeMCPFlightCard` & readiness probes. | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no MCP response commits until Block 4 clears `>= BridgeMCPStatusAwait`.  | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildBridgeMCPFlightCard`, `ExecuteBridgeMCPProcedure`, `IsBridgeMCPReady` & `BridgeMCPStatusLabel`| || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildBridgeMCPFlightCard populates a BridgeMCPFlightCard once (1x) from Block 4 A.5 Proof Sheet.                  // | || [C.1] DOC_FC    ||
func BuildBridgeMCPFlightCard(resp *MCPResponse) BridgeMCPFlightCard {                                               // | || [C.1] FN_FC     ||
    ps := BuildBridgeMCPProofSheet(resp)                                                                             // | || [C.1] FC_GATE   ||
    card := BridgeMCPFlightCard{                                                                                     // | || [C.1] FC_LIT    ||
        DarCode: uint32(ps.EscalationCode), MacroCPI: ps.Sec2Validate, MicroSI: ps.T4Verdict,                        // | || [C.1] FC_DAR    ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteBridgeMCPProcedure gates MCPResponse validation once (1x) via Block 4 A.5 Proof Sheet.                     // | || [C.1] DOC_EX    ||
func ExecuteBridgeMCPProcedure(resp *MCPResponse) (MCPResponse, error) {                                             // | || [C.1] FN_EX     ||
    ps := BuildBridgeMCPProofSheet(resp)                                                                             // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return MCPResponse{}, ErrBridgeMCPPrecondition                                                               // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if resp == nil {                                                                                                 // | || [C.1] NIL_CHK   ||
        return MCPResponse{}, nil                                                                                    // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *resp, nil                                                                                                // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsBridgeMCPReady reports whether substrate/bridge_mcp passes its 4-section Proof Sheet (1x).                      // | || [C.1] DOC_RDY   ||
func IsBridgeMCPReady() bool {                                                                                       // | || [C.1] FN_RDY    ||
    return BuildBridgeMCPProofSheet(nil).EarnedBaton != 0                                                            // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// BridgeMCPStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                        // | || [C.1] DOC_STS   ||
func BridgeMCPStatusLabel() string {                                                                                 // | || [C.1] FN_STS    ||
    if IsBridgeMCPReady() {                                                                                          // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified dual-transport MCP 12-PC/7-Phone server and Bearer HTTP API )              | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil response standby holds calmly at rest ahead of JSON-RPC dispatch )              | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( JSON-RPC error or denied remote PC-only tool caught cleanly without panic )         | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken MCP caliper or hermetic preflight failure locks Layer-3 closed )             | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectBridgeMCPRailLabel projects a BridgeMCPFlightCard onto its Double-Rail posture label.                      // | || [C.2] DOC_PRL   ||
func ProjectBridgeMCPRailLabel(card BridgeMCPFlightCard) string {                                                    // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BridgeMCPStatusHalt) {                                             // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(BridgeMCPStatusRollback) {                                                               // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(BridgeMCPStatusAwait) {                                                                  // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectBridgeMCPTryte5 projects BridgeMCPFlightCard onto its Tryte5 sentinel (243..249).                          // | || [C.2] DOC_PT5   ||
func ProjectBridgeMCPTryte5(card BridgeMCPFlightCard) uint8 {                                                        // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(BridgeMCPStatusHalt) {                                             // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(BridgeMCPStatusRollback) {                                                               // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(BridgeMCPStatusAwait) {                                                                  // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `BridgeMCPModuleID` matching Block 1 `@id` and `BridgeMCPSealed` earned baton constant.   | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// BridgeMCPModuleID publishes the dot-separated module identity matching Block 1 @id.                               // | || [C.3] DOC_ID    ||
const BridgeMCPModuleID string = "cog.agent.tools.cpi_si_cli.bridge_mcp"                                             // | || [C.3] SEAL_ID   ||
// BridgeMCPSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                         // | || [C.3] DOC_SLD   ||
const BridgeMCPSealed uint32 = 1                                                                                   // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitBridgeMCP` / `CommitBridgeMCP` and `@closing_contract`.           | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures MCP cards commit ONLY on verified `+1:PROCEED` or `0:AWAIT` with earned baton.              | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitBridgeMCP` checks POD pins in O(1); `CommitBridgeMCP` returns `(FlightCard, error)`.      | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitBridgeMCP returns true strictly when card satisfies Commit Law invariants cleanly.                       // | || [C.4] DOC_CAN   ||
func CanCommitBridgeMCP(card BridgeMCPFlightCard) bool {                                                             // | || [C.4] FN_CAN    ||
    return BridgeMCPSealed == 1 && BridgeMCPModuleID != "" &&                                                        // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(BridgeMCPStatusAwait) && card.Reserved == 0                      // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitBridgeMCP verifies CanCommitBridgeMCP before returning the verified BridgeMCPFlightCard.                    // | || [C.4] DOC_CMT   ||
func CommitBridgeMCP(card BridgeMCPFlightCard) (BridgeMCPFlightCard, error) {                                        // | || [C.4] FN_CMT    ||
    if !CanCommitBridgeMCP(card) {                                                                                   // | || [C.4] CMT_CHK   ||
        return BridgeMCPFlightCard{}, ErrBridgeMCPPrecondition                                                       // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms dual-transport MCP and Companion HTTP HUD are ready and airlock-guarded.      : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsBridgeMCPReady`, : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-3 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `BridgeMCPModuleID`, `BridgeMCPSealed`, `BridgeMCPFlightCard` & derived ALGO-02 V2 3rd key cleanly.         : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; BridgeMCPFlightCard commits live.  : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil response standby holds calmly at rest ahead of JSON-RPC dispatch.      : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches RPC error or auth deny.    : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken MCP caliper or failed PreflightBridgeMCP locks Layer-3 closed.      : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Mark 9:19 (open:WEB) [C101.22[--+00]]                                                    : || [C.5] THIRD_REF ||
// ||   :   "He answered him, "Unbelieving generation, how long shall I be with you? How long shall I bear with         : || [C.5] THIRD_TXT ||
// ||   :   you? Bring him to me.""                                                                                     : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
