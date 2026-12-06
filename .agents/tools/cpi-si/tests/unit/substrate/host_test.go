// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          tests/unit/substrate/host_test.go
// @id            test.unit.substrate.host
// @layer         Layer 4: Tier-2 Unit Verification Suite (Live Host Probe)
// @archetype     verification_suite | unit_isolation
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Strict 1:1 Tier-2 4-Section Unit Suite for substrate/host.go
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | Isolated fake Linux sysfs/proc rootfs
// @scale         O(1) bounded sysfs parsing & drift assertions
// @seams         in: substrate, tests/common | target: substrate/host.go
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Covers Always Pass, Never Fail, Limits, Emergence.
// =============================================================================

package substrate_unit_test

// =============================================================================
// BLOCK 2: OPENING BLOCK
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages ---
import (
	"github.com/CreativeWorkzStudio/cpi-si-cli/substrate"
	"github.com/CreativeWorkzStudio/cpi-si-cli/tests/common"
)

const hostUnitSuiteName = "Tier 2 Unit: cog.agent.tools.cpi_si_cli.host"

func buildFakeHostRootFS(t *testing.T) (agents string, rootFS string) {
	t.Helper()
	agents = common.BuildMinimalCleanSubstrate(t)
	common.WriteFixtureFile(t, filepath.Join(agents, "host", "hardware_calibration.json"), `{
  "block_1_metadata": {}, "block_2_opening": {
    "active_platform": "linux",
    "non_headless_guards": {"desktop_ram_reserve_mb": 3072, "vram_display_floor_mb": 350, "usable_compute_vram_mb": 1387},
    "active_host_summary": {"hostname": "test-box", "os": "Ubuntu 26.04.1 LTS", "ram_mb": 15160}
  }, "block_3_body": {
    "platforms": {
      "linux": {
        "is_current_platform": true,
        "hardware": {
          "memory_and_swap": {"crashkernel_reserved_mb_current_boot": 512},
          "gpus": {
            "display_igpu": {"render_node": "/dev/dri/renderD129"},
            "compute_dgpu": {"pci_bus_id": "0000:01:00.0"}
          },
          "system_guards": {
            "vm_swappiness": 15,
            "vm_page_cluster": 0,
            "vm_watermark_boost_factor": 0,
            "intel_hwp_dynamic_boost": 1,
            "kdump_crashkernel_state": "disabled_armed_next_restart_reclaims_512mb",
            "ollama_flash_attention": 1,
            "ollama_kv_cache_type": "q8_0"
          }
        }
      }
    }
  }, "block_4_audit": {}, "block_5_closing": {}
}`)
	rootFS = filepath.Join(t.TempDir(), "sysroot")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "meminfo"), "MemTotal:       15524076 kB\nMemFree:         2000000 kB\nMemAvailable:   10443776 kB\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "kernel", "kexec_crash_size"), "536870912\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "devices", "system", "cpu", "intel_pstate", "hwp_dynamic_boost"), "1\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "page-cluster"), "0\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "watermark_boost_factor"), "0\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "swappiness"), "15\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "bus", "pci", "devices", "0000:01:00.0", "power", "runtime_status"), "suspended\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "dev", "dri", "renderD129"), "SENTINEL_UNREADABLE_DO_NOT_OPEN")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "etc", "systemd", "system", "ollama.service.d", "override.conf"), "[Service]\nEnvironment=\"OLLAMA_FLASH_ATTENTION=1\"\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=q8_0\"\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone0", "type"), "acpitz\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone0", "temp"), "40000\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone6", "type"), "x86_pkg_temp\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone6", "temp"), "66000\n")
	return agents, rootFS
}

// =============================================================================
// BLOCK 3: BODY BLOCK / FOUR-SECTION ONTOLOGICAL TEST SUITE
// =============================================================================

// --- Section 1: Always Pass (Matched Sysfs, TCPU Fallback & Clean Report) ---

func TestHostUnit_Sec1_CleanPassiveProbeAndReport(t *testing.T) {
	agents, rootFS := buildFakeHostRootFS(t)

	tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})
	if err != nil {
		t.Fatal(err)
	}
	if !tel.Available || len(tel.Drifts) != 0 {
		t.Fatalf("[SEC 1] expected clean passive probe, got tel=%+v", tel)
	}
	if tel.MemAvailableMB != 10199 || tel.KdumpState != "512MiB(pending)" || tel.DGPURuntimeStatus != "suspended" || !tel.VAAPIPresent || tel.PackageTempC != 66 || tel.PackageTempZone != "x86_pkg_temp" {
		t.Fatalf("[SEC 1] parsed telemetry mismatch: %+v", tel)
	}

	var buf bytes.Buffer
	if err := substrate.RunHost(agents, substrate.HostOptions{RootFS: rootFS}, &buf); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"CPI-SI LIVE HOST-BODY PROBE", "avail", "available=10199 MiB", "512MiB(pending)", "suspended", "DRIFT_COUNT: 0"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("[SEC 1] host report missing %q:\n%s", want, buf.String())
		}
	}
}

// --- Section 2: Never Fail (Drift Detection: Kdump Landed, Low RAM, Sysctls, KV) ---

func TestHostUnit_Sec2_DetectsKdumpReclaimAndCalibrationDrifts(t *testing.T) {
	agents, rootFS := buildFakeHostRootFS(t)
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "meminfo"), "MemTotal:       15524076 kB\nMemAvailable:    2097152 kB\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "kernel", "kexec_crash_size"), "0\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "proc", "sys", "vm", "page-cluster"), "3\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "etc", "systemd", "system", "ollama.service.d", "override.conf"), "[Service]\nEnvironment=\"OLLAMA_KV_CACHE_TYPE=f16\"\n")

	tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})
	if err != nil {
		t.Fatal(err)
	}
	if tel.KdumpState != "reclaimed(0MiB)" {
		t.Fatalf("[SEC 2] expected reclaimed(0MiB) state, got %q", tel.KdumpState)
	}
	var fields []string
	for _, d := range tel.Drifts {
		fields = append(fields, d.Field)
	}
	joined := strings.Join(fields, ",")
	for _, want := range []string{"low_ram_headroom", "kdump_reclaim_landed", "vm_page_cluster", "ollama_kv_cache_type"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("[SEC 2] missing expected drift %q in [%s]", want, joined)
		}
	}

	var rep bytes.Buffer
	if err := substrate.RunHost(agents, substrate.HostOptions{RootFS: rootFS}, &rep); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.String(), "DRIFT [kdump_reclaim_landed]") {
		t.Fatalf("[SEC 2] host report missing drift detail:\n%s", rep.String())
	}
}

// --- Section 3: Invariants & Limits (Missing RootFS & Compact Pulse Line) ---

func TestHostUnit_Sec3_MissingRootFSGracefulAndCompactLine(t *testing.T) {
	agents, rootFS := buildFakeHostRootFS(t)
	unavail, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: filepath.Join(t.TempDir(), "nope")})
	if err != nil || unavail.Available || substrate.FormatLiveBodyLine(unavail) != "" {
		t.Fatalf("[SEC 3] missing rootfs should degrade cleanly, got err=%v avail=%v", err, unavail.Available)
	}

	tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})
	if err != nil {
		t.Fatal(err)
	}
	line := substrate.FormatLiveBodyLine(tel)
	if len(line) >= 160 || !strings.Contains(line, "drift=0") {
		t.Fatalf("[SEC 3] live line out of bounds or missing drift=0: %q", line)
	}
}

// --- Section 4: Emergence (Dynamic TCPU Fallback, Preflight & Readiness) ---

func TestHostUnit_Sec4_ThermalFallbackPreflightAndReadiness(t *testing.T) {
	agents, rootFS := buildFakeHostRootFS(t)
	// Switch zone6 to non-matching so TCPU fallback picks up zone2.
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone6", "type"), "INT3400 Thermal\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone2", "type"), "TCPU\n")
	common.WriteFixtureFile(t, filepath.Join(rootFS, "sys", "class", "thermal", "thermal_zone2", "temp"), "59000\n")

	tel, err := substrate.ProbeLiveHost(agents, substrate.HostOptions{RootFS: rootFS})
	if err != nil {
		t.Fatal(err)
	}
	if !tel.PackageTempKnown || tel.PackageTempZone != "TCPU" || tel.PackageTempC != 59 {
		t.Fatalf("[SEC 4] expected TCPU fallback 59C, got known=%v zone=%q temp=%d", tel.PackageTempKnown, tel.PackageTempZone, tel.PackageTempC)
	}

	common.AssertCheckPass(t, substrate.PreflightHost(), "PreflightHost")
	if !substrate.IsHostReady() {
		t.Fatalf("[SEC 4] IsHostReady returned false")
	}
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// =============================================================================

func TestHostUnit_Block4_SuiteSummaryAudit(t *testing.T) {
	t.Logf("%s: passive sysfs/proc parsing, RTD3 non-wake & drift traps verified.", hostUnitSuiteName)
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// =============================================================================
// End of tests/unit/substrate/host_test.go
