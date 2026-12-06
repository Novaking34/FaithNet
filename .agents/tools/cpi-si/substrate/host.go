// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/host.go
// @id            cog.agent.tools.cpi_si_cli.host
// @layer         Layer 2: Operational Tooling (Passive Live Host-Body Probe)
// @archetype     read_only_probe | passive_sysfs_calibration_diff
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Compare Calibrated Hardware SSOT Against Passive Live Sysfs
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | Passive /proc & /sysfs reads (no sudo)
// @scale         O(1) bounded file reads + thermal_zone glob scan
// @seams         in: substrate/types, substrate/paths, host/hardware_calibration.json
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Strictly read-only: zero writes, zero subprocesses, zero sudo.
//                3. Never invokes nvidia-smi (keeps dGPU RTD3 suspended).
//                4. Never opens /dev/dri/renderD* contents (os.Stat only).
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Separates static calibrated hardware expectations (`<>` in
//   `hardware_calibration.json`) from passive live host telemetry (`live_world`
//   across `/proc`, `/sys`, and systemd env drops) without waking suspended
//   GPUs or blocking on character device nodes.
//
//   ### For Architects, Operators & Non-Programmers:
//   Lets both `boot` and `cpi-si host` report how much RAM is genuinely free
//   right now, whether a pending `+512 MiB` `crashkernel` reclaim has landed
//   after an OS restart, and whether any sysctl or Ollama guard drifted —
//   without poking files or waking the GPU.
//
//   ### For Systems Programmers & Engine Architects:
//   Supports injectable `HostOptions.RootFS` so unit suites and Block 4
//   `PreflightHost` verify every probe & drift rule deterministically in
//   isolated tempdirs on Linux, macOS, and Windows.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Options & Passive Telemetry Contracts )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Passive Live Host-Body Verification
// Module:        cog.agent.tools.cpi_si_cli.host
// Mission:       Define calibrated-vs-live host telemetry and drift schemas.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Operational Logical Anchor & Default Node Identifiers
// -----------------------------------------------------------------------------

const (
	// ModuleIDHost is the logical identifier for substrate/host.
	ModuleIDHost = "cog.agent.tools.cpi_si_cli.host"

	// DefaultDGPUPCIDevice locates the passive RTD3 runtime status attribute.
	DefaultDGPUPCIDevice = "0000:01:00.0"
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Public Options, Drift Records & Live Telemetry Contracts
// -----------------------------------------------------------------------------

// HostOptions configures where passive live host probes read system nodes.
//
// ### For Architects, Operators & Non-Programmers:
// Defaults to the live Linux root filesystem cleanly; unit tests pass a fake
// temp directory so host checks run offline on any OS.
//
// ### For Systems Programmers & Engine Architects:
// Leave `RootFS` empty in production CLI invocations; `HostOptions{RootFS: dir}`
// enables fake sysfs/proc sandboxes cleanly.
type HostOptions struct {
	RootFS string
}

// HostDriftItem captures a concrete mismatch between calibrated JSON and live
// host reality.
//
// ### For Architects, Operators & Non-Programmers:
// Pinpoints which system floor or tune-up setting shifted so Operator tracks
// see the exact gap without needing manual guesswork.
//
// ### For Systems Programmers & Engine Architects:
// Appended deterministically in `ProbeLiveHost`.
type HostDriftItem struct {
	Field    string
	Expected string
	Observed string
	Note     string
}

// LiveHostTelemetry holds passive read-only host telemetry paired with drift.
//
// ### For Architects, Operators & Non-Programmers:
// Combines live free memory, kdump reclaim state, zram/HWP sysctls, passive
// dGPU sleep status, Quick Sync device presence, Ollama env, and CPU temp.
//
// ### For Systems Programmers & Engine Architects:
// Produced by `ProbeLiveHost` with zero subprocesses or GPU wake-ups.
type LiveHostTelemetry struct {
	Available         bool
	Platform          string
	MemTotalMB        int
	MemAvailableMB    int
	RAMReserveMB      int
	KexecCrashBytes   int64
	KexecCrashKnown   bool
	KdumpState        string
	HWPBoost          string
	VMPageCluster     string
	VMWatermarkBoost  string
	VMSwappiness      string
	DGPUPCIBusID      string
	DGPURuntimeStatus string
	VAAPIRenderNode   string
	VAAPIPresent      bool
	OllamaFlashAttn   string
	OllamaKVCacheType string
	PackageTempC      int
	PackageTempZone   string
	PackageTempKnown  bool
	Drifts            []HostDriftItem
}

type hostCalExpectDoc struct {
	Block2 struct {
		ActivePlatform    string `json:"active_platform"`
		NonHeadlessGuards struct {
			DesktopRAMReserveMB int `json:"desktop_ram_reserve_mb"`
		} `json:"non_headless_guards"`
	} `json:"block_2_opening"`
	Block3 struct {
		Platforms map[string]struct {
			Hardware struct {
				MemoryAndSwap struct {
					CrashkernelReservedCurrentMB *int `json:"crashkernel_reserved_mb_current_boot"`
				} `json:"memory_and_swap"`
				GPUs struct {
					DisplayIGPU struct {
						RenderNode string `json:"render_node"`
					} `json:"display_igpu"`
					ComputeDGPU struct {
						PCIBusID string `json:"pci_bus_id"`
					} `json:"compute_dgpu"`
				} `json:"gpus"`
				SystemGuards struct {
					VMSwappiness           *int   `json:"vm_swappiness"`
					VMPageCluster          *int   `json:"vm_page_cluster"`
					VMWatermarkBoostFactor *int   `json:"vm_watermark_boost_factor"`
					IntelHWPDynamicBoost   *int   `json:"intel_hwp_dynamic_boost"`
					KdumpCrashkernelState  string `json:"kdump_crashkernel_state"`
					OllamaFlashAttention   *int   `json:"ollama_flash_attention"`
					OllamaKVCacheType      string `json:"ollama_kv_cache_type"`
				} `json:"system_guards"`
			} `json:"hardware"`
		} `json:"platforms"`
	} `json:"block_3_body"`
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Passive Sysfs/Proc Collection, Drift Detection & Report Rendering )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Passive Live Host-Body Verification
// Module:        cog.agent.tools.cpi_si_cli.host
// Mission:       Probe live Linux reality passively and detect calibration drift.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Passive Probe & Calibration Drift Evaluator
// -----------------------------------------------------------------------------

// ProbeLiveHost reads calibrated JSON expectations and compares them against
// passive `/proc`, `/sys`, `/dev`, and systemd env state under opts.RootFS.
//
// ### For Architects, Operators & Non-Programmers:
// Checks live RAM headroom, kdump crashkernel state, zram/HWP sysctls, sleeping
// dGPU state, Intel VA-API render node, Ollama q8_0 config, and CPU temp.
//
// ### For Systems Programmers & Engine Architects:
// Returns `Available: false` gracefully when running outside Linux without an
// explicit mock `RootFS`, keeping cross-platform builds clean.
func ProbeLiveHost(agentsDir string, opts HostOptions) (LiveHostTelemetry, error) {
	var cal hostCalExpectDoc
	if err := readJSONFile(filepath.Join(agentsDir, "host", "hardware_calibration.json"), &cal); err != nil {
		return LiveHostTelemetry{}, fmt.Errorf("read host calibration: %w", err)
	}

	out := LiveHostTelemetry{
		Platform:     strings.TrimSpace(cal.Block2.ActivePlatform),
		RAMReserveMB: cal.Block2.NonHeadlessGuards.DesktopRAMReserveMB,
		KdumpState:   "unknown",
	}

	rootFS := strings.TrimSpace(opts.RootFS)
	if rootFS == "" {
		if runtime.GOOS != "linux" {
			return out, nil
		}
		rootFS = "/"
	}

	memTotal, memAvail, memOK := readMemInfoMB(rootJoin(rootFS, "/proc/meminfo"))
	if !memOK {
		return out, nil
	}
	out.Available = true
	out.MemTotalMB = memTotal
	out.MemAvailableMB = memAvail

	plat, hasPlat := cal.Block3.Platforms[out.Platform]
	pciBus := DefaultDGPUPCIDevice
	var renderNode string
	var guards = plat.Hardware.SystemGuards
	var expectedCrash *int
	if hasPlat {
		expectedCrash = plat.Hardware.MemoryAndSwap.CrashkernelReservedCurrentMB
		if b := strings.TrimSpace(plat.Hardware.GPUs.ComputeDGPU.PCIBusID); b != "" {
			pciBus = b
		}
		renderNode = strings.TrimSpace(plat.Hardware.GPUs.DisplayIGPU.RenderNode)
	}
	out.DGPUPCIBusID = pciBus
	out.VAAPIRenderNode = renderNode

	if rawCrash, ok := readTrimmedSysFile(rootJoin(rootFS, "/sys/kernel/kexec_crash_size")); ok {
		if n, err := strconv.ParseInt(rawCrash, 10, 64); err == nil {
			out.KexecCrashBytes = n
			out.KexecCrashKnown = true
			if n == 0 {
				out.KdumpState = "reclaimed(0MiB)"
			} else {
				mb := n / (1024 * 1024)
				if strings.Contains(guards.KdumpCrashkernelState, "disabled_armed") {
					out.KdumpState = fmt.Sprintf("%dMiB(pending)", mb)
				} else {
					out.KdumpState = fmt.Sprintf("%dMiB", mb)
				}
			}
		}
	}

	if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/sys/devices/system/cpu/intel_pstate/hwp_dynamic_boost")); ok {
		out.HWPBoost = v
	}
	if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/proc/sys/vm/page-cluster")); ok {
		out.VMPageCluster = v
	}
	if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/proc/sys/vm/watermark_boost_factor")); ok {
		out.VMWatermarkBoost = v
	}
	if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/proc/sys/vm/swappiness")); ok {
		out.VMSwappiness = v
	}
	if v, ok := readTrimmedSysFile(rootJoin(rootFS, "/sys/bus/pci/devices/"+pciBus+"/power/runtime_status")); ok {
		out.DGPURuntimeStatus = v
	}

	// Strictly os.Stat the device node path; never open/read DRM char device contents.
	if renderNode != "" {
		if st, err := os.Stat(rootJoin(rootFS, renderNode)); err == nil && !st.IsDir() {
			out.VAAPIPresent = true
		}
	}

	ollamaEnv := parseSystemdEnvFile(rootJoin(rootFS, "/etc/systemd/system/ollama.service.d/override.conf"))
	out.OllamaFlashAttn = ollamaEnv["OLLAMA_FLASH_ATTENTION"]
	out.OllamaKVCacheType = ollamaEnv["OLLAMA_KV_CACHE_TYPE"]

	if tempC, zone, ok := readPackageThermalC(rootJoin(rootFS, "/sys/class/thermal")); ok {
		out.PackageTempC = tempC
		out.PackageTempZone = zone
		out.PackageTempKnown = true
	}

	if out.RAMReserveMB > 0 && out.MemAvailableMB < out.RAMReserveMB {
		out.Drifts = append(out.Drifts, HostDriftItem{
			Field:    "low_ram_headroom",
			Expected: fmt.Sprintf(">=%d MiB", out.RAMReserveMB),
			Observed: fmt.Sprintf("%d MiB", out.MemAvailableMB),
			Note:     "Available RAM dropped below non-headless desktop reserve.",
		})
	}

	if hasPlat {
		if out.KexecCrashKnown && expectedCrash != nil {
			if out.KexecCrashBytes == 0 && *expectedCrash > 0 {
				out.Drifts = append(out.Drifts, HostDriftItem{
					Field:    "kdump_reclaim_landed",
					Expected: fmt.Sprintf("%d MiB reserved", *expectedCrash),
					Observed: "0 MiB (reclaimed)",
					Note:     "crashkernel reclaim landed after OS restart; calibration JSON can update to 0 MiB.",
				})
			} else if out.KexecCrashBytes > 0 && *expectedCrash == 0 {
				out.Drifts = append(out.Drifts, HostDriftItem{
					Field:    "kdump_crashkernel_re_enabled",
					Expected: "0 MiB",
					Observed: fmt.Sprintf("%d MiB", out.KexecCrashBytes/(1024*1024)),
					Note:     "Kernel reserved crashkernel memory again relative to calibrated 0 MiB.",
				})
			}
		}

		checkOptIntDrift(&out.Drifts, "intel_hwp_dynamic_boost", guards.IntelHWPDynamicBoost, out.HWPBoost, "Intel HWP dynamic boost shifted from calibration.")
		checkOptIntDrift(&out.Drifts, "vm_page_cluster", guards.VMPageCluster, out.VMPageCluster, "zram page-cluster sysctl differs from calibration.")
		checkOptIntDrift(&out.Drifts, "vm_watermark_boost_factor", guards.VMWatermarkBoostFactor, out.VMWatermarkBoost, "zram watermark_boost_factor differs from calibration.")
		checkOptIntDrift(&out.Drifts, "vm_swappiness", guards.VMSwappiness, out.VMSwappiness, "vm.swappiness differs from calibration.")
		checkOptIntDrift(&out.Drifts, "ollama_flash_attention", guards.OllamaFlashAttention, out.OllamaFlashAttn, "OLLAMA_FLASH_ATTENTION differs from calibration.")

		if wantKV := strings.TrimSpace(guards.OllamaKVCacheType); wantKV != "" && out.OllamaKVCacheType != "" && out.OllamaKVCacheType != wantKV {
			out.Drifts = append(out.Drifts, HostDriftItem{
				Field:    "ollama_kv_cache_type",
				Expected: wantKV,
				Observed: out.OllamaKVCacheType,
				Note:     "OLLAMA_KV_CACHE_TYPE differs from calibrated q8_0 floor.",
			})
		}
		if renderNode != "" && !out.VAAPIPresent {
			out.Drifts = append(out.Drifts, HostDriftItem{
				Field:    "vaapi_render_node",
				Expected: renderNode,
				Observed: "missing",
				Note:     "Expected Intel Quick Sync render node not found under /dev/dri.",
			})
		}
	}

	return out, nil
}

// FormatLiveBodyLine renders a single compact live-telemetry pulse for `boot`.
//
// ### For Architects, Operators & Non-Programmers:
// Packs live available RAM, kdump state, passive dGPU power status, package
// temp, and drift count into one scannable line under the `< 2 KB` ceiling.
//
// ### For Systems Programmers & Engine Architects:
// Emits empty string if `t.Available` is false so unsupported OS sandboxes stay
// clean.
func FormatLiveBodyLine(t LiveHostTelemetry) string {
	if !t.Available {
		return ""
	}
	var parts []string
	if t.RAMReserveMB > 0 {
		parts = append(parts, fmt.Sprintf("avail=%dMiB/res=%dMiB", t.MemAvailableMB, t.RAMReserveMB))
	} else {
		parts = append(parts, fmt.Sprintf("avail=%dMiB", t.MemAvailableMB))
	}
	parts = append(parts, "kdump="+t.KdumpState)
	if t.DGPURuntimeStatus != "" {
		parts = append(parts, "gpu="+t.DGPURuntimeStatus)
	}
	if t.PackageTempKnown {
		parts = append(parts, fmt.Sprintf("pkg=%dC", t.PackageTempC))
	}
	if len(t.Drifts) > 0 {
		parts = append(parts, fmt.Sprintf("drift=%d -> run 'cpi-si host'", len(t.Drifts)))
	} else {
		parts = append(parts, "drift=0")
	}
	return strings.Join(parts, " | ")
}

// RunHost renders a complete read-only calibrated-vs-live host diagnostic report.
//
// ### For Architects, Operators & Non-Programmers:
// Prints live memory, kdump status, kernel tune-ups, sleeping dGPU status,
// VA-API readiness, Ollama env overrides, CPU temp, and exact drift items.
//
// ### For Systems Programmers & Engine Architects:
// Never writes to `/etc/` or `.agents/` and keeps dGPU in RTD3 suspended state.
func RunHost(agentsDir string, opts HostOptions, w io.Writer) error {
	t, err := ProbeLiveHost(agentsDir, opts)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "=== CPI-SI LIVE HOST-BODY PROBE (PASSIVE / READ-ONLY) ==="); err != nil {
		return err
	}
	if !t.Available {
		_, err := fmt.Fprintf(w, "STATUS:      unavailable (platform=%s)\n", t.Platform)
		return err
	}
	gpuLine := valueOrDash(t.DGPURuntimeStatus) + " (" + t.DGPUPCIBusID + ", passive)"
	tempLine := "unknown"
	if t.PackageTempKnown {
		tempLine = fmt.Sprintf("%d C (%s)", t.PackageTempC, t.PackageTempZone)
	}
	_, err = fmt.Fprintf(
		w,
		"PLATFORM:    %s\nRAM_LIVE:    total=%d MiB | available=%d MiB | reserve=%d MiB\nKDUMP:       %s\nSYSCTLS:     hwp_dynamic_boost=%s | page-cluster=%s | watermark_boost_factor=%s | swappiness=%s\nGPU_RTD3:    %s\nVAAPI_NODE:  %s (present=%v)\nOLLAMA_ENV:  flash_attn=%s | kv_cache=%s\nPKG_THERM:   %s\nDRIFT_COUNT: %d\n",
		t.Platform,
		t.MemTotalMB,
		t.MemAvailableMB,
		t.RAMReserveMB,
		t.KdumpState,
		valueOrDash(t.HWPBoost),
		valueOrDash(t.VMPageCluster),
		valueOrDash(t.VMWatermarkBoost),
		valueOrDash(t.VMSwappiness),
		gpuLine,
		valueOrDash(t.VAAPIRenderNode),
		t.VAAPIPresent,
		valueOrDash(t.OllamaFlashAttn),
		valueOrDash(t.OllamaKVCacheType),
		tempLine,
		len(t.Drifts),
	)
	if err != nil {
		return err
	}
	for _, d := range t.Drifts {
		if _, err := fmt.Fprintf(w, "  DRIFT [%s] expected=%q observed=%q (%s)\n", d.Field, d.Expected, d.Observed, d.Note); err != nil {
			return err
		}
	}
	return nil
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Bounded Sysfs/Proc Parsing Helpers (Zero Subprocesses)
// -----------------------------------------------------------------------------

func checkOptIntDrift(drifts *[]HostDriftItem, field string, expected *int, observed string, note string) {
	if expected == nil || strings.TrimSpace(observed) == "" {
		return
	}
	want := strconv.Itoa(*expected)
	if observed != want {
		*drifts = append(*drifts, HostDriftItem{
			Field:    field,
			Expected: want,
			Observed: observed,
			Note:     note,
		})
	}
}

func valueOrDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func rootJoin(rootFS, absSlash string) string {
	clean := strings.TrimPrefix(strings.ReplaceAll(absSlash, "\\", "/"), "/")
	return filepath.Join(rootFS, filepath.FromSlash(clean))
}

func readTrimmedSysFile(path string) (string, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(raw)), true
}

func readMemInfoMB(path string) (totalMB, availMB int, ok bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, false
	}
	lines := strings.Split(string(raw), "\n")
	var gotTotal, gotAvail bool
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[0] {
		case "MemTotal:":
			if kb, err := strconv.Atoi(fields[1]); err == nil {
				totalMB = kb / 1024
				gotTotal = true
			}
		case "MemAvailable:":
			if kb, err := strconv.Atoi(fields[1]); err == nil {
				availMB = kb / 1024
				gotAvail = true
			}
		}
	}
	return totalMB, availMB, gotTotal && gotAvail
}

func parseSystemdEnvFile(path string) map[string]string {
	out := make(map[string]string)
	raw, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(line)
		if !strings.HasPrefix(trim, "Environment=") {
			continue
		}
		kv := strings.TrimSpace(strings.TrimPrefix(trim, "Environment="))
		kv = strings.Trim(kv, `"'`)
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		out[strings.TrimSpace(kv[:idx])] = strings.TrimSpace(kv[idx+1:])
	}
	return out
}

func readPackageThermalC(thermalDir string) (int, string, bool) {
	zones, err := filepath.Glob(filepath.Join(thermalDir, "thermal_zone*"))
	if err != nil || len(zones) == 0 {
		return 0, "", false
	}
	sort.Strings(zones)
	for _, wantType := range []string{"x86_pkg_temp", "TCPU"} {
		for _, z := range zones {
			tp, ok := readTrimmedSysFile(filepath.Join(z, "type"))
			if !ok || tp != wantType {
				continue
			}
			val, ok := readTrimmedSysFile(filepath.Join(z, "temp"))
			if !ok {
				continue
			}
			milli, err := strconv.Atoi(val)
			if err == nil {
				return milli / 1000, wantType, true
			}
		}
	}
	return 0, "", false
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Passive Live Host-Body Verification
// Module:        cog.agent.tools.cpi_si_cli.host
// Mission:       4-section self-audit proving zero-drift pass & drift detection.
// =============================================================================

// PreflightHost executes a 4-section pre-flight self-audit for substrate/host.
//
// @triggers tests/unit/substrate/host_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Builds an isolated fake `/proc` + `/sys` tree to prove clean calibration
// passes with zero drift and shifted RAM, kdump, or Ollama config gets caught.
//
// ### For Systems Programmers & Engine Architects:
// Uses `HostOptions{RootFS: sysRoot}` inside `os.MkdirTemp` — never touches
// the real host or probes `/dev/dri/renderD*` bytes.
func PreflightHost() CheckResult {
	const check = "host_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-host-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDHost, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	agents := filepath.Join(tmp, "agents")
	rootFS := filepath.Join(tmp, "sysroot")
	writeF := func(p, body string) {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(body), 0o644)
	}
	writeF(filepath.Join(agents, "host", "hardware_calibration.json"), `{
  "block_2_opening":{"active_platform":"linux","non_headless_guards":{"desktop_ram_reserve_mb":3072}},
  "block_3_body":{"platforms":{"linux":{"hardware":{
    "memory_and_swap":{"crashkernel_reserved_mb_current_boot":512},
    "gpus":{"display_igpu":{"render_node":"/dev/dri/renderD129"},"compute_dgpu":{"pci_bus_id":"0000:01:00.0"}},
    "system_guards":{"vm_swappiness":15,"vm_page_cluster":0,"vm_watermark_boost_factor":0,"intel_hwp_dynamic_boost":1,"kdump_crashkernel_state":"disabled_armed_next_restart_reclaims_512mb","ollama_flash_attention":1,"ollama_kv_cache_type":"q8_0"}
  }}}}
}`)
	writeF(rootJoin(rootFS, "/proc/meminfo"), "MemTotal:       15524076 kB\nMemAvailable:   10444800 kB\n")
	writeF(rootJoin(rootFS, "/sys/kernel/kexec_crash_size"), "536870912\n")
	writeF(rootJoin(rootFS, "/sys/devices/system/cpu/intel_pstate/hwp_dynamic_boost"), "1\n")
	writeF(rootJoin(rootFS, "/proc/sys/vm/page-cluster"), "0\n")
	writeF(rootJoin(rootFS, "/proc/sys/vm/watermark_boost_factor"), "0\n")
	writeF(rootJoin(rootFS, "/proc/sys/vm/swappiness"), "15\n")
	writeF(rootJoin(rootFS, "/sys/bus/pci/devices/0000:01:00.0/power/runtime_status"), "suspended\n")
	writeF(rootJoin(rootFS, "/dev/dri/renderD129"), "")
	writeF(rootJoin(rootFS, "/etc/systemd/system/ollama.service.d/override.conf"), "[Service]\nEnvironment=\"OLLAMA_FLASH_ATTENTION=1\"\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=q8_0\"\n")
	writeF(rootJoin(rootFS, "/sys/class/thermal/thermal_zone0/type"), "x86_pkg_temp\n")
	writeF(rootJoin(rootFS, "/sys/class/thermal/thermal_zone0/temp"), "64000\n")

	// Micro Check 1 (Always Pass): Matched sandbox reports 0 drift.
	tel, err := ProbeLiveHost(agents, HostOptions{RootFS: rootFS})
	if err != nil || !tel.Available || len(tel.Drifts) != 0 {
		return CheckFail(SeverityCritical, ModuleIDHost, check, fmt.Sprintf("Sec 1 expected clean passive probe, got err=%v tel=%+v", err, tel))
	}

	// Micro Check 2 (Never Fail): Injected kdump=0 reclaim & kv=f16 drift caught.
	writeF(rootJoin(rootFS, "/sys/kernel/kexec_crash_size"), "0\n")
	writeF(rootJoin(rootFS, "/etc/systemd/system/ollama.service.d/override.conf"), "[Service]\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=f16\"\n")
	drifted, err := ProbeLiveHost(agents, HostOptions{RootFS: rootFS})
	if err != nil || len(drifted.Drifts) < 2 {
		return CheckFail(SeverityCritical, ModuleIDHost, check, fmt.Sprintf("Sec 2 expected >=2 drift detections, got %+v (err=%v)", drifted.Drifts, err))
	}

	// Micro Check 3 (Invariants & Limits): Missing RootFS degrades cleanly.
	unavail, err := ProbeLiveHost(agents, HostOptions{RootFS: filepath.Join(tmp, "absent")})
	if err != nil || unavail.Available {
		return CheckFail(SeverityCritical, ModuleIDHost, check, fmt.Sprintf("Sec 3 missing rootfs expected Available=false, got err=%v avail=%v", err, unavail.Available))
	}

	// Micro Check 4 (Emergence): Compact live pulse stays strictly < 160 bytes.
	line := FormatLiveBodyLine(tel)
	if line == "" || len(line) >= 160 {
		return CheckFail(SeverityCritical, ModuleIDHost, check, fmt.Sprintf("Sec 4 live body line out of bounds (%dB): %q", len(line), line))
	}

	return CheckPass(ModuleIDHost, check, "Passive live host probe & calibration drift detector passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Passive Live Host-Body Verification
// Module:        cog.agent.tools.cpi_si_cli.host
// Mission:       Expose synchronous readiness predicate for substrate/host.
// =============================================================================

// IsHostReady reports whether substrate/host passes its 4-gate preflight.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms passive live host verification is ready before running `boot`/`host`.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightHost().IsPass()`.
func IsHostReady() bool {
	return PreflightHost().IsPass()
}

// End of substrate/host.go
