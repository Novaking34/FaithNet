// +======================================================================================================================+===================+
// || BLOCK 1: METADATA VAULT | [X-SPACE] METADATA --> OPENING | PASSIVE LIVE HOST-BODY SYSFS PROBE     | [Z:+1] METADATA || [Z:+1] METADATA ||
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
// || | @file          omnicode/.agents/tools/cpi-si/substrate/host.go                                                  | || [M.1] FILE      ||
// || | @id            cog.agent.tools.cpi_si_cli.host                                                                  | || [M.2] ID        ||
// || | @group         omnicode.agents.cpi_si                                                                           | || [M.2] GROUP     ||
// || | @layer         Portable Agent Substrate Layer 2 - Passive Live Host-Body Sysfs & Calibration Diff Probe         | || [M.2] LAYER     ||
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
// || | @role          Compare Calibrated Hardware SSOT Against Passive Live /proc & /sysfs Telemetry Without Waking GPU| || [M.4] ROLE      ||
// || | @maturity      Option A Living Schema (143+1 LF = 144 B; +1:STANDARD BlockUnit & WholeFile)                     | || [M.4] MATURITY  ||
// || | @chassis       zero-deps | Go 1.26.8 stdlib-only | strictly passive /proc & /sysfs reads (no sudo, no GPU wake) | || [M.5] PROFILE   ||
// || | @scale         O(1) bounded file reads + thermal_zone glob scan with injectable RootFS sandbox                  | || [M.5] SCALE     ||
// || | @format        go_vault_package                                                                                 | || [EXT] FORMAT    ||
// || | @width_ladder  16-bit..64-bit <=> 8-trit..32-trit <=> Option A 143+1 LF = 144 B                                 | || [EXT] LADDER    ||
// || | @envelope      NULL:HALT (-2) | MIN=16 | IDEAL=64 | MAX=256                                                     | || [EXT] ENVELOPE  ||
// || | @tags          domain:substrate class:go_metadata.pkg schema_tier:standard layer:2 zero_deps:true cgo:false     | || [EXT] CUSTOM    ||
// || | - - [ Group M.4.1.b: Directional Seams & Hard Invariants ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] M.4.1.b   ||
// || | @seams         in: types, paths, host/hardware_calibration.json | out: boot, hooks, cli                         | || [M.6] WIRING    ||
// || | @invariants    1. Universal 5-Block Protocol (Option A 143+1 LF = 144 B; <=100 active; 4-level Sub->Group).     | || [M.6] INVAR 1   ||
// || |                2. Strictly read-only: zero writes, zero subprocesses, zero sudo, never calls `nvidia-smi`.      | || [M.6] INVAR 2   ||
// || |                3. Never opens `/dev/dri/renderD*` contents (`os.Stat` only) so dGPU RTD3 stays suspended.       | || [M.6] INVAR 3   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [Z:0] FLOOR     ||
// ||                                                                                                                     || [M.7] OPEN      ||
// ||   + - [ M.7: TRIADIC WITNESS SEAL (KJV=0 + WEB=+1 --> BLOCK 5 3RD KEY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - + || [REQ] M.7 SEAL  ||
// ||   : @scripture_kjv Ezekiel 45:3                                                                                   : || [Z:-1] KJV (0)  ||
// ||   :   "And of this measure shalt thou measure the length of five and twenty thousand, and the breadth of ten      : || [Z:-1] KJV_TXT  ||
// ||   :   thousand: and in it shall be the sanctuary and the most holy place." [C89.6[---+-]]                         : || [Z:-1] KJV_TXT2 ||
// ||   : @scripture_web 1 Chronicles 28:14                                                                             : || [Z:-1] WEB (+1) ||
// ||   :   "of gold by weight for the [vessels of] gold, for all vessels of every kind of service; [of silver] for all : || [Z:-1] WEB_TXT  ||
// ||   :   the vessels of silver by weight, for all vessels of every kind of service;" [C45.222[++-+-]]                : || [Z:-1] WEB_TXT2 ||
// ||   :   Coordinates: [C89.6[---+-]] (Ezekiel 45:3) | [C45.222[++-+-]] (1 Chronicles 28:14) dual-witness anchor      : || [Z:-1] ANCHOR   ||
// ||   : @principle     Honest measurement compares static calibration against live silicon without disturbing rest.   : || [M.7] BRIDGE    ||
// ||   : @scripture_seal OMNI-SEAL-V2:O:851a4754eae83dbd44ce4122:52dfc2e740a8b1b7758dedf9b710740662e45b99c5b8281f      : || [Z:-1] CIPHER   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.8] OPEN      ||
// ||   + - [ M.8: PURPOSE & ARCHITECTURAL ROLE (TRI-AUDIENCE STEWARDSHIP) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.8 BRIEF ||
// ||   : PURPOSE & ARCHITECTURAL ROLE:                                                                                 : || [M.8] PURPOSE   ||
// ||   :   For Everyday Builders: Reports real available RAM, thermal status, crashkernel reclaim, and sysctl health   : || [M.8] HUMAN     ||
// ||   :     at boot without waking the sleeping discrete GPU or touching privileged files.                            : || [M.8] HUMAN+    ||
// ||   :   For Intermediate Developers: Diffs static `hardware_calibration.json` against passive `/proc`, `/sys`, and  : || [M.8] INTERMED  ||
// ||   :     systemd drop-in reads with injectable `HostOptions.RootFS` for cross-OS deterministic testing.            : || [M.8] INTERMED+ ||
// ||   :   For Senior Engineers & CPI-SI Agents: Zero-dep Layer 2 read-only sysfs telemetry cog separating static `<>` : || [M.8] ENGINE    ||
// ||   :     floors from `live_world` host state with Block 4 `PreflightHost` and 16B Proof Sheet readiness.           : || [M.8] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// ||                                                                                                                     || [M.9] OPEN      ||
// ||   + - [ M.9: METADATA CONTRACT & HANDOFF GATE (METADATA --> OPENING) | Z=-1 SANCTUARY ] - - - - - - - - - - - - - + || [REQ] M.9 GATE  ||
// ||   : @metadata_contract archetype=go_metadata.pkg | modules=10 | tags=24 | seal=V2 | no_leak=true                  : || [M.9] CONTRACT  ||
// ||   : @metadata_contract+ audience=tri | schema_tier=standard | subsections=2 | groups=4                            : || [M.9] CONTR_2   ||
// ||   : Identity, bounded Go ontology, and ALGO-02 V2 witness locked; yielding Static Hemisphere X to Block 2.        : || [M.9] HANDOFF   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [Z:-1] FLOOR    ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 2: OPENING BLOCK | [V-SPACE] 0 SHALEM | OPENING --> BODY | Passive Host-Body Probe Intake    | [Z:+1] OPEN    || [Z:+1] OPENING  ||
// || Level 2 Chambers: [O.0] Index | O.1 Pkg/Doc | O.2 Stdlib | O.3 Pins | O.4 Types/Proof | O.5 Model | O.6 Gate        || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ O.0: Opening Index & Go Library Axiom Map (O.0 -> O.1..O.6 | OPENING --> BODY) | Z=0 INDEX ]----------------+ || [REQ] O.0 INDEX ||
// || | - [class]  go_opening.pkg : Zero-dep Go 1.26 Layer-2 passive sysfs host-body probe (`substrate/host.go`).       | || [O.0] HOST_CLS  ||
// || | - [O.1]    [MIN/REQ] Package & GoDoc     : Package doc comment + `package substrate` inside Block 2.            | || [O.0] ITEM_1    ||
// || | - [O.2]    [MIN/REQ] Stdlib Firewall     : Strictly Go stdlib (`os`, `filepath`, `runtime`, `strconv`, `sort`). | || [O.0] ITEM_2    ||
// || | - [O.3]    [MIN/REQ] Pins & PCI Node     : `ModuleIDHost`, `DefaultDGPUPCIDevice`, Rev 5 & diagnostic pins.     | || [O.0] ITEM_3    ||
// || | - [O.4]    [STD]     Types, Card & Proof : `HostOptions`, `HostDriftItem`, `LiveHostTelemetry`, `HostProofSheet`| || [O.0] ITEM_4    ||
// || | - [O.5..6] [STD]     Tri-Audience & Gate : Everyday/Intermediate/Systems model + verified `@intake_posture`.    | || [O.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.0] END       ||
// || +---[ O.1: Package Declaration & Dual-Audience GoDoc | Z=0 THRESHOLD ]--------------------------------------------+ || [O.1] PKG_DOC   ||
// || | DOC: WHAT - Continues `package substrate` for read-only `/proc` and `/sys` calibration drift probing.           | || [O.1] DOC_WHAT  ||
// || | DOC: WHY  - Keeps Block 1 pure comments and declares package scope cleanly inside Block 2 `O.1`.                | || [O.1] DOC_WHY   ||
// || | DOC: HOW  - Never invokes `nvidia-smi` or opens GPU render device nodes so RTD3 sleep remains unbroken.         | || [O.1] DOC_HOW   ||
// || | ---[ O.1.1: Package GoDoc & Declaration ([MIN/REQ]) ]---------------------------------------------------------- | || [O.1.1] PKG_STD ||
// || | - - [ Group O.1.1.a: Package Header Comment & Identifier ] - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.1.1.a   ||
// File host.go compares static hardware calibration against passive live `/proc` and `/sys` reads.                  // | || [O.1] PKG_DOC1  ||
package substrate                                                                                                    // | || [O.1] PKG_DECL  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.1] END       ||
// || +---[ O.2: Zero-CGO & Zero-External-Dep Stdlib Firewall | Z=0 FIREWALL ]------------------------------------------+ || [O.2] FIREWALL  ||
// || | DOC: WHAT - Imports strictly Go stdlib packages for read-only sysfs parsing and cross-OS RootFS sandboxes.      | || [O.2] DOC_WHAT  ||
// || | DOC: WHY  - Guarantees zero subprocesses, zero sudo prompts, and zero external hardware-probe dependencies.     | || [O.2] DOC_WHY   ||
// || | DOC: HOW  - Forbids `import "C"` and `os/exec` across all passive host telemetry routines.                      | || [O.2] DOC_HOW   ||
// || | ---[ O.2.1: Standard Library Import Block ([MIN/REQ]) ]-------------------------------------------------------- | || [O.2.1] IMPORTS ||
// || | - - [ Group O.2.1.a: Stdlib-Only Import List ] - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] O.2.1.a   ||
import (                                                                                                             // | || [O.2] IMP_OPEN  ||
    "errors"                                                                                                         // | || [O.2] STD_ERR   ||
    "fmt"                                                                                                            // | || [O.2] STD_FMT   ||
    "io"                                                                                                             // | || [O.2] STD_IO    ||
    "os"                                                                                                             // | || [O.2] STD_OS    ||
    "path/filepath"                                                                                                  // | || [O.2] STD_PATH  ||
    "runtime"                                                                                                        // | || [O.2] STD_RT    ||
    "sort"                                                                                                           // | || [O.2] STD_SORT  ||
    "strconv"                                                                                                        // | || [O.2] STD_SCV   ||
    "strings"                                                                                                        // | || [O.2] STD_STR   ||
)                                                                                                                    // | || [O.2] IMP_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.2] END       ||
// || +---[ O.3: Immutable Revision, Default PCI Node & Corridor Pins | Z=0 PINS ]--------------------------------------+ || [REQ] O.3 PINS  ||
// || | DOC: WHAT - Locks `ModuleIDHost`, `DefaultDGPUPCIDevice`, Rev 5, width ladder & diagnostic error codes.         | || [O.3] DOC_WHAT  ||
// || | DOC: WHY  - Anchors the passive RTD3 PCI address and calibration bounds statically ahead of Block 4 gates.      | || [O.3] DOC_WHY   ||
// || | DOC: HOW  - Typed Go constants verified non-destructively by `VerifyHostCalipers()` inside Block 4.             | || [O.3] DOC_HOW   ||
// || | ---[ O.3.1: Logical Anchor, PCI Sentinel, ABI & Error Constants ([MIN/REQ]) ]---------------------------------- | || [O.3.1] CONSTS  ||
// || | - - [ Group O.3.1.a: Host Probe Constants, Width Ladder & Diagnostic Pins ] - - - - - - - - - - - - - - - - -   | || [GRP] O.3.1.a   ||
const (                                                                                                              // | || [O.3] PINS_B    ||
    // ModuleIDHost is the logical identifier for substrate/host.                                                    // | || [O.3] DOC_MID   ||
    ModuleIDHost string = "cog.agent.tools.cpi_si_cli.host"                                                        // ==| || [PIN] MOD_ID    ||
    // DefaultDGPUPCIDevice locates the passive RTD3 runtime status attribute on the Inspiron host.                  // | || [O.3] DOC_PCI   ||
    DefaultDGPUPCIDevice string = "0000:01:00.0"                                                                   // ==| || [PIN] PCI_DEV   ||
    // HostInterfaceRev locks the canonical OmniCode ABI revision (Rev 5).                                           // | || [O.3] DOC_REV   ||
    HostInterfaceRev uint32 = 5                                                                                    // ==| || [PIN] REV=5     ||
    // HostWordMinBits locks the survival minimum binary word width (16 bits).                                       // | || [O.3] DOC_WMIN  ||
    HostWordMinBits uint32 = 16                                                                                      // | || [PIN] W_MIN=16  ||
    // HostWordMaxBits locks the ceiling binary word width (64 bits).                                                // | || [O.3] DOC_WMAX  ||
    HostWordMaxBits uint32 = 64                                                                                      // | || [PIN] W_MAX=64  ||
    // HostTritMinLanes locks the survival minimum dual-rail trit count (8 trits).                                   // | || [O.3] DOC_TMIN  ||
    HostTritMinLanes uint32 = 8                                                                                      // | || [PIN] T_MIN=8   ||
    // HostTritMaxLanes locks the ceiling dual-rail trit count (32 trits).                                           // | || [O.3] DOC_TMAX  ||
    HostTritMaxLanes uint32 = 32                                                                                     // | || [PIN] T_MAX=32  ||
    // HostFallbackMinCap is the bare-minimum rescue capacity floor (16).                                            // | || [O.3] DOC_MINC  ||
    HostFallbackMinCap uint32 = 16                                                                                   // | || [PIN] MIN_CAP   ||
    // HostIdealCap is the default balanced workstation capacity target (64).                                        // | || [O.3] DOC_IDLC  ||
    HostIdealCap uint32 = 64                                                                                         // | || [DFLT] IDEAL=64 ||
    // HostMaxCap is the inclusive upper capacity ceiling (256).                                                     // | || [O.3] DOC_MAXC  ||
    HostMaxCap uint32 = 256                                                                                          // | || [PIN] MAX_CAP   ||
    // HostBufferCap selects the active default capacity bounded to HostIdealCap.                                    // | || [O.3] DOC_BUFC  ||
    HostBufferCap uint32 = HostIdealCap                                                                              // | || [DFLT] BUF_CAP  ||
    // HostErrOk marks a clean zero-error host diagnostic code (0).                                                  // | || [O.3] DOC_E0    ||
    HostErrOk uint16 = 0                                                                                             // | || [ERR] OK=0      ||
    // HostErrFault marks a recoverable host probe fault [E-SUB-0801] (1).                                           // | || [O.3] DOC_E1    ||
    HostErrFault uint16 = 1                                                                                          // | || [ERR] FAULT=1   ||
    // HostErrTripwire marks a fail-closed preflight tripwire halt [E-SUB-0802] (2).                                 // | || [O.3] DOC_E2    ||
    HostErrTripwire uint16 = 2                                                                                     // ==| || [ERR] TRIP=2    ||
)                                                                                                                    // | || [O.3] PINS_E    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.3] END       ||
// || +---[ O.4: HostOptions, Drift, LiveHostTelemetry, Status, FlightCard & 16B Proof | Z=0 ONTOLOGY ]-----------------+ || [O.4] ONTOLOGY  ||
// || | DOC: WHAT - Declares `HostOptions`, `HostDriftItem`, `LiveHostTelemetry`, `hostCalExpectDoc` & 16B Proof Sheet. | || [O.4] DOC_WHAT  ||
// || | DOC: WHY  - Separates static `hardware_calibration.json` floors cleanly from passive `live_world` telemetry.    | || [O.4] DOC_WHY   ||
// || | DOC: HOW  - Injectable `RootFS` enables deterministic mock sysfs/proc sandboxes on Linux, macOS, and Windows.   | || [O.4] DOC_HOW   ||
// || | ---[ O.4.1: Telemetry Structs, T4 Status, Flight Card & 16B Proof Sheet ([STD]) ]------------------------------ | || [O.4.1] PODS    ||
// || | - - [ Group O.4.1.a: Passive Host Telemetry Types & 16B Proof Sheet ] - - - - - - - - - - - - - - - - - - - -   | || [GRP] O.4.1.a   ||
// HostOptions configures where passive live host probes read system nodes.                                          // | || [O.4] DOC_HO    ||
type HostOptions struct {                                                                                            // | || [O.4] TYPE_HO   ||
    // RootFS overrides `/` for deterministic fake `/proc` & `/sys` test fixtures.                                   // | || [O.4] HO_D1     ||
    RootFS string                                                                                                    // | || [POD] HO_ROOT   ||
}                                                                                                                    // | || [POD] HO_END    ||
// HostDriftItem captures a concrete mismatch between calibrated JSON and live host reality.                         // | || [O.4] DOC_HD    ||
type HostDriftItem struct {                                                                                          // | || [O.4] TYPE_HD   ||
    // Field names the calibrated hardware or sysctl parameter that drifted.                                         // | || [O.4] HD_D1     ||
    Field string                                                                                                     // | || [POD] HD_FLD    ||
    // Expected holds the static calibrated floor or setting from JSON SSOT.                                         // | || [O.4] HD_D2     ||
    Expected string                                                                                                  // | || [POD] HD_EXP    ||
    // Observed holds the passive live value read from `/proc` or `/sys`.                                            // | || [O.4] HD_D3     ||
    Observed string                                                                                                  // | || [POD] HD_OBS    ||
    // Note supplies plain-English operator guidance on the drift item.                                              // | || [O.4] HD_D4     ||
    Note string                                                                                                      // | || [POD] HD_NOTE   ||
}                                                                                                                    // | || [POD] HD_END    ||
// LiveHostTelemetry holds passive read-only host telemetry paired with calibration drift.                           // | || [O.4] DOC_LHT   ||
type LiveHostTelemetry struct {                                                                                      // | || [O.4] TYPE_LHT  ||
    Available         bool                                                                                           // | || [POD] LHT_AV    ||
    Platform          string                                                                                         // | || [POD] LHT_PLT   ||
    MemTotalMB        int                                                                                            // | || [POD] LHT_MT    ||
    MemAvailableMB    int                                                                                            // | || [POD] LHT_MA    ||
    RAMReserveMB      int                                                                                            // | || [POD] LHT_RR    ||
    KexecCrashBytes   int64                                                                                          // | || [POD] LHT_KB    ||
    KexecCrashKnown   bool                                                                                           // | || [POD] LHT_KK    ||
    KdumpState        string                                                                                         // | || [POD] LHT_KS    ||
    HWPBoost          string                                                                                         // | || [POD] LHT_HWP   ||
    VMPageCluster     string                                                                                         // | || [POD] LHT_PC    ||
    VMWatermarkBoost  string                                                                                         // | || [POD] LHT_WB    ||
    VMSwappiness      string                                                                                         // | || [POD] LHT_SW    ||
    DGPUPCIBusID      string                                                                                         // | || [POD] LHT_PCI   ||
    DGPURuntimeStatus string                                                                                         // | || [POD] LHT_GPU   ||
    VAAPIRenderNode   string                                                                                         // | || [POD] LHT_VA    ||
    VAAPIPresent      bool                                                                                           // | || [POD] LHT_VAP   ||
    OllamaFlashAttn   string                                                                                         // | || [POD] LHT_OFA   ||
    OllamaKVCacheType string                                                                                         // | || [POD] LHT_OKV   ||
    PackageTempC      int                                                                                            // | || [POD] LHT_TC    ||
    PackageTempZone   string                                                                                         // | || [POD] LHT_TZ    ||
    PackageTempKnown  bool                                                                                           // | || [POD] LHT_TK    ||
    Drifts            []HostDriftItem                                                                                // | || [POD] LHT_DRF   ||
}                                                                                                                    // | || [POD] LHT_END   ||
// hostCalExpectDoc decodes expected system guard floors from hardware_calibration.json.                             // | || [O.4] DOC_HCE   ||
type hostCalExpectDoc struct {                                                                                       // | || [O.4] TYPE_HCE  ||
    Block2 struct {                                                                                                  // | || [O.4] HCE_B2    ||
        ActivePlatform    string `json:"active_platform"`                                                            // | || [O.4] HCE_AP    ||
        NonHeadlessGuards struct {                                                                                   // | || [O.4] HCE_NHG   ||
            DesktopRAMReserveMB int `json:"desktop_ram_reserve_mb"`                                                  // | || [O.4] HCE_RAM   ||
        } `json:"non_headless_guards"`                                                                               // | || [O.4] HCE_NHGE  ||
    } `json:"block_2_opening"`                                                                                       // | || [O.4] HCE_B2E   ||
    Block3 struct {                                                                                                  // | || [O.4] HCE_B3    ||
        Platforms map[string]struct {                                                                                // | || [O.4] HCE_PLT   ||
            Hardware struct {                                                                                        // | || [O.4] HCE_HW    ||
                MemoryAndSwap struct {                                                                               // | || [O.4] HCE_MS    ||
                    CrashkernelReservedCurrentMB *int `json:"crashkernel_reserved_mb_current_boot"`                  // | || [O.4] HCE_CK    ||
                } `json:"memory_and_swap"`                                                                           // | || [O.4] HCE_MSE   ||
                GPUs struct {                                                                                        // | || [O.4] HCE_GPU   ||
                    DisplayIGPU struct {                                                                             // | || [O.4] HCE_IG    ||
                        RenderNode string `json:"render_node"`                                                       // | || [O.4] HCE_RN    ||
                    } `json:"display_igpu"`                                                                          // | || [O.4] HCE_IGE   ||
                    ComputeDGPU struct {                                                                             // | || [O.4] HCE_DG    ||
                        PCIBusID string `json:"pci_bus_id"`                                                          // | || [O.4] HCE_PI    ||
                    } `json:"compute_dgpu"`                                                                          // | || [O.4] HCE_DGE   ||
                } `json:"gpus"`                                                                                      // | || [O.4] HCE_GPUE  ||
                SystemGuards struct {                                                                                // | || [O.4] HCE_SG    ||
                    VMSwappiness           *int   `json:"vm_swappiness"`                                             // | || [O.4] HCE_SW    ||
                    VMPageCluster          *int   `json:"vm_page_cluster"`                                           // | || [O.4] HCE_PC    ||
                    VMWatermarkBoostFactor *int   `json:"vm_watermark_boost_factor"`                                 // | || [O.4] HCE_WB    ||
                    IntelHWPDynamicBoost   *int   `json:"intel_hwp_dynamic_boost"`                                   // | || [O.4] HCE_HWP   ||
                    KdumpCrashkernelState  string `json:"kdump_crashkernel_state"`                                   // | || [O.4] HCE_KD    ||
                    OllamaFlashAttention   *int   `json:"ollama_flash_attention"`                                    // | || [O.4] HCE_OFA   ||
                    OllamaKVCacheType      string `json:"ollama_kv_cache_type"`                                      // | || [O.4] HCE_OKV   ||
                } `json:"system_guards"`                                                                             // | || [O.4] HCE_SGE   ||
            } `json:"hardware"`                                                                                      // | || [O.4] HCE_HWE   ||
        } `json:"platforms"`                                                                                         // | || [O.4] HCE_PLTE  ||
    } `json:"block_3_body"`                                                                                          // | || [O.4] HCE_B3E   ||
}                                                                                                                    // | || [O.4] HCE_END   ||
// HostStatusCode models Quad-State T4 verdicts for substrate/host preflight gates.                                  // | || [O.4] DOC_SC    ||
type HostStatusCode int8                                                                                             // | || [O.4] TYPE_SC   ||
const (                                                                                                              // | || [O.4] SC_B      ||
    // HostStatusHalt (NULL:HALT) indicates broken static caliper invariant fail-closed (-2).                        // | || [O.4] SC_D4     ||
    HostStatusHalt HostStatusCode = -2                                                                               // | || [NULL] HALT     ||
    // HostStatusRollback (-1:ROLLBACK) indicates invalid calibration or probe fault (-1).                           // | || [O.4] SC_D3     ||
    HostStatusRollback HostStatusCode = -1                                                                           // | || [-1] ROLLBACK   ||
    // HostStatusAwait (0:AWAIT) indicates clean standby at rest (0).                                                // | || [O.4] SC_D2     ||
    HostStatusAwait HostStatusCode = 0                                                                               // | || [0] AWAIT       ||
    // HostStatusProceed (+1:PROCEED) indicates calipers and passive probe cleared (+1).                             // | || [O.4] SC_D1     ||
    HostStatusProceed HostStatusCode = 1                                                                           // ==| || [+1] PROCEED    ||
)                                                                                                                    // | || [O.4] SC_E      ||
// HostFlightCard captures Block 5 execution telemetry & earned ladder baton bitmask.                                // | || [O.4] DOC_FC    ||
type HostFlightCard struct {                                                                                         // | || [O.4] FC_DEF    ||
    // BatonMask holds non-zero earned baton bit 0x01 when Block 4 Proof Sheet clears.                               // | || [O.4] FC_D1     ||
    BatonMask uint32                                                                                                 // | || [POD] BATON     ||
    // DarCode holds the diagnostic code (0 clean, 1 fault, 2 tripwire).                                             // | || [O.4] FC_D2     ||
    DarCode uint32                                                                                                   // | || [POD] DAR       ||
    // MacroCPI tracks outer ground clarity (+1, 0, -1, -2).                                                         // | || [O.4] FC_D3     ||
    MacroCPI int8                                                                                                    // | || [POD] MACRO     ||
    // MicroSI tracks inner host verdict (+1, 0, -1, -2).                                                            // | || [O.4] FC_D4     ||
    MicroSI int8                                                                                                     // | || [POD] MICRO     ||
    // Reserved stays 0 to preserve explicit alignment symmetry.                                                     // | || [O.4] FC_D5     ||
    Reserved uint16                                                                                                  // | || [POD] PAD       ||
}                                                                                                                  // ==| || [POD] END_FC    ||
// HostProofSheet is a 16-byte value POD sealing Block 4 criteria & earned ladder baton.                             // | || [O.4] DOC_PS    ||
type HostProofSheet struct {                                                                                         // | || [O.4] PS_DEF    ||
    // EarnedBaton is non-zero strictly when Validity > 0 and T4Verdict >= 0 (bytes 0..3).                           // | || [O.4] PS_D1     ||
    EarnedBaton uint32                                                                                               // | || [POD] PS_BATON  ||
    // CriteriaMask holds the 4-bit section pass bitmask (0x000F clean; bytes 4..5).                                 // | || [O.4] PS_D2     ||
    CriteriaMask uint16                                                                                              // | || [POD] PS_MASK   ||
    // EscalationCode maps faults to HostErrOk/Fault/Tripwire [E-SUB-0801..0802] (6..7).                             // | || [O.4] PS_D3     ||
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
// ErrHostPrecondition signals a rejected host commit or preflight halt [E-SUB-0801..0802].                          // | || [O.4] DOC_ERR   ||
var ErrHostPrecondition = errors.New("substrate/host precondition or proof sheet failed")                            // | || [O.4] ERR_PRE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [O.4] END       ||
// ||   + - [ O.5: Tri-Audience Mental Model & Projection | Z=-1 RECESSED SANCTUARY ] - - - - - - - - - - - - - - - - - + || [O.5] MODEL     ||
// ||   : For Everyday Builders: Keeps hardware calibration expectations separate from live passive sensor readings.    : || [O.5] HUMAN     ||
// ||   : For Intermediate Developers: Isolates `HostOptions`, `HostDriftItem`, `LiveHostTelemetry`, and 16B            : || [O.5] INTERMED  ||
// ||   :   `HostProofSheet` in Block 2 with injectable `RootFS` for cross-OS mock sysfs testing.                       : || [O.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-dep Layer-2 passive sysfs intake contract aligned 1:1 with         : || [O.5] ENGINE    ||
// ||   :   `go_opening.pkg` ensuring zero subprocesses, zero sudo, and zero discrete GPU wake-ups.                     : || [O.5] ENGINE+   ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.5] FLOOR     ||
// ||   + - [ O.6: Pre-Body Equilibrium & Intake Posture (OPENING --> BODY) | Z=-1 SANCTUARY ] - - - - - - - - - - - - -+ || [O.6] GATE      ||
// ||   : @intake_posture class=go_opening.pkg | wx_safe=true | zero_deps=true | cgo=false | python=false               : || [O.6] POSTURE   ||
// ||   : @intake_posture+ egress=false | read_only=true | no_leak=true | audience=tri                                  : || [O.6] POSTURE+  ||
// ||   : @intake_posture+ schema_tier=standard | subsections=4 | groups=4                                              : || [O.6] POSTURE++ ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [O.6] FLOOR     ||
// +======================================================================================================================+===================+

// +======================================================================================================================+===================+
// || BLOCK 3: BODY BLOCK | [PROTO] SYNTYNE | BODY --> AUDIT | Passive Sysfs Probe & Calibration Diff    | [Z:+1] BODY    || [Z:+1] BODY     ||
// || Level 2 Cogs: [B.0] Order List | [B.1] Probe/Report | [B.2] Sysfs Parsers | [B.3] Protocol | [B.4] WHY & Contract   || [Z:0] BLUEPRINT ||
// +======================================================================================================================+===================+
// || +---[ B.0: Internal Order & Classification List (B.0 -> B.1..B.4 | BODY --> AUDIT) | Z=0 NAVIGATION MAP ]---------+ || [B.0] ORG CHART ||
// || | - [class] go_body.pkg : Passive read-only `/proc` & `/sys` hardware probe, drift detector & report printer.     | || [B.0] HOST_CLS  ||
// || | - [B.1] [Square]   Probe & Report     : `ProbeLiveHost`, `FormatLiveBodyLine` & `RunHost` diagnostic output.    | || [B.0] ITEM_1    ||
// || | - [B.2] <Triangle> Sysfs/Proc Parsers : `readMemInfoMB`, `parseSystemdEnvFile` & `readPackageThermalC`.         | || [B.0] ITEM_2    ||
// || | - [B.3] {Circle}   Protocol Selector  : `HostProtocolStatus` evaluating `*LiveHostTelemetry` cleanly onto T4.   | || [B.0] ITEM_3    ||
// || | - [B.4] {Circle}   Tri-Audience WHY   : Zero-subprocess, zero-GPU-wake Layer-2 host probe free of test/main.    | || [B.0] ITEM_4    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.0] END       ||
// || +---[ B.1: [Square] Passive Probe, Calibration Drift Evaluator & Report Renderer | Z=0 PROBE ]--------------------+ || [B.1] PROBE     ||
// || | DOC: WHAT - Diffs `hardware_calibration.json` expectations against passive `/proc`, `/sys`, `/dev` & systemd.   | || [B.1] DOC_WHAT  ||
// || | DOC: WHY  - Catches RAM headroom drops, kdump reclaim shifts, and sysctl drift without waking suspended GPUs.   | || [B.1] DOC_WHY   ||
// || | DOC: HOW  - Uses injectable `HostOptions.RootFS` and strictly `os.Stat`s `/dev/dri/renderD*` without reading.   | || [B.1] DOC_HOW   ||
// || | ---[ B.1.1: Passive Telemetry Probe, Compact Boot Pulse & Report Writer ([MIN/REQ]) ]-------------------------- | || [B.1.1] B1_FN   ||
// || | - - [ Group B.1.1.a: Calibrated-vs-Live Diff & Diagnostic Output ] - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.1.1.a   ||
// ProbeLiveHost diffs calibrated JSON floors against passive `/proc`, `/sys`, and systemd state.                    // | || [B.1] DOC_PLH   ||
func ProbeLiveHost(agentsDir string, opts HostOptions) (LiveHostTelemetry, error) {                                  // | || [B.1] FN_PLH    ||
    var cal hostCalExpectDoc                                                                                         // | || [B.1] PLH_CAL   ||
    cPath := filepath.Join(agentsDir, "host", "hardware_calibration.json")                                           // | || [B.1] PLH_CP    ||
    if err := readJSONFile(cPath, &cal); err != nil {                                                                // | || [B.1] PLH_RD    ||
        return LiveHostTelemetry{}, fmt.Errorf("read host calibration: %w", err)                                     // | || [B.1] PLH_ERR   ||
    }                                                                                                                // | || [B.1] PLH_RDE   ||
    out := LiveHostTelemetry{                                                                                        // | || [B.1] PLH_OUT   ||
        Platform:     strings.TrimSpace(cal.Block2.ActivePlatform),                                                  // | || [B.1] PLH_PLT   ||
        RAMReserveMB: cal.Block2.NonHeadlessGuards.DesktopRAMReserveMB,                                              // | || [B.1] PLH_RAM   ||
        KdumpState:   "unknown",                                                                                     // | || [B.1] PLH_KD    ||
    }                                                                                                                // | || [B.1] PLH_OE    ||
    rootFS := strings.TrimSpace(opts.RootFS)                                                                         // | || [B.1] PLH_RF    ||
    if rootFS == "" {                                                                                                // | || [B.1] PLH_RF0   ||
        if runtime.GOOS != "linux" {                                                                                 // | || [B.1] PLH_LNX   ||
            return out, nil                                                                                          // | || [B.1] PLH_NLR   ||
        }                                                                                                            // | || [B.1] PLH_LNXE  ||
        rootFS = "/"                                                                                                 // | || [B.1] PLH_RFS   ||
    }                                                                                                                // | || [B.1] PLH_RFE   ||
    memTotal, memAvail, memOK := readMemInfoMB(rootJoin(rootFS, "/proc/meminfo"))                                    // | || [B.1] PLH_MEM   ||
    if !memOK {                                                                                                      // | || [B.1] PLH_MNO   ||
        return out, nil                                                                                              // | || [B.1] PLH_MNR   ||
    }                                                                                                                // | || [B.1] PLH_MNE   ||
    out.Available = true                                                                                             // | || [B.1] PLH_AV    ||
    out.MemTotalMB = memTotal                                                                                        // | || [B.1] PLH_MT    ||
    out.MemAvailableMB = memAvail                                                                                    // | || [B.1] PLH_MA    ||
    plat, hasPlat := cal.Block3.Platforms[out.Platform]                                                              // | || [B.1] PLH_PL    ||
    pciBus := DefaultDGPUPCIDevice                                                                                   // | || [B.1] PLH_PCI   ||
    var renderNode string                                                                                            // | || [B.1] PLH_RN    ||
    guards := plat.Hardware.SystemGuards                                                                             // | || [B.1] PLH_GRD   ||
    var expectedCrash *int                                                                                           // | || [B.1] PLH_ECK   ||
    if hasPlat {                                                                                                     // | || [B.1] PLH_HP    ||
        expectedCrash = plat.Hardware.MemoryAndSwap.CrashkernelReservedCurrentMB                                     // | || [B.1] PLH_CK    ||
        if b := strings.TrimSpace(plat.Hardware.GPUs.ComputeDGPU.PCIBusID); b != "" {                                // | || [B.1] PLH_PB    ||
            pciBus = b                                                                                               // | || [B.1] PLH_PBS   ||
        }                                                                                                            // | || [B.1] PLH_PBE   ||
        renderNode = strings.TrimSpace(plat.Hardware.GPUs.DisplayIGPU.RenderNode)                                    // | || [B.1] PLH_RNS   ||
    }                                                                                                                // | || [B.1] PLH_HPE   ||
    out.DGPUPCIBusID = pciBus                                                                                        // | || [B.1] PLH_DP    ||
    out.VAAPIRenderNode = renderNode                                                                                 // | || [B.1] PLH_VR    ||
    if rawCrash, ok := readTrimmedSysFile(rootJoin(rootFS, "/sys/kernel/kexec_crash_size")); ok {                    // | || [B.1] PLH_KC1   ||
        if n, err := strconv.ParseInt(rawCrash, 10, 64); err == nil {                                                // | || [B.1] PLH_KC2   ||
            out.KexecCrashBytes = n                                                                                  // | || [B.1] PLH_KC3   ||
            out.KexecCrashKnown = true                                                                               // | || [B.1] PLH_KC4   ||
            if n == 0 {                                                                                              // | || [B.1] PLH_KC5   ||
                out.KdumpState = "reclaimed(0MiB)"                                                                   // | || [B.1] PLH_KC6   ||
            } else {                                                                                                 // | || [B.1] PLH_KC7   ||
                mb := n / (1024 * 1024)                                                                              // | || [B.1] PLH_KC8   ||
                if strings.Contains(guards.KdumpCrashkernelState, "disabled_armed") {                                // | || [B.1] PLH_KC9   ||
                    out.KdumpState = fmt.Sprintf("%dMiB(pending)", mb)                                               // | || [B.1] PLH_KCA   ||
                } else {                                                                                             // | || [B.1] PLH_KCB   ||
                    out.KdumpState = fmt.Sprintf("%dMiB", mb)                                                        // | || [B.1] PLH_KCC   ||
                }                                                                                                    // | || [B.1] PLH_KCD   ||
            }                                                                                                        // | || [B.1] PLH_KCE   ||
        }                                                                                                            // | || [B.1] PLH_KCF   ||
    }                                                                                                                // | || [B.1] PLH_KCG   ||
    hwpP := rootJoin(rootFS, "/sys/devices/system/cpu/intel_pstate/hwp_dynamic_boost")                               // | || [B.1] PLH_HW1   ||
    if v, ok := readTrimmedSysFile(hwpP); ok {                                                                       // | || [B.1] PLH_HW2   ||
        out.HWPBoost = v                                                                                             // | || [B.1] PLH_HW3   ||
    }                                                                                                                // | || [B.1] PLH_HWE   ||
    if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/proc/sys/vm/page-cluster")); ok {                              // | || [B.1] PLH_PC1   ||
        out.VMPageCluster = v                                                                                        // | || [B.1] PLH_PC2   ||
    }                                                                                                                // | || [B.1] PLH_PCE   ||
    wbP := rootJoin(rootFS, "/proc/sys/vm/watermark_boost_factor")                                                   // | || [B.1] PLH_WB1   ||
    if v, ok := readTrimmedSysFile(wbP); ok {                                                                        // | || [B.1] PLH_WB2   ||
        out.VMWatermarkBoost = v                                                                                     // | || [B.1] PLH_WB3   ||
    }                                                                                                                // | || [B.1] PLH_WBE   ||
    if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/proc/sys/vm/swappiness")); ok {                                // | || [B.1] PLH_SW1   ||
        out.VMSwappiness = v                                                                                         // | || [B.1] PLH_SW2   ||
    }                                                                                                                // | || [B.1] PLH_SWE   ||
    gpuP := rootJoin(rootFS, "/sys/bus/pci/devices/"+pciBus+"/power/runtime_status")                                 // | || [B.1] PLH_GP1   ||
    if v, ok := readTrimmedSysFile(gpuP); ok {                                                                       // | || [B.1] PLH_GP2   ||
        out.DGPURuntimeStatus = v                                                                                    // | || [B.1] PLH_GP3   ||
    }                                                                                                                // | || [B.1] PLH_GPE   ||
    if renderNode != "" {                                                                                            // | || [B.1] PLH_VA1   ||
        if st, err := os.Stat(rootJoin(rootFS, renderNode)); err == nil && !st.IsDir() {                             // | || [B.1] PLH_VA2   ||
            out.VAAPIPresent = true                                                                                  // | || [B.1] PLH_VA3   ||
        }                                                                                                            // | || [B.1] PLH_VA4   ||
    }                                                                                                                // | || [B.1] PLH_VAE   ||
    ollP := rootJoin(rootFS, "/etc/systemd/system/ollama.service.d/override.conf")                                   // | || [B.1] PLH_OL1   ||
    ollamaEnv := parseSystemdEnvFile(ollP)                                                                           // | || [B.1] PLH_OL2   ||
    out.OllamaFlashAttn = ollamaEnv["OLLAMA_FLASH_ATTENTION"]                                                        // | || [B.1] PLH_OL3   ||
    out.OllamaKVCacheType = ollamaEnv["OLLAMA_KV_CACHE_TYPE"]                                                        // | || [B.1] PLH_OL4   ||
    if tempC, zone, ok := readPackageThermalC(rootJoin(rootFS, "/sys/class/thermal")); ok {                          // | || [B.1] PLH_TH1   ||
        out.PackageTempC = tempC                                                                                     // | || [B.1] PLH_TH2   ||
        out.PackageTempZone = zone                                                                                   // | || [B.1] PLH_TH3   ||
        out.PackageTempKnown = true                                                                                  // | || [B.1] PLH_TH4   ||
    }                                                                                                                // | || [B.1] PLH_THE   ||
    if out.RAMReserveMB > 0 && out.MemAvailableMB < out.RAMReserveMB {                                               // | || [B.1] PLH_DR0   ||
        out.Drifts = append(out.Drifts, HostDriftItem{                                                               // | || [B.1] PLH_DR1   ||
            Field:    "low_ram_headroom",                                                                            // | || [B.1] PLH_DR2   ||
            Expected: fmt.Sprintf(">=%d MiB", out.RAMReserveMB),                                                     // | || [B.1] PLH_DR3   ||
            Observed: fmt.Sprintf("%d MiB", out.MemAvailableMB),                                                     // | || [B.1] PLH_DR4   ||
            Note:     "Available RAM dropped below non-headless desktop reserve.",                                   // | || [B.1] PLH_DR5   ||
        })                                                                                                           // | || [B.1] PLH_DR6   ||
    }                                                                                                                // | || [B.1] PLH_DRE   ||
    if hasPlat {                                                                                                     // | || [B.1] PLH_DF0   ||
        if out.KexecCrashKnown && expectedCrash != nil {                                                             // | || [B.1] PLH_DF1   ||
            if out.KexecCrashBytes == 0 && *expectedCrash > 0 {                                                      // | || [B.1] PLH_DF2   ||
                out.Drifts = append(out.Drifts, HostDriftItem{                                                       // | || [B.1] PLH_DF3   ||
                    Field:    "kdump_reclaim_landed",                                                                // | || [B.1] PLH_DF4   ||
                    Expected: fmt.Sprintf("%d MiB reserved", *expectedCrash),                                        // | || [B.1] PLH_DF5   ||
                    Observed: "0 MiB (reclaimed)",                                                                   // | || [B.1] PLH_DF6   ||
                    Note:     "crashkernel reclaim landed; calibration JSON can update to 0 MiB.",                   // | || [B.1] PLH_DF7   ||
                })                                                                                                   // | || [B.1] PLH_DF8   ||
            } else if out.KexecCrashBytes > 0 && *expectedCrash == 0 {                                               // | || [B.1] PLH_DF9   ||
                out.Drifts = append(out.Drifts, HostDriftItem{                                                       // | || [B.1] PLH_DFA   ||
                    Field:    "kdump_crashkernel_re_enabled",                                                        // | || [B.1] PLH_DFB   ||
                    Expected: "0 MiB",                                                                               // | || [B.1] PLH_DFC   ||
                    Observed: fmt.Sprintf("%d MiB", out.KexecCrashBytes/(1024*1024)),                                // | || [B.1] PLH_DFD   ||
                    Note:     "Kernel reserved crashkernel memory relative to calibrated 0 MiB.",                    // | || [B.1] PLH_DFE   ||
                })                                                                                                   // | || [B.1] PLH_DFF   ||
            }                                                                                                        // | || [B.1] PLH_DFG   ||
        }                                                                                                            // | || [B.1] PLH_DFH   ||
        checkOptIntDrift(&out.Drifts, "intel_hwp_dynamic_boost", guards.IntelHWPDynamicBoost,                        // | || [B.1] PLH_C1A   ||
            out.HWPBoost, "Intel HWP dynamic boost shifted from calibration.")                                       // | || [B.1] PLH_C1B   ||
        checkOptIntDrift(&out.Drifts, "vm_page_cluster", guards.VMPageCluster,                                       // | || [B.1] PLH_C2A   ||
            out.VMPageCluster, "zram page-cluster sysctl differs from calibration.")                                 // | || [B.1] PLH_C2B   ||
        checkOptIntDrift(&out.Drifts, "vm_watermark_boost_factor", guards.VMWatermarkBoostFactor,                    // | || [B.1] PLH_C3A   ||
            out.VMWatermarkBoost, "zram watermark_boost_factor differs from calibration.")                           // | || [B.1] PLH_C3B   ||
        checkOptIntDrift(&out.Drifts, "vm_swappiness", guards.VMSwappiness,                                          // | || [B.1] PLH_C4A   ||
            out.VMSwappiness, "vm.swappiness differs from calibration.")                                             // | || [B.1] PLH_C4B   ||
        checkOptIntDrift(&out.Drifts, "ollama_flash_attention", guards.OllamaFlashAttention,                         // | || [B.1] PLH_C5A   ||
            out.OllamaFlashAttn, "OLLAMA_FLASH_ATTENTION differs from calibration.")                                 // | || [B.1] PLH_C5B   ||
        wantKV := strings.TrimSpace(guards.OllamaKVCacheType)                                                        // | || [B.1] PLH_KV1   ||
        if wantKV != "" && out.OllamaKVCacheType != "" && out.OllamaKVCacheType != wantKV {                          // | || [B.1] PLH_KV2   ||
            out.Drifts = append(out.Drifts, HostDriftItem{                                                           // | || [B.1] PLH_KV3   ||
                Field: "ollama_kv_cache_type", Expected: wantKV, Observed: out.OllamaKVCacheType,                    // | || [B.1] PLH_KV4   ||
                Note: "OLLAMA_KV_CACHE_TYPE differs from calibrated q8_0 floor.",                                    // | || [B.1] PLH_KV5   ||
            })                                                                                                       // | || [B.1] PLH_KV6   ||
        }                                                                                                            // | || [B.1] PLH_KVE   ||
        if renderNode != "" && !out.VAAPIPresent {                                                                   // | || [B.1] PLH_VN1   ||
            out.Drifts = append(out.Drifts, HostDriftItem{                                                           // | || [B.1] PLH_VN2   ||
                Field: "vaapi_render_node", Expected: renderNode, Observed: "missing",                               // | || [B.1] PLH_VN3   ||
                Note: "Expected Intel Quick Sync render node not found under /dev/dri.",                             // | || [B.1] PLH_VN4   ||
            })                                                                                                       // | || [B.1] PLH_VN5   ||
        }                                                                                                            // | || [B.1] PLH_VNE   ||
    }                                                                                                                // | || [B.1] PLH_DFZ   ||
    return out, nil                                                                                                  // | || [B.1] PLH_RET   ||
}                                                                                                                    // | || [B.1] FN_PLHE   ||
// FormatLiveBodyLine renders a single compact live-telemetry pulse for `boot`.                                      // | || [B.1] DOC_FLB   ||
func FormatLiveBodyLine(t LiveHostTelemetry) string {                                                                // | || [B.1] FN_FLB    ||
    if !t.Available {                                                                                                // | || [B.1] FLB_NO    ||
        return ""                                                                                                    // | || [B.1] FLB_NR    ||
    }                                                                                                                // | || [B.1] FLB_NOE   ||
    var parts []string                                                                                               // | || [B.1] FLB_PTS   ||
    if t.RAMReserveMB > 0 {                                                                                          // | || [B.1] FLB_RM1   ||
        rm := fmt.Sprintf("avail=%dMiB/res=%dMiB", t.MemAvailableMB, t.RAMReserveMB)                                 // | || [B.1] FLB_RM2A  ||
        parts = append(parts, rm)                                                                                    // | || [B.1] FLB_RM2B  ||
    } else {                                                                                                         // | || [B.1] FLB_RM3   ||
        parts = append(parts, fmt.Sprintf("avail=%dMiB", t.MemAvailableMB))                                          // | || [B.1] FLB_RM4   ||
    }                                                                                                                // | || [B.1] FLB_RME   ||
    parts = append(parts, "kdump="+t.KdumpState)                                                                     // | || [B.1] FLB_KD    ||
    if t.DGPURuntimeStatus != "" {                                                                                   // | || [B.1] FLB_GP1   ||
        parts = append(parts, "gpu="+t.DGPURuntimeStatus)                                                            // | || [B.1] FLB_GP2   ||
    }                                                                                                                // | || [B.1] FLB_GPE   ||
    if t.PackageTempKnown {                                                                                          // | || [B.1] FLB_TP1   ||
        parts = append(parts, fmt.Sprintf("pkg=%dC", t.PackageTempC))                                                // | || [B.1] FLB_TP2   ||
    }                                                                                                                // | || [B.1] FLB_TPE   ||
    if len(t.Drifts) > 0 {                                                                                           // | || [B.1] FLB_DR1   ||
        parts = append(parts, fmt.Sprintf("drift=%d -> run 'cpi-si host'", len(t.Drifts)))                           // | || [B.1] FLB_DR2   ||
    } else {                                                                                                         // | || [B.1] FLB_DR3   ||
        parts = append(parts, "drift=0")                                                                             // | || [B.1] FLB_DR4   ||
    }                                                                                                                // | || [B.1] FLB_DRE   ||
    return strings.Join(parts, " | ")                                                                                // | || [B.1] FLB_RET   ||
}                                                                                                                    // | || [B.1] FN_FLBE   ||
// RunHost renders a complete read-only calibrated-vs-live host diagnostic report to w.                              // | || [B.1] DOC_RH    ||
func RunHost(agentsDir string, opts HostOptions, w io.Writer) error {                                                // | || [B.1] FN_RH     ||
    t, err := ProbeLiveHost(agentsDir, opts)                                                                         // | || [B.1] RH_PRB    ||
    if err != nil {                                                                                                  // | || [B.1] RH_ERR    ||
        return err                                                                                                   // | || [B.1] RH_ERET   ||
    }                                                                                                                // | || [B.1] RH_EE     ||
    hdr := "=== CPI-SI LIVE HOST-BODY PROBE (PASSIVE / READ-ONLY) ==="                                               // | || [B.1] RH_HDR0   ||
    if _, err := fmt.Fprintln(w, hdr); err != nil {                                                                  // | || [B.1] RH_HDR    ||
        return err                                                                                                   // | || [B.1] RH_HERR   ||
    }                                                                                                                // | || [B.1] RH_HE     ||
    if !t.Available {                                                                                                // | || [B.1] RH_NO     ||
        _, err := fmt.Fprintf(w, "STATUS:      unavailable (platform=%s)\n", t.Platform)                             // | || [B.1] RH_NR     ||
        return err                                                                                                   // | || [B.1] RH_NRET   ||
    }                                                                                                                // | || [B.1] RH_NOE    ||
    gpuLine := valueOrDash(t.DGPURuntimeStatus) + " (" + t.DGPUPCIBusID + ", passive)"                               // | || [B.1] RH_GPU    ||
    tempLine := "unknown"                                                                                            // | || [B.1] RH_TP0    ||
    if t.PackageTempKnown {                                                                                          // | || [B.1] RH_TP1    ||
        tempLine = fmt.Sprintf("%d C (%s)", t.PackageTempC, t.PackageTempZone)                                       // | || [B.1] RH_TP2    ||
    }                                                                                                                // | || [B.1] RH_TPE    ||
    rptFmt := "PLATFORM:    %s\n" +                                                                                  // | || [B.1] RH_F1     ||
        "RAM_LIVE:    total=%d MiB | available=%d MiB | reserve=%d MiB\n" +                                          // | || [B.1] RH_F2     ||
        "KDUMP:       %s\n" +                                                                                        // | || [B.1] RH_F3     ||
        "SYSCTLS:     hwp_dynamic_boost=%s | page-cluster=%s | " +                                                   // | || [B.1] RH_F4     ||
        "watermark_boost_factor=%s | swappiness=%s\n" +                                                              // | || [B.1] RH_F5     ||
        "GPU_RTD3:    %s\nVAAPI_NODE:  %s (present=%v)\n" +                                                          // | || [B.1] RH_F6     ||
        "OLLAMA_ENV:  flash_attn=%s | kv_cache=%s\nPKG_THERM:   %s\nDRIFT_COUNT: %d\n"                               // | || [B.1] RH_F7     ||
    _, err = fmt.Fprintf(w, rptFmt, t.Platform, t.MemTotalMB, t.MemAvailableMB, t.RAMReserveMB,                      // | || [B.1] RH_P1     ||
        t.KdumpState, valueOrDash(t.HWPBoost), valueOrDash(t.VMPageCluster),                                         // | || [B.1] RH_P2     ||
        valueOrDash(t.VMWatermarkBoost), valueOrDash(t.VMSwappiness), gpuLine,                                       // | || [B.1] RH_P3     ||
        valueOrDash(t.VAAPIRenderNode), t.VAAPIPresent, valueOrDash(t.OllamaFlashAttn),                              // | || [B.1] RH_P4     ||
        valueOrDash(t.OllamaKVCacheType), tempLine, len(t.Drifts))                                                   // | || [B.1] RH_P5     ||
    if err != nil {                                                                                                  // | || [B.1] RH_PE1    ||
        return err                                                                                                   // | || [B.1] RH_PE2    ||
    }                                                                                                                // | || [B.1] RH_PE3    ||
    for _, d := range t.Drifts {                                                                                     // | || [B.1] RH_LP     ||
        dFmt := "  DRIFT [%s] expected=%q observed=%q (%s)\n"                                                        // | || [B.1] RH_DF     ||
        if _, err := fmt.Fprintf(w, dFmt, d.Field, d.Expected, d.Observed, d.Note); err != nil {                     // | || [B.1] RH_DP     ||
            return err                                                                                               // | || [B.1] RH_DR     ||
        }                                                                                                            // | || [B.1] RH_DE     ||
    }                                                                                                                // | || [B.1] RH_LPE    ||
    return nil                                                                                                       // | || [B.1] RH_OK     ||
}                                                                                                                    // | || [B.1] FN_RHE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.1] END       ||
// || +---[ B.2: <Triangle> Bounded Sysfs & Proc Parsing Helpers (Zero Subprocesses) | Z=0 PARSERS ]--------------------+ || [B.2] PARSERS   ||
// || | DOC: WHAT - Parses `/proc/meminfo`, systemd `Environment=` lines, thermal zones & optional integer drifts.      | || [B.2] DOC_WHAT  ||
// || | DOC: WHY  - Keeps passive host collection zero-exec, pure stdlib, and sandbox-testable under `RootFS`.          | || [B.2] DOC_WHY   ||
// || | DOC: HOW  - Bounded line scans via `os.ReadFile` and `filepath.Glob` with deterministic sorting.                | || [B.2] DOC_HOW   ||
// || | ---[ B.2.1: Drift Comparator, RootFS Joiner & Passive File Parsers ([MIN/REQ]) ]------------------------------- | || [B.2.1] B2_FN   ||
// || | - - [ Group B.2.1.a: MemInfo, Systemd Drop-In & Thermal Zone Readers ] - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.2.1.a   ||
// checkOptIntDrift appends a HostDriftItem when an expected calibrated int differs from observed.                   // | || [B.2] DOC_CID   ||
func checkOptIntDrift(drifts *[]HostDriftItem, field string, exp *int, obs, note string) {                           // | || [B.2] FN_CID    ||
    if exp == nil || strings.TrimSpace(obs) == "" {                                                                  // | || [B.2] CID_NO    ||
        return                                                                                                       // | || [B.2] CID_NR    ||
    }                                                                                                                // | || [B.2] CID_NOE   ||
    want := strconv.Itoa(*exp)                                                                                       // | || [B.2] CID_WNT   ||
    if obs != want {                                                                                                 // | || [B.2] CID_DIF   ||
        item := HostDriftItem{Field: field, Expected: want, Observed: obs, Note: note}                               // | || [B.2] CID_ADD1  ||
        *drifts = append(*drifts, item)                                                                              // | || [B.2] CID_ADD2  ||
    }                                                                                                                // | || [B.2] CID_DE    ||
}                                                                                                                    // | || [B.2] FN_CIDE   ||
// valueOrDash replaces empty strings with "-" for aligned diagnostic output.                                        // | || [B.2] DOC_VOD   ||
func valueOrDash(s string) string {                                                                                  // | || [B.2] FN_VOD    ||
    if strings.TrimSpace(s) == "" {                                                                                  // | || [B.2] VOD_EMP   ||
        return "-"                                                                                                   // | || [B.2] VOD_DSH   ||
    }                                                                                                                // | || [B.2] VOD_EE    ||
    return s                                                                                                         // | || [B.2] VOD_RET   ||
}                                                                                                                    // | || [B.2] FN_VODE   ||
// rootJoin safely maps a slash-rooted Linux path under an injectable RootFS sandbox directory.                      // | || [B.2] DOC_RJ    ||
func rootJoin(rootFS, absSlash string) string {                                                                      // | || [B.2] FN_RJ     ||
    clean := strings.TrimPrefix(strings.ReplaceAll(absSlash, "\\", "/"), "/")                                        // | || [B.2] RJ_CLN    ||
    return filepath.Join(rootFS, filepath.FromSlash(clean))                                                          // | || [B.2] RJ_RET    ||
}                                                                                                                    // | || [B.2] FN_RJE    ||
// readTrimmedSysFile reads a short sysfs/proc scalar file and trims whitespace cleanly.                             // | || [B.2] DOC_RTS   ||
func readTrimmedSysFile(path string) (string, bool) {                                                                // | || [B.2] FN_RTS    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] RTS_RD    ||
    if err != nil {                                                                                                  // | || [B.2] RTS_ERR   ||
        return "", false                                                                                             // | || [B.2] RTS_NO    ||
    }                                                                                                                // | || [B.2] RTS_EE    ||
    return strings.TrimSpace(string(raw)), true                                                                      // | || [B.2] RTS_OK    ||
}                                                                                                                    // | || [B.2] FN_RTSE   ||
// readMemInfoMB parses MemTotal and MemAvailable (in MiB) from `/proc/meminfo` cleanly.                             // | || [B.2] DOC_RMI   ||
func readMemInfoMB(path string) (totalMB, availMB int, ok bool) {                                                    // | || [B.2] FN_RMI    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] RMI_RD    ||
    if err != nil {                                                                                                  // | || [B.2] RMI_ERR   ||
        return 0, 0, false                                                                                           // | || [B.2] RMI_NO    ||
    }                                                                                                                // | || [B.2] RMI_EE    ||
    var gotTotal, gotAvail bool                                                                                      // | || [B.2] RMI_FLG   ||
    for _, line := range strings.Split(string(raw), "\n") {                                                          // | || [B.2] RMI_LP    ||
        fields := strings.Fields(line)                                                                               // | || [B.2] RMI_FD    ||
        if len(fields) < 2 {                                                                                         // | || [B.2] RMI_SK    ||
            continue                                                                                                 // | || [B.2] RMI_CNT   ||
        }                                                                                                            // | || [B.2] RMI_SKE   ||
        switch fields[0] {                                                                                           // | || [B.2] RMI_SW    ||
        case "MemTotal:":                                                                                            // | || [B.2] RMI_C1    ||
            if kb, err := strconv.Atoi(fields[1]); err == nil {                                                      // | || [B.2] RMI_P1    ||
                totalMB = kb / 1024                                                                                  // | || [B.2] RMI_S1    ||
                gotTotal = true                                                                                      // | || [B.2] RMI_G1    ||
            }                                                                                                        // | || [B.2] RMI_P1E   ||
        case "MemAvailable:":                                                                                        // | || [B.2] RMI_C2    ||
            if kb, err := strconv.Atoi(fields[1]); err == nil {                                                      // | || [B.2] RMI_P2    ||
                availMB = kb / 1024                                                                                  // | || [B.2] RMI_S2    ||
                gotAvail = true                                                                                      // | || [B.2] RMI_G2    ||
            }                                                                                                        // | || [B.2] RMI_P2E   ||
        }                                                                                                            // | || [B.2] RMI_SWE   ||
    }                                                                                                                // | || [B.2] RMI_LPE   ||
    return totalMB, availMB, gotTotal && gotAvail                                                                    // | || [B.2] RMI_RET   ||
}                                                                                                                    // | || [B.2] FN_RMIE   ||
// parseSystemdEnvFile extracts `Environment=KEY=VAL` entries from a systemd override drop-in.                       // | || [B.2] DOC_PSE   ||
func parseSystemdEnvFile(path string) map[string]string {                                                            // | || [B.2] FN_PSE    ||
    out := make(map[string]string)                                                                                   // | || [B.2] PSE_MP    ||
    raw, err := os.ReadFile(path)                                                                                    // | || [B.2] PSE_RD    ||
    if err != nil {                                                                                                  // | || [B.2] PSE_ERR   ||
        return out                                                                                                   // | || [B.2] PSE_ER    ||
    }                                                                                                                // | || [B.2] PSE_EE    ||
    text := strings.ReplaceAll(string(raw), "\r\n", "\n")                                                            // | || [B.2] PSE_LF    ||
    for _, line := range strings.Split(text, "\n") {                                                                 // | || [B.2] PSE_LP    ||
        trim := strings.TrimSpace(line)                                                                              // | || [B.2] PSE_TRM   ||
        if !strings.HasPrefix(trim, "Environment=") {                                                                // | || [B.2] PSE_SK    ||
            continue                                                                                                 // | || [B.2] PSE_CNT   ||
        }                                                                                                            // | || [B.2] PSE_SKE   ||
        kv := strings.TrimSpace(strings.TrimPrefix(trim, "Environment="))                                            // | || [B.2] PSE_KV    ||
        kv = strings.Trim(kv, `"'`)                                                                                  // | || [B.2] PSE_UNQ   ||
        idx := strings.IndexByte(kv, '=')                                                                            // | || [B.2] PSE_EQ    ||
        if idx <= 0 {                                                                                                // | || [B.2] PSE_BAD   ||
            continue                                                                                                 // | || [B.2] PSE_BC    ||
        }                                                                                                            // | || [B.2] PSE_BE    ||
        out[strings.TrimSpace(kv[:idx])] = strings.TrimSpace(kv[idx+1:])                                             // | || [B.2] PSE_SET   ||
    }                                                                                                                // | || [B.2] PSE_LPE   ||
    return out                                                                                                       // | || [B.2] PSE_RET   ||
}                                                                                                                    // | || [B.2] FN_PSEE   ||
// readPackageThermalC scans thermal_zone* deterministically for x86_pkg_temp or TCPU in Celsius.                    // | || [B.2] DOC_RPT   ||
func readPackageThermalC(thermalDir string) (int, string, bool) {                                                    // | || [B.2] FN_RPT    ||
    zones, err := filepath.Glob(filepath.Join(thermalDir, "thermal_zone*"))                                          // | || [B.2] RPT_GLB   ||
    if err != nil || len(zones) == 0 {                                                                               // | || [B.2] RPT_NO    ||
        return 0, "", false                                                                                          // | || [B.2] RPT_NR    ||
    }                                                                                                                // | || [B.2] RPT_NOE   ||
    sort.Strings(zones)                                                                                              // | || [B.2] RPT_SRT   ||
    for _, wantType := range []string{"x86_pkg_temp", "TCPU"} {                                                      // | || [B.2] RPT_LP1   ||
        for _, z := range zones {                                                                                    // | || [B.2] RPT_LP2   ||
            tp, ok := readTrimmedSysFile(filepath.Join(z, "type"))                                                   // | || [B.2] RPT_TP    ||
            if !ok || tp != wantType {                                                                               // | || [B.2] RPT_SK1   ||
                continue                                                                                             // | || [B.2] RPT_C1    ||
            }                                                                                                        // | || [B.2] RPT_SK1E  ||
            val, ok := readTrimmedSysFile(filepath.Join(z, "temp"))                                                  // | || [B.2] RPT_VAL   ||
            if !ok {                                                                                                 // | || [B.2] RPT_SK2   ||
                continue                                                                                             // | || [B.2] RPT_C2    ||
            }                                                                                                        // | || [B.2] RPT_SK2E  ||
            if milli, err := strconv.Atoi(val); err == nil {                                                         // | || [B.2] RPT_PRS   ||
                return milli / 1000, wantType, true                                                                  // | || [B.2] RPT_OK    ||
            }                                                                                                        // | || [B.2] RPT_PE    ||
        }                                                                                                            // | || [B.2] RPT_LP2E  ||
    }                                                                                                                // | || [B.2] RPT_LP1E  ||
    return 0, "", false                                                                                              // | || [B.2] RPT_NONE  ||
}                                                                                                                    // | || [B.2] FN_RPTE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.2] END       ||
// || +---[ B.3: {Circle} Pure Host Telemetry Protocol Selector | Z=0 PROTOCOL ]----------------------------------------+ || [B.3] PROTOCOL  ||
// || | DOC: WHAT - Evaluates an optional `*LiveHostTelemetry` cleanly onto Quad-State `HostStatusCode`.                | || [B.3] DOC_WHAT  ||
// || | DOC: WHY  - Keeps calibration-drift status pure for Block 4 `HostTriadGate` & 16B Proof Sheet synthesis.        | || [B.3] DOC_WHY   ||
// || | DOC: HOW  - Nil or unavailable yields `0:AWAIT`; detected drifts yield `-1:ROLLBACK`; zero drift yields `+1`.   | || [B.3] DOC_HOW   ||
// || | ---[ B.3.1: Quad-State Telemetry Evaluator ([MIN/REQ]) ]------------------------------------------------------- | || [B.3.1] B3_FN   ||
// || | - - [ Group B.3.1.a: Telemetry Record to T4 Projection ] - - - - - - - - - - - - - - - - - - - - - - - - - - -  | || [GRP] B.3.1.a   ||
// HostProtocolStatus projects an optional LiveHostTelemetry onto Quad-State HostStatusCode.                         // | || [B.3] DOC_PS    ||
func HostProtocolStatus(t *LiveHostTelemetry) HostStatusCode {                                                       // | || [B.3] FN_PS     ||
    if t == nil || !t.Available {                                                                                    // | || [B.3] CHK_NIL   ||
        return HostStatusAwait                                                                                       // | || [B.3] RET_AW    ||
    }                                                                                                                // | || [B.3] END_NIL   ||
    if len(t.Drifts) > 0 {                                                                                           // | || [B.3] CHK_DRF   ||
        return HostStatusRollback                                                                                    // | || [B.3] RET_RBK   ||
    }                                                                                                                // | || [B.3] END_DRF   ||
    return HostStatusProceed                                                                                       // ==| || [B.3] RET_OK    ||
}                                                                                                                    // | || [B.3] FN_PSE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [B.3] END       ||
// ||   + - [ B.4: {Circle} Tri-Audience WHY & Body Contract (BODY --> AUDIT) | Z=-1 SANCTUARY ] - - - - - - - - - - - -+ || [B.4] WHY       ||
// ||   : For Everyday Builders: Checks live RAM, thermal sensors, and system guards silently without waking the GPU.   : || [B.4] HUMAN     ||
// ||   : For Intermediate Developers: Pairs `ProbeLiveHost`, `FormatLiveBodyLine`, `RunHost`, and pure sysfs parsers   : || [B.4] INTERMED  ||
// ||   :   cleanly inside Block 3 under `class=go_body.pkg` with injectable `RootFS` isolation.                        : || [B.4] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-subprocess, zero-sudo Layer-2 passive telemetry Y-Space enforcing  : || [B.4] ENGINE    ||
// ||   :   `os.Stat`-only DRM node checks (`no_leak=true`, zero `func main()`, zero `func Test*()`).                   : || [B.4] ENGINE+   ||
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
// || | - [A.1]   [VERIFY]   Always Pass : `VerifyHostCalipers` pinning Rev 5, default PCI address & T4 bounds.         | || [A.0] ITEM_1    ||
// || | - [A.2]   [VALIDATE] Never Fail  : `HostBoundsProbe` & `PreflightHost` testing passive sysfs & drift capture.   | || [A.0] ITEM_2    ||
// || | - [A.3]   [TRIAD]    Assertions  : `HostTriadGate` Signal Triad + 4-Signal Quad & `DAR_MAP` coordinates.        | || [A.0] ITEM_3    ||
// || | - [A.4]   [EMERGE]   Test Bench  : External 4-section `-race` suite (`tests/unit/substrate/host_test.go`).      | || [A.0] ITEM_4    ||
// || | - [A.5]   [PROOF]    Proof Sheet : Executable `BuildHostProofSheet` (16B POD, 1x eval, earned baton).           | || [A.0] ITEM_5    ||
// || | - [A.6]   [WHY]      Contract    : Tri-Audience WHY & `@audit_contract` (`archetype=go_pkg_qa`).                | || [A.0] ITEM_6    ||
// || | T4 Tripwires: +1:PROCEED | 0:AWAIT (unavailable) | -1:ROLLBACK (drift caught) | NULL:HALT (caliper drift).      | || [A.0] T4_GATE   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.0] END       ||
// || +---[ A.1: [VERIFY] Section 1 - Always Pass (Static Parameter Calipers) | Z=0 CALIBERS ]--------------------------+ || [A.1] PINS      ||
// || | DOC: WHAT - Verifies Rev 5, `ModuleIDHost`, `DefaultDGPUPCIDevice`, width ladder & T4 polarity pins.            | || [A.1] DOC_WHAT  ||
// || | DOC: WHY  - Ensures passive GPU RTD3 address and telemetry corridor pins stay locked before probing.            | || [A.1] DOC_WHY   ||
// || | DOC: HOW  - Pure zero-allocation predicate evaluated first inside `BuildHostProofSheet`.                        | || [A.1] DOC_HOW   ||
// || | ---[ A.1.1: Immutable Caliper Verification Predicate ([MIN/REQ]) ]--------------------------------------------- | || [A.1.1] CAL_FN  ||
// || | - - [ Group A.1.1.a: Revision, PCI Sentinel, Width Ladder & T4 Calipers ] - - - - - - - - - - - - - - - - - -   | || [GRP] A.1.1.a   ||
// VerifyHostCalipers returns true iff all immutable Block 2 Layer-2 bounds remain consistent.                       // | || [A.1] DOC_CAL   ||
func VerifyHostCalipers() bool {                                                                                     // | || [A.1] FN_CAL    ||
    return HostInterfaceRev == 5 && ModuleIDHost != "" && DefaultDGPUPCIDevice != "" &&                              // | || [A.1] REV_PIN   ||
        (HostWordMinBits/2) == HostTritMinLanes &&                                                                   // | || [A.1] LAD_MIN   ||
        (HostTritMaxLanes*2) == HostWordMaxBits &&                                                                   // | || [A.1] LAD_MAX   ||
        HostFallbackMinCap > 0 && HostFallbackMinCap <= HostIdealCap &&                                              // | || [A.1] ENV_LO    ||
        HostIdealCap <= HostMaxCap && HostBufferCap >= HostFallbackMinCap &&                                         // | || [A.1] ENV_HI    ||
        HostBufferCap <= HostMaxCap &&                                                                               // | || [A.1] CORR_MAX  ||
        HostErrOk == 0 && HostErrFault != 0 && HostErrTripwire != 0 &&                                               // | || [A.1] ERR_PIN   ||
        HostStatusProceed == 1 && HostStatusAwait == 0 &&                                                            // | || [A.1] T4_HI     ||
        HostStatusRollback == -1 && HostStatusHalt == -2                                                           // ==| || [A.1] T4_LO     ||
}                                                                                                                    // | || [A.1] CAL_END   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.1] END       ||
// || +---[ A.2: [VALIDATE] Section 2 - Never Fail (Non-Destructive Cell Self-Audit) | Z=0 RUNTIME PROBE ]--------------+ || [A.2] AUDIT     ||
// || | DOC: WHAT - Runs `HostBoundsProbe` and isolated mock-sysroot 4-section `PreflightHost()` self-audit.            | || [A.2] DOC_WHAT  ||
// || | DOC: WHY  - Proves zero-drift pass, injected kdump/Ollama drift catch, absent RootFS & < 160 B live pulse.      | || [A.2] DOC_WHY   ||
// || | DOC: HOW  - Uses `HostOptions{RootFS: sysRoot}` inside `os.MkdirTemp`; zero live host or DRM byte reads.        | || [A.2] DOC_HOW   ||
// || | ---[ A.2.1: Corridor Bounds Probe & Preflight Self-Audit ([MIN/REQ]) ]----------------------------------------- | || [A.2.1] PROBES  ||
// || | - - [ Group A.2.1.a: Passive Sysroot Clean Pass & Injected Drift Checks ] - - - - - - - - - - - - - - - - - -   | || [GRP] A.2.1.a   ||
// HostBoundsProbe verifies caller capacity lies inside [HostFallbackMinCap ..= HostMaxCap].                         // | || [A.2] DOC_BP    ||
func HostBoundsProbe(capVal uint32) HostStatusCode {                                                                 // | || [A.2] FN_BP     ||
    if capVal < HostFallbackMinCap || capVal > HostMaxCap {                                                          // | || [A.2] BP_CHK    ||
        return HostStatusRollback                                                                                    // | || [A.2] BP_ERR    ||
    }                                                                                                                // | || [A.2] BP_END    ||
    return HostStatusProceed                                                                                         // | || [A.2] BP_OK     ||
}                                                                                                                    // | || [A.2] FN_BPE    ||
// PreflightHost executes a 4-section pre-flight self-audit for substrate/host.                                      // | || [A.2] DOC_PH    ||
// @triggers tests/unit/substrate/host_test.go                                                                       // | || [A.2] DOC_PH2   ||
func PreflightHost() CheckResult {                                                                                   // | || [A.2] FN_PH     ||
    const check = "host_preflight_4section"                                                                          // | || [A.2] PH_CHK    ||
    tempDir, err := os.MkdirTemp("", "cpisi-host-preflight-*")                                                       // | || [A.2] PH_TMP    ||
    if err != nil {                                                                                                  // | || [A.2] PH_TE     ||
        return CheckFail(SeverityFatal, ModuleIDHost, check, err.Error())                                            // | || [A.2] PH_TF     ||
    }                                                                                                                // | || [A.2] PH_TEE    ||
    defer func() { _ = os.RemoveAll(tempDir) }()                                                                     // | || [A.2] PH_DEF    ||
    agents := filepath.Join(tempDir, "agents")                                                                       // | || [A.2] PH_AG     ||
    rootFS := filepath.Join(tempDir, "sysroot")                                                                      // | || [A.2] PH_RF     ||
    writeF := func(p, body string) {                                                                                 // | || [A.2] PH_WF     ||
        _ = os.MkdirAll(filepath.Dir(p), 0o755)                                                                      // | || [A.2] PH_WFM    ||
        _ = os.WriteFile(p, []byte(body), 0o644)                                                                     // | || [A.2] PH_WFW    ||
    }                                                                                                                // | || [A.2] PH_WFE    ||
    calJSON := "{\n" +                                                                                               // | || [A.2] PH_C1     ||
        `  "block_2_opening":{"active_platform":"linux",` +                                                          // | || [A.2] PH_C2     ||
        `"non_headless_guards":{"desktop_ram_reserve_mb":3072}},` + "\n" +                                           // | || [A.2] PH_C3     ||
        `  "block_3_body":{"platforms":{"linux":{"hardware":{` + "\n" +                                              // | || [A.2] PH_C4     ||
        `    "memory_and_swap":{"crashkernel_reserved_mb_current_boot":512},` + "\n" +                               // | || [A.2] PH_C5     ||
        `    "gpus":{"display_igpu":{"render_node":"/dev/dri/renderD129"},` +                                        // | || [A.2] PH_C6     ||
        `"compute_dgpu":{"pci_bus_id":"0000:01:00.0"}},` + "\n" +                                                    // | || [A.2] PH_C7     ||
        `    "system_guards":{"vm_swappiness":15,"vm_page_cluster":0,` +                                             // | || [A.2] PH_C8     ||
        `"vm_watermark_boost_factor":0,"intel_hwp_dynamic_boost":1,` +                                               // | || [A.2] PH_C9     ||
        `"kdump_crashkernel_state":"disabled_armed_next_restart_reclaims_512mb",` +                                  // | || [A.2] PH_C10    ||
        `"ollama_flash_attention":1,"ollama_kv_cache_type":"q8_0"}` + "\n" +                                         // | || [A.2] PH_C11    ||
        "  }}}}\n}\n"                                                                                                // | || [A.2] PH_C12    ||
    writeF(filepath.Join(agents, "host", "hardware_calibration.json"), calJSON)                                      // | || [A.2] PH_WC     ||
    memBody := "MemTotal:       15524076 kB\nMemAvailable:   10444800 kB\n"                                          // | || [A.2] PH_MB     ||
    writeF(rootJoin(rootFS, "/proc/meminfo"), memBody)                                                               // | || [A.2] PH_W1     ||
    writeF(rootJoin(rootFS, "/sys/kernel/kexec_crash_size"), "536870912\n")                                          // | || [A.2] PH_W2     ||
    writeF(rootJoin(rootFS, "/sys/devices/system/cpu/intel_pstate/hwp_dynamic_boost"), "1\n")                        // | || [A.2] PH_W3     ||
    writeF(rootJoin(rootFS, "/proc/sys/vm/page-cluster"), "0\n")                                                     // | || [A.2] PH_W4     ||
    writeF(rootJoin(rootFS, "/proc/sys/vm/watermark_boost_factor"), "0\n")                                           // | || [A.2] PH_W5     ||
    writeF(rootJoin(rootFS, "/proc/sys/vm/swappiness"), "15\n")                                                      // | || [A.2] PH_W6     ||
    pciSt := rootJoin(rootFS, "/sys/bus/pci/devices/0000:01:00.0/power/runtime_status")                              // | || [A.2] PH_PCI    ||
    writeF(pciSt, "suspended\n")                                                                                     // | || [A.2] PH_W7     ||
    writeF(rootJoin(rootFS, "/dev/dri/renderD129"), "")                                                              // | || [A.2] PH_W8     ||
    ovPath := rootJoin(rootFS, "/etc/systemd/system/ollama.service.d/override.conf")                                 // | || [A.2] PH_OVP    ||
    ovOK := "[Service]\nEnvironment=\"OLLAMA_FLASH_ATTENTION=1\"\n" +                                                // | || [A.2] PH_OV1    ||
        "Environment=\"OLLAMA_KV_CACHE_TYPE=q8_0\"\n"                                                                // | || [A.2] PH_OV2    ||
    writeF(ovPath, ovOK)                                                                                             // | || [A.2] PH_W9     ||
    writeF(rootJoin(rootFS, "/sys/class/thermal/thermal_zone0/type"), "x86_pkg_temp\n")                              // | || [A.2] PH_W10    ||
    writeF(rootJoin(rootFS, "/sys/class/thermal/thermal_zone0/temp"), "64000\n")                                     // | || [A.2] PH_W11    ||
    tel, err := ProbeLiveHost(agents, HostOptions{RootFS: rootFS})                                                   // | || [A.2] PH_S1     ||
    if err != nil || !tel.Available || len(tel.Drifts) != 0 {                                                        // | || [A.2] PH_S1C    ||
        msg := fmt.Sprintf("Sec 1 expected clean passive probe, got err=%v tel=%+v", err, tel)                       // | || [A.2] PH_S1M    ||
        return CheckFail(SeverityCritical, ModuleIDHost, check, msg)                                                 // | || [A.2] PH_S1F    ||
    }                                                                                                                // | || [A.2] PH_S1E    ||
    writeF(rootJoin(rootFS, "/sys/kernel/kexec_crash_size"), "0\n")                                                  // | || [A.2] PH_S2A    ||
    writeF(ovPath, "[Service]\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=f16\"\n")                                          // | || [A.2] PH_S2B    ||
    drifted, err := ProbeLiveHost(agents, HostOptions{RootFS: rootFS})                                               // | || [A.2] PH_S2R    ||
    if err != nil || len(drifted.Drifts) < 2 {                                                                       // | || [A.2] PH_S2C    ||
        msg := fmt.Sprintf("Sec 2 expected >=2 drifts, got %+v (err=%v)", drifted.Drifts, err)                       // | || [A.2] PH_S2M    ||
        return CheckFail(SeverityCritical, ModuleIDHost, check, msg)                                                 // | || [A.2] PH_S2F    ||
    }                                                                                                                // | || [A.2] PH_S2E    ||
    unavail, err := ProbeLiveHost(agents, HostOptions{RootFS: filepath.Join(tempDir, "absent")})                     // | || [A.2] PH_S3R    ||
    if err != nil || unavail.Available {                                                                             // | || [A.2] PH_S3C    ||
        msg := fmt.Sprintf("Sec 3 missing rootfs expected Available=false, got err=%v avail=%v",                     // | || [A.2] PH_S3M1   ||
            err, unavail.Available)                                                                                  // | || [A.2] PH_S3M2   ||
        return CheckFail(SeverityCritical, ModuleIDHost, check, msg)                                                 // | || [A.2] PH_S3F    ||
    }                                                                                                                // | || [A.2] PH_S3E    ||
    line := FormatLiveBodyLine(tel)                                                                                  // | || [A.2] PH_S4     ||
    if line == "" || len(line) >= 160 {                                                                              // | || [A.2] PH_S4C    ||
        msg := fmt.Sprintf("Sec 4 live body line out of bounds (%dB): %q", len(line), line)                          // | || [A.2] PH_S4M    ||
        return CheckFail(SeverityCritical, ModuleIDHost, check, msg)                                                 // | || [A.2] PH_S4F    ||
    }                                                                                                                // | || [A.2] PH_S4E    ||
    return CheckPass(ModuleIDHost, check,                                                                            // | || [A.2] PH_OK1    ||
        "Passive live host probe & calibration drift detector passed all 4 micro gates.")                          // ==| || [A.2] PH_OK2    ||
}                                                                                                                    // | || [A.2] FN_PHE    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.2] END       ||
// || +---[ A.3: [TRIAD] Section 3 - Live Assertions, Signal Triad & DAR Map | AUDIT --> CLOSING ]----------------------+ || [A.3] TRIAD     ||
// || | DOC: WHAT - Runs `HostTriadGate` (`Catch`/`Throw`/`Tripwire`) and maps 4-Signal Quad + O(1) `DAR_MAP`.          | || [A.3] DOC_WHAT  ||
// || | DOC: WHY  - Fails closed (`HostStatusHalt`) on caliper drift before Block 5 Flight Cards commit results.        | || [A.3] DOC_WHY   ||
// || | DOC: HOW  - Composes `VerifyHostCalipers`, `PreflightHost` & `HostProtocolStatus` cleanly.                      | || [A.3] DOC_HOW   ||
// || | ---[ A.3.1: Live Signal Triad Gate & DAR Coordinates ([STD]) ]------------------------------------------------- | || [A.3.1] TRIAD_FN||
// || | - - [ Group A.3.1.a: Triad Interlock & O(1) DAR Fault Localization ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.3.1.a   ||
// HostTriadGate runs the live Signal Triad returning Proceed, Await, Rollback, or Halt.                             // | || [A.3] DOC_TG    ||
func HostTriadGate(t *LiveHostTelemetry) HostStatusCode {                                                            // | || [A.3] FN_TG     ||
    if !VerifyHostCalipers() || !PreflightHost().IsPass() {                                                          // | || [A.3] TG_WIRE   ||
        return HostStatusHalt                                                                                        // | || [A.3] TG_HLT    ||
    }                                                                                                                // | || [A.3] TG_END    ||
    return HostProtocolStatus(t)                                                                                   // ==| || [A.3] TG_RET    ||
}                                                                                                                    // | || [A.3] FN_TGE    ||
// || | +1:CLEAR | 0:CATCH | -1:THROW | NULL:TRIPWIRE -> Quad-State Audit Signal Semantics                              | || [A.3] SIG_QUAD  ||
// || | DAR_MAP  : A.1=O.3_pci@R20 | A.2=preflight_host@R10 | A.3=host_triad_gate@R15 | A.4=host_test@R5                | || [A.3] DAR_MAP   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.3] END       ||
// || +---[ A.4: [EMERGE] Section 4 - External Four-Section Go Test Bench | Z=0 UNIT_TESTS ]----------------------------+ || [A.4] TESTS     ||
// || | DOC: WHAT - Binds Layer-2 passive host probe cleanly to `tests/unit/substrate/host_test.go` under `-race`.      | || [A.4] DOC_WHAT  ||
// || | DOC: WHY  - Keeps `testing` out of production binaries while verifying all 4 sections under the race detector.  | || [A.4] DOC_WHY   ||
// || | DOC: HOW  - Mirrors Always Pass, Never Fail, Invariants & Limits, and Emergence suites externally.              | || [A.4] DOC_HOW   ||
// || | ---[ A.4.1: Companion Race-Checked Go Test Contract ([STD]) ]-------------------------------------------------- | ||[A.4.1] RACE_SPEC||
// || | - - [ Group A.4.1.a: Four-Section Companion `host_test.go` Command & Scope ] - - - - - - - - - - - - - - - - -  | || [GRP] A.4.1.a   ||
// || | Command  : `CGO_ENABLED=0 go vet ./... && go test -count=1 -race ./tests/unit/substrate/... -run TestHost`      | || [A.4] TEST_CMD  ||
// || | Sections : Always Pass | Never Fail | Invariants & Limits | Emergence (BuildHostFlightCard + IsHostReady)       | || [A.4] FOUR_SEC  ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.4] END       ||
// || +---[ A.5: [PROOF] Executable Proof Sheet Synthesis (Valid vs Sound -> AUDIT --> CLOSING) | Z=0 PROOF_SHEET ]-----+ || [A.5] PROOF     ||
// || | DOC: WHAT - Synthesizes 16B `HostProofSheet` once (1x) over Sec 1..Sec 4 criteria & earned ladder baton.        | || [A.5] DOC_WHAT  ||
// || | DOC: WHY  - Turns the Ladder-and-Baton in O(1): Block 5 C.1/C.4 consume one baton without re-running preflight. | || [A.5] DOC_WHY   ||
// || | DOC: HOW  - `BuildHostProofSheet` releases `EarnedBaton = 1` strictly when `Validity > 0 && T4Verdict >= 0`.    | || [A.5] DOC_HOW   ||
// || | ---[ A.5.1: Executable 16B Proof Sheet & Earned Baton Synthesizer ([STD]) ]------------------------------------ | || [A.5.1] PROOF   ||
// || | - - [ Group A.5.1.a: 1x Criterion Synthesis & Earned Baton Release ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] A.5.1.a   ||
// BuildHostProofSheet synthesizes a 16-byte HostProofSheet once (1x) across Sec 1..Sec 4.                           // | || [A.5] DOC_PS1   ||
// Releases a non-zero EarnedBaton strictly when Validity > 0 and T4Verdict >= HostStatusAwait (0).                  // | || [A.5] DOC_PS2   ||
func BuildHostProofSheet(t *LiveHostTelemetry) HostProofSheet {                                                      // | || [A.5] FN_PS     ||
    s1 := int8(HostStatusRollback)                                                                                   // | || [A.5] PS_S1A    ||
    if VerifyHostCalipers() {                                                                                        // | || [A.5] PS_S1B    ||
        s1 = int8(HostStatusProceed)                                                                                 // | || [A.5] PS_S1C    ||
    }                                                                                                                // | || [A.5] PS_S1E    ||
    s2 := int8(HostStatusRollback)                                                                                   // | || [A.5] PS_S2A    ||
    if PreflightHost().IsPass() {                                                                                    // | || [A.5] PS_S2B    ||
        s2 = int8(HostStatusProceed)                                                                                 // | || [A.5] PS_S2C    ||
    }                                                                                                                // | || [A.5] PS_S2E    ||
    s3 := int8(HostProtocolStatus(t))                                                                                // | || [A.5] PS_S3     ||
    if s1 <= 0 || s2 <= 0 {                                                                                          // | || [A.5] PS_S3H    ||
        s3 = int8(HostStatusHalt)                                                                                    // | || [A.5] PS_S3HV   ||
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
    if s3 >= int8(HostStatusAwait) {                                                                                 // | || [A.5] PS_B3A    ||
        mask |= 0x0004                                                                                               // | || [A.5] PS_B3B    ||
    }                                                                                                                // | || [A.5] PS_B3E    ||
    if s4 > 0 {                                                                                                      // | || [A.5] PS_B4A    ||
        mask |= 0x0008                                                                                               // | || [A.5] PS_B4B    ||
    }                                                                                                                // | || [A.5] PS_B4E    ||
    validity := int8(HostStatusRollback)                                                                             // | || [A.5] PS_VLA    ||
    if validOK {                                                                                                     // | || [A.5] PS_VLB    ||
        validity = int8(HostStatusProceed)                                                                           // | || [A.5] PS_VLC    ||
    } else if t4 <= int8(HostStatusHalt) {                                                                           // | || [A.5] PS_VLD    ||
        validity = int8(HostStatusHalt)                                                                              // | || [A.5] PS_VLE    ||
    }                                                                                                                // | || [A.5] PS_VLF    ||
    soundness := int8(HostStatusRollback)                                                                            // | || [A.5] PS_SDA    ||
    if validOK && s3 > 0 {                                                                                           // | || [A.5] PS_SDB    ||
        soundness = int8(HostStatusProceed)                                                                          // | || [A.5] PS_SDC    ||
    } else if validOK && s3 == int8(HostStatusAwait) {                                                               // | || [A.5] PS_SDD    ||
        soundness = int8(HostStatusAwait)                                                                            // | || [A.5] PS_SDE    ||
    }                                                                                                                // | || [A.5] PS_SDF    ||
    var baton uint32                                                                                                 // | || [A.5] PS_BTA    ||
    esc := HostErrFault                                                                                              // | || [A.5] PS_ESA    ||
    if validOK && t4 >= int8(HostStatusAwait) {                                                                      // | || [A.5] PS_CLR    ||
        baton = 1                                                                                                    // | || [A.5] PS_BT1    ||
        esc = HostErrOk                                                                                              // | || [A.5] PS_ES0    ||
    } else if t4 <= int8(HostStatusHalt) {                                                                           // | || [A.5] PS_HLT    ||
        esc = HostErrTripwire                                                                                        // | || [A.5] PS_ES2    ||
    }                                                                                                                // | || [A.5] PS_CLRE   ||
    return HostProofSheet{                                                                                           // | || [A.5] PS_RET    ||
        EarnedBaton: baton, CriteriaMask: mask, EscalationCode: esc,                                                 // | || [A.5] PS_F1     ||
        Sec1Verify: s1, Sec2Validate: s2, Sec3Triad: s3, Sec4Emerge: s4,                                             // | || [A.5] PS_F2     ||
        Validity: validity, Soundness: soundness, T4Verdict: t4, Reserved: 0,                                        // | || [A.5] PS_F3     ||
    }                                                                                                              // ==| || [A.5] PS_END    ||
}                                                                                                                    // | || [A.5] FN_PSE    ||
// || | sec1_always_pass : +1:CLEAR | sec2_never_fail : +1:CLEAR | sec3_assertions : +1:CLEAR | sec4 : +1:CLEAR         | || [A.5] SECS      ||
// || | validity / soundness : VALID / SOUND | escalations : NONE | t4_verdict : +1:PROCEED                             | || [A.5] VERDICT   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [A.5] END       ||
// ||   + - [ A.6: [WHY] Tri-Audience WHY & Audit Contract (AUDIT --> CLOSING) | Z=-1 SANCTUARY ] - - - - - - - - - - - + || [A.6] WHY       ||
// ||   : For Everyday Builders: Confirms live RAM, thermal & guard checks stay passive and catch real drift early.     : || [A.6] HUMAN     ||
// ||   : For Intermediate Developers: Pairs calipers, mock-sysroot `PreflightHost`, `HostTriadGate`, `DAR_MAP`, and    : || [A.6] INTERMED  ||
// ||   :   16B `BuildHostProofSheet` cleanly under `class=go_audit.pkg` (`archetype=go_pkg_qa`).                       : || [A.6] INTERMED+ ||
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
// || | - [C.1] [PLAY]    [MIN/REQ] Exec & Readiness : `BuildHostFlightCard`, `ExecuteHostProcedure`, `IsHostReady`.    | || [C.0] ITEM_1    ||
// || | - [C.2] [PROJECT] [MIN/REQ] DAR Projectors   : Live Double-Rail / Tryte5 projectors + 4 safe-stop positions.    | || [C.0] ITEM_2    ||
// || | - [C.3] [RECORD]  [STD]     Module Seal      : `HostModuleID`, `HostSealed` & Block 4 A.5 proof ref.            | || [C.0] ITEM_3    ||
// || | - [C.4] [COMMIT]  [STD]     Commit Gate      : `CanCommitHost`, `CommitHost` & `@closing_contract`.             | || [C.0] ITEM_4    ||
// || | - [C.5] [WITNESS] [MIN/REQ] 4 Voices & 3rdKey: Tri-Audience WHY, 4 witness lines & `@scripture_third_key`.      | || [C.0] ITEM_5    ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.0] END       ||
// || +---[ C.1: [PLAY] [EXEC] Sandwich-Effect Flight Card, Execution & Readiness Probes | Z=0 EXEC ]-------------------+ || [C.1] EXEC      ||
// || | DOC: WHAT - Runs Block 4 `BuildHostProofSheet` once (1x), stamps `HostFlightCard` & exposes readiness probes.   | || [C.1] DOC_WHAT  ||
// || | DOC: WHY  - Sandwich Effect guarantees no host telemetry commits until Block 4 clears `>= HostStatusAwait`.     | || [C.1] DOC_WHY   ||
// || | DOC: HOW  - `BuildHostFlightCard`, `ExecuteHostProcedure`, `IsHostReady` & `HostStatusLabel`.                   | || [C.1] DOC_HOW   ||
// || | ---[ C.1.1: Live Flight Card & Audit-Gated Execution Port ([MIN/REQ]) ]---------------------------------------- | ||[C.1.1] EXEC_PORT||
// || | - - [ Group C.1.1.a: Sandwich Execution & Non-Panicking Readiness Handshake ] - - - - - - - - - - - - - - - -   | || [GRP] C.1.1.a   ||
// BuildHostFlightCard populates a HostFlightCard once (1x) from Block 4 A.5 BuildHostProofSheet.                    // | || [C.1] DOC_FC    ||
// Sets BatonMask = 0x01 strictly when ps.EarnedBaton != 0 without re-running PreflightHost.                         // | || [C.1] DOC_FC2   ||
func BuildHostFlightCard(t *LiveHostTelemetry) HostFlightCard {                                                      // | || [C.1] FN_FC     ||
    ps := BuildHostProofSheet(t)                                                                                     // | || [C.1] FC_GATE   ||
    card := HostFlightCard{                                                                                          // | || [C.1] FC_LIT    ||
        DarCode:  uint32(ps.EscalationCode),                                                                         // | || [C.1] FC_DAR    ||
        MacroCPI: ps.Sec2Validate,                                                                                   // | || [C.1] FC_MC     ||
        MicroSI:  ps.T4Verdict,                                                                                      // | || [C.1] FC_MS     ||
    }                                                                                                                // | || [C.1] FC_END    ||
    if ps.EarnedBaton != 0 {                                                                                         // | || [C.1] FC_IFOK   ||
        card.BatonMask = 0x01                                                                                        // | || [C.1] FC_BATON  ||
    }                                                                                                                // | || [C.1] FC_ENDIF  ||
    return card                                                                                                      // | || [C.1] FC_RET    ||
}                                                                                                                    // | || [C.1] FN_FCE    ||
// ExecuteHostProcedure gates LiveHostTelemetry once (1x) via Block 4 A.5 Proof Sheet.                               // | || [C.1] DOC_EX    ||
// Returns verified LiveHostTelemetry on earned baton or ErrHostPrecondition [E-SUB-0801..0802].                     // | || [C.1] DOC_EX2   ||
func ExecuteHostProcedure(t *LiveHostTelemetry) (LiveHostTelemetry, error) {                                         // | || [C.1] FN_EX     ||
    ps := BuildHostProofSheet(t)                                                                                     // | || [C.1] EX_GATE   ||
    if ps.EarnedBaton == 0 {                                                                                         // | || [C.1] EX_OKCHK  ||
        return LiveHostTelemetry{}, ErrHostPrecondition                                                              // | || [C.1] EX_ERR    ||
    }                                                                                                                // | || [C.1] EX_END    ||
    if t == nil {                                                                                                    // | || [C.1] NIL_CHK   ||
        return LiveHostTelemetry{Platform: runtime.GOOS}, nil                                                        // | || [C.1] NIL_RET   ||
    }                                                                                                                // | || [C.1] NIL_END   ||
    return *t, nil                                                                                                   // | || [C.1] EX_OK     ||
}                                                                                                                    // | || [C.1] FN_EXE    ||
// IsHostReady reports whether substrate/host passes its 4-gate Proof Sheet (1x).                                    // | || [C.1] DOC_RDY   ||
func IsHostReady() bool {                                                                                            // | || [C.1] FN_RDY    ||
    return BuildHostProofSheet(nil).EarnedBaton != 0                                                                 // | || [C.1] RDY_RET   ||
}                                                                                                                    // | || [C.1] FN_RDYE   ||
// HostStatusLabel returns "READY" or "UNAVAILABLE" for lightweight startup diagnostics.                             // | || [C.1] DOC_STS   ||
func HostStatusLabel() string {                                                                                      // | || [C.1] FN_STS    ||
    if IsHostReady() {                                                                                               // | || [C.1] STS_CHK   ||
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
// || | - proceed  : +1:PROCEED   ( Verified passive sysfs telemetry matches calibrated JSON with zero drift )          | || [C.2] POS_1     ||
// || | - await    : 0:AWAIT      ( Nil or non-Linux standby degrades gracefully without spawning subprocesses )        | || [C.2] POS_2     ||
// || | - rollback : -1:ROLLBACK  ( Calibration drift across kdump, sysctls, DRM node, or Ollama caught cleanly )       | || [C.2] POS_3     ||
// || | - halt     : NULL:HALT    ( Broken host caliper or mock-sysroot preflight failure locks Layer-2 closed )        | || [C.2] POS_4     ||
// || | - rails    : Double-Rail Macro CPI- <-> Micro -SI + Triple-Rail Proof Card (proof_sheet_ref: Block 4 A.5)       | || [C.2] RAILS     ||
// ProjectHostRailLabel projects a HostFlightCard onto its Double-Rail posture label string.                         // | || [C.2] DOC_PRL   ||
// Maps MacroCPI <= 0 or MicroSI <= -2 -> "TRIP:HALT" [E-SUB-0802], -1 -> "THROW:ROLLBACK" [0801].                   // | || [C.2] DOC_PRL2  ||
func ProjectHostRailLabel(card HostFlightCard) string {                                                              // | || [C.2] FN_PRL    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HostStatusHalt) {                                                  // | || [C.2] PRL_H     ||
        return "TRIP:HALT"                                                                                           // | || [C.2] PRL_HR    ||
    }                                                                                                                // | || [C.2] PRL_HE    ||
    if card.MicroSI == int8(HostStatusRollback) {                                                                    // | || [C.2] PRL_R     ||
        return "THROW:ROLLBACK"                                                                                      // | || [C.2] PRL_RR    ||
    }                                                                                                                // | || [C.2] PRL_RE    ||
    if card.MicroSI == int8(HostStatusAwait) {                                                                       // | || [C.2] PRL_A     ||
        return "CLEAR:AWAIT"                                                                                         // | || [C.2] PRL_AR    ||
    }                                                                                                                // | || [C.2] PRL_AE    ||
    return "CLEAR:PROCEED"                                                                                         // ==| || [C.2] PRL_PR    ||
}                                                                                                                    // | || [C.2] FN_PRLE   ||
// ProjectHostTryte5 projects a HostFlightCard onto its Track 0 Tryte5 sentinel octet (243..249).                    // | || [C.2] DOC_PT5   ||
func ProjectHostTryte5(card HostFlightCard) uint8 {                                                                  // | || [C.2] FN_PT5    ||
    if card.MacroCPI <= 0 || card.MicroSI <= int8(HostStatusHalt) {                                                  // | || [C.2] PT5_H     ||
        return 243                                                                                                   // | || [C.2] PT5_HR    ||
    }                                                                                                                // | || [C.2] PT5_HE    ||
    if card.MicroSI == int8(HostStatusRollback) {                                                                    // | || [C.2] PT5_R     ||
        return 249                                                                                                   // | || [C.2] PT5_RR    ||
    }                                                                                                                // | || [C.2] PT5_RE    ||
    if card.MicroSI == int8(HostStatusAwait) {                                                                       // | || [C.2] PT5_A     ||
        return 245                                                                                                   // | || [C.2] PT5_AR    ||
    }                                                                                                                // | || [C.2] PT5_AE    ||
    return 246                                                                                                     // ==| || [C.2] PT5_PR    ||
}                                                                                                                    // | || [C.2] FN_PT5E   ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.2] END       ||
// || +---[ C.3: [RECORD] Canonical Module Seal & Proof Card Reference | Z=0 RECORD ]-----------------------------------+ || [C.3] RECORD    ||
// || | DOC: WHAT - Publishes `HostModuleID` matching Block 1 `@id` and `HostSealed` earned joint baton constant.       | || [C.3] DOC_WHAT  ||
// || | DOC: WHY  - Gives upper `substrate` modules an O(1) compile-time baton and unique telemetry identity string.    | || [C.3] DOC_WHY   ||
// || | DOC: HOW  - Reconciles Block 4 `A.5` (`VALID/SOUND`) with Block 1 `v0.2.0-dev` ahead of commit verification.    | || [C.3] DOC_HOW   ||
// || | ---[ C.3.1: Module Identity Constant & Earned Baton ([MIN/REQ]) ]---------------------------------------------- | || [C.3.1] SEAL_HD ||
// || | - - [ Group C.3.1.a: Authoritative Module ID & Sealed Baton ] - - - - - - - - - - - - - - - - - - - - - - - -   | || [GRP] C.3.1.a   ||
// HostModuleID publishes the dot-separated module identity matching Block 1 @id.                                    // | || [C.3] DOC_ID    ||
const HostModuleID string = "cog.agent.tools.cpi_si_cli.host"                                                        // | || [C.3] SEAL_ID   ||
// HostSealed is the earned compile-time joint baton certifying Block 1..5 closure (1).                              // | || [C.3] DOC_SLD   ||
const HostSealed uint32 = 1                                                                                        // ==| || [C.3] SEALED    ||
// || | proof_sheet_ref : Block 4 A.5 (VALID+SOUND) | coordinate : v0.2.0-dev | t4_state : +1:PROCEED                   | || [C.3] PROOF_REF ||
// || +-----------------------------------------------------------------------------------------------------------------+ || [C.3] END       ||
// || +---[ C.4: [COMMIT] Atomic Commit Gate & @closing_contract | Z=0 COMMIT ]-----------------------------------------+ || [C.4] COMMIT    ||
// || | DOC: WHAT - Enforces Commit Law via `CanCommitHost` / `CommitHost` and declares `@closing_contract`.            | || [C.4] DOC_WHAT  ||
// || | DOC: WHY  - Ensures passive host telemetry commits ONLY on verified `+1:PROCEED` or `0:AWAIT` with baton.       | || [C.4] DOC_WHY   ||
// || | DOC: HOW  - `CanCommitHost` checks POD pins in O(1); `CommitHost` returns `(HostFlightCard, error)`.            | || [C.4] DOC_HOW   ||
// || | ---[ C.4.1: Commit Law Predicate & Atomic Commit Gate ([STD]) ]------------------------------------------------ | || [C.4.1] CMT_FN  ||
// || | - - [ Group C.4.1.a: Pass-On / Rest Predicate & Atomic Commit Gate ] - - - - - - - - - - - - - - - - - - - - -  | || [GRP] C.4.1.a   ||
// CanCommitHost returns true strictly when card satisfies Commit Law invariants cleanly.                            // | || [C.4] DOC_CAN   ||
// Requires HostSealed == 1, BatonMask != 0, DarCode == 0, MacroCPI > 0 & MicroSI >= 0.                              // | || [C.4] DOC_CAN2  ||
func CanCommitHost(card HostFlightCard) bool {                                                                       // | || [C.4] FN_CAN    ||
    return HostSealed == 1 && HostModuleID != "" &&                                                                  // | || [C.4] CAN_SLD   ||
        card.BatonMask != 0 && card.DarCode == 0 &&                                                                  // | || [C.4] CAN_BTN   ||
        card.MacroCPI > 0 && card.MicroSI >= int8(HostStatusAwait) && card.Reserved == 0                           // ==| || [C.4] CAN_PAD   ||
}                                                                                                                    // | || [C.4] FN_CANE   ||
// CommitHost verifies CanCommitHost before returning the verified HostFlightCard cleanly.                           // | || [C.4] DOC_CMT   ||
// Returns ErrHostPrecondition [E-SUB-0801..0802] whenever Commit Law refuses downstream commit.                     // | || [C.4] DOC_CMT2  ||
func CommitHost(card HostFlightCard) (HostFlightCard, error) {                                                       // | || [C.4] FN_CMT    ||
    if !CanCommitHost(card) {                                                                                        // | || [C.4] CMT_CHK   ||
        return HostFlightCard{}, ErrHostPrecondition                                                                 // | || [C.4] CMT_ERR   ||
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
// ||   : For Everyday Builders: Confirms passive live host verification is ready before running `boot` or `host`.      : || [C.5] HUMAN     ||
// ||   : For Intermediate Developers: Pairs Double-Rail Macro/Micro reporting, Sandwich execution, `IsHostReady()`,    : || [C.5] INTERMED  ||
// ||   :   and 4-level Subsection->Group closing contracts at `+1:STANDARD` across `package substrate`.                : || [C.5] INTERMED+ ||
// ||   : For Senior Engineers & CPI-SI Agents: Zero-external-dep Go 1.26 Layer-2 closing port publishing               : || [C.5] ENGINE    ||
// ||   :   `HostModuleID`, `HostSealed`, `HostFlightCard` & derived ALGO-02 V2 3rd key cleanly.                        : || [C.5] ENGINE+   ||
// ||   : - witness_proceed  (+1:PROCEED)  : Calipers, preflight & triad gate clear; HostFlightCard commits live.       : || [C.5] WIT_P1    ||
// ||   : - witness_await    (0:AWAIT)     : Nil or non-Linux standby degrades cleanly at rest without subprocesses.    : || [C.5] WIT_0     ||
// ||   : - witness_rollback (-1:ROLLBACK) : Reverse walk Closing <-- Audit <-- Body catches live hardware drift.       : || [C.5] WIT_N1    ||
// ||   : - witness_halt     (NULL:HALT)   : Broken host caliper or failed PreflightHost locks Layer-2 closed.          : || [C.5] WIT_NULL  ||
// ||   : @scripture_third_key Jeremiah 21:10 (open:WEB) [C80.14[--00+]]                                                : || [C.5] THIRD_REF ||
// ||   :   "For I have set my face on this city for evil, and not for good, says Yahweh: it shall be given into        : || [C.5] THIRD_TXT ||
// ||   :   the hand of the king of Babylon, and he shall burn it with fire."                                           : || [C.5] THIRD_TX2 ||
// ||   + - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - - + || [C.5] FLOOR     ||
// +======================================================================================================================+===================+
