// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/paths.go
// @id            cog.agent.tools.cpi_si_cli.paths
// @layer         Layer 1: Portable Substrate Root Resolution & FS Predicates
// @archetype     portable_discovery | substrate_root_resolver
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Resolve Active .agents/ Substrate Across Any of 6 Mirror Roots
// @maturity      Rev 5 Operational Baseline | Wave A Tools Alignment
// @chassis       zero-external-deps | Pure Go stdlib os/path/filepath/strings
// @scale         O(depth) bounded parent directory walk
// @seams         in: substrate/types | exports: ResolveAgentsDir, FileExists,
//                DirExists, ExpandHome
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Distinguish .agents/README.md from repo root README.md.
//                3. Read-only inspection only; never mutates the filesystem.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Discovers which `.agents/` Portable Cognitive BIOS mount is active from
//   explicit CLI flags, `CPI_SI_AGENTS_DIR`, or current working directory
//   hierarchy across any of the 6 Big House mirror mounts.
//
//   ### For Architects, Operators & Non-Programmers:
//   Lets you run `cpi-si` from any subfolder in OmniCode, FaithNet,
//   Tenebris-and-Lux, or `~/.gemini/` without manually typing the full
//   `.agents`
//   path every time.
//
//   ### For Systems Programmers & Engine Architects:
//   Implements strict BIOS signature checks (`README.md` + `host/`|`skills/`|
//   `identity/`) so an ordinary repository root `README.md` never causes a
//   false positive match.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Precedence Constants & Environment Key Registry )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 1: Portable Root Resolution
// Module:        cog.agent.tools.cpi_si_cli.paths
// Mission:       Locate the active .agents/ substrate cleanly on any OS.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package types) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Environment Keys & Canonical Sentinels
// -----------------------------------------------------------------------------

const (
	// EnvAgentsDir overrides automatic parent-walk .agents/ discovery.
	EnvAgentsDir = "CPI_SI_AGENTS_DIR"

	// StagedAgentsChild names the clean-room child directory inspected when a
	// monorepo root parks its legacy .agents/ mount (e.g. ![.agents]).
	StagedAgentsChild = "omnicode"

	// ParkedAgentsMarker names the parked legacy directory sentinel at repo root.
	ParkedAgentsMarker = "![.agents]"

	// DefaultRuntimeSkillsDir locates the active user skill mirror on disk.
	DefaultRuntimeSkillsDir = "~/.gemini/config/skills"

	// ModuleIDPaths is the logical identifier for substrate/paths.
	ModuleIDPaths = "cog.agent.tools.cpi_si_cli.paths"
)

// AgentsResolution records both the resolved `.agents/` path and how it was
// discovered across direct, staged, env, explicit, or parent-walk roots.
//
// ### For Architects, Operators & Non-Programmers:
// Lets boot telemetry state honestly whether `.agents/` came from a live repo
// root or a staged child folder beside parked `![.agents]`.
//
// ### For Systems Programmers & Engine Architects:
// Returned by `ResolveAgentsWithMeta` without mutating or probing parent
// mirrors unnecessarily.
type AgentsResolution struct {
	Path       string
	Mode       string
	ParkedRoot bool
}

// RuntimeSkillDrift captures read-only parity between workspace `.agents/`
// skills and an active runtime skills mount (such as `~/.gemini/config/skills`).
//
// ### For Architects, Operators & Non-Programmers:
// Surfaces when staged skill edits exist inside the repo while the live Turn-1
// runtime mirror still holds an older copy awaiting Operator sync.
//
// ### For Systems Programmers & Engine Architects:
// Performs sorted SHA-256 comparison of `skills/*/SKILL.md` strictly read-only.
type RuntimeSkillDrift struct {
	RuntimeDir    string
	RuntimeExists bool
	Checked       int
	DriftedSkills []string
	MissingSkills []string
}

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Pure O(1) Filesystem Predicates
// -----------------------------------------------------------------------------

// FileExists reports whether path exists on disk and is a regular file.
//
// ### For Architects, Operators & Non-Programmers:
// Safe file presence test returning false for missing paths or folders.
//
// ### For Systems Programmers & Engine Architects:
// Wraps `os.Stat` with `!st.IsDir()` guard cleanly.
func FileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

// DirExists reports whether path exists on disk and is a directory.
//
// ### For Architects, Operators & Non-Programmers:
// Safe directory presence test returning false for regular files.
//
// ### For Systems Programmers & Engine Architects:
// Wraps `os.Stat` with `st.IsDir()` guard cleanly.
func DirExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Substrate Root Discovery & Cross-Platform Path Expansion )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 1: Portable Root Resolution
// Module:        cog.agent.tools.cpi_si_cli.paths
// Mission:       Resolve active .agents/ root and home-relative paths safely.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: .agents/ Root Resolution Precedence Chain
// -----------------------------------------------------------------------------

// ResolveAgentsDir finds the portable `.agents/` root directory cleanly.
//
// Precedence order:
//  1. Explicit CLI flag (`explicit`, `<explicit>/.agents`, or staged child).
//  2. `CPI_SI_AGENTS_DIR` environment variable.
//  3. Upward walk from `os.Getwd()` inspecting `<dir>/.agents` or `<dir>`,
//     plus clean-room staged `<dir>/omnicode/.agents` (or parked-root child).
//
// ### For Architects, Operators & Non-Programmers:
// Automatically locates your `.agents/` Cognitive BIOS whether you call the CLI
// from the monorepo root (with staged `omnicode/.agents/`), a repo root, a deep
// source folder, or inside `~/.gemini/`.
//
// ### For Systems Programmers & Engine Architects:
// Delegates directly to `ResolveAgentsWithMeta` so discovery logic and structural
// `IsAgentsRoot` checks live in one shared code path.
func ResolveAgentsDir(explicit string) (string, error) {
	res, err := ResolveAgentsWithMeta(explicit)
	if err != nil {
		return "", err
	}
	return res.Path, nil
}

// ResolveAgentsWithMeta discovers `.agents/` alongside discovery provenance.
//
// ### For Architects, Operators & Non-Programmers:
// Returns both where the BIOS lives and whether it was found through a staged
// monorepo layout (with parked `![.agents]`), parent walk, or explicit flag.
//
// ### For Systems Programmers & Engine Architects:
// Checks `<dir>/.agents` before `<dir>/omnicode/.agents`, and when `![.agents]`
// sits at `<dir>` also inspects direct sorted subdirectories for staged BIOS.
func ResolveAgentsWithMeta(explicit string) (AgentsResolution, error) {
	if trimmed := strings.TrimSpace(explicit); trimmed != "" {
		abs, err := filepath.Abs(trimmed)
		if err != nil {
			return AgentsResolution{}, fmt.Errorf("resolve explicit agents dir: %w", err)
		}
		if IsAgentsRoot(abs) {
			return AgentsResolution{Path: abs, Mode: "explicit"}, nil
		}
		if res, ok := resolveAgentsInDirWithMeta(abs, 0); ok {
			if res.Mode != "staged" {
				res.Mode = "explicit"
			}
			return res, nil
		}
		return AgentsResolution{}, fmt.Errorf("%q does not look like a .agents substrate root", abs)
	}

	if envDir := strings.TrimSpace(os.Getenv(EnvAgentsDir)); envDir != "" {
		abs, err := filepath.Abs(envDir)
		if err == nil && IsAgentsRoot(abs) {
			return AgentsResolution{Path: abs, Mode: "env"}, nil
		}
	}

	cwd, err := os.Getwd()
	if err != nil {
		return AgentsResolution{}, fmt.Errorf("determine working directory: %w", err)
	}

	cur := cwd
	depth := 0
	for {
		if filepath.Base(cur) == ".agents" && IsAgentsRoot(cur) {
			mode := "direct"
			if depth > 0 {
				mode = "parent"
			}
			return AgentsResolution{Path: cur, Mode: mode}, nil
		}
		if res, ok := resolveAgentsInDirWithMeta(cur, depth); ok {
			return res, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
		depth++
	}

	return AgentsResolution{}, fmt.Errorf("could not locate .agents substrate starting from %s", cwd)
}

func resolveAgentsInDirWithMeta(dir string, depth int) (AgentsResolution, bool) {
	direct := filepath.Join(dir, ".agents")
	if IsAgentsRoot(direct) {
		mode := "direct"
		if depth > 0 {
			mode = "parent"
		}
		return AgentsResolution{Path: direct, Mode: mode}, true
	}

	parked := DirExists(filepath.Join(dir, ParkedAgentsMarker))
	staged := filepath.Join(dir, StagedAgentsChild, ".agents")
	if IsAgentsRoot(staged) {
		return AgentsResolution{
			Path:       staged,
			Mode:       "staged",
			ParkedRoot: parked,
		}, true
	}

	if parked {
		entries, err := os.ReadDir(dir)
		if err == nil {
			sort.Slice(entries, func(i, j int) bool {
				return entries[i].Name() < entries[j].Name()
			})
			for _, entry := range entries {
				name := entry.Name()
				if !entry.IsDir() || name == StagedAgentsChild || name == ParkedAgentsMarker || strings.HasPrefix(name, ".") {
					continue
				}
				candidate := filepath.Join(dir, name, ".agents")
				if IsAgentsRoot(candidate) {
					return AgentsResolution{
						Path:       candidate,
						Mode:       "staged",
						ParkedRoot: true,
					}, true
				}
			}
		}
	}

	return AgentsResolution{}, false
}

// CheckRuntimeSkillsDrift compares `skills/*/SKILL.md` under agentsDir against
// runtimeSkillsDir read-only using SHA-256 hashes.
//
// ### For Architects, Operators & Non-Programmers:
// Checks whether your staged workspace skills differ from what Turn-1 runtime
// loads (for example `~/.gemini/config/skills`), without touching runtime files.
//
// ### For Systems Programmers & Engine Architects:
// Empty `runtimeSkillsDir` returns a zero struct (no host leakage in unit tests);
// non-existent runtime dirs report `RuntimeExists: false`.
func CheckRuntimeSkillsDrift(agentsDir, runtimeSkillsDir string) RuntimeSkillDrift {
	trimmed := strings.TrimSpace(runtimeSkillsDir)
	if trimmed == "" {
		return RuntimeSkillDrift{}
	}
	rtDir := ExpandHome(trimmed)
	drift := RuntimeSkillDrift{RuntimeDir: rtDir}
	if !DirExists(rtDir) {
		return drift
	}
	drift.RuntimeExists = true

	skillsRoot := filepath.Join(agentsDir, "skills")
	entries, err := os.ReadDir(skillsRoot)
	if err != nil {
		return drift
	}
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		stagedPath := filepath.Join(skillsRoot, entry.Name(), "SKILL.md")
		if !FileExists(stagedPath) {
			continue
		}
		drift.Checked++
		stagedHash, err := sha256FileHex(stagedPath)
		if err != nil {
			continue
		}
		rtPath := filepath.Join(rtDir, entry.Name(), "SKILL.md")
		if !FileExists(rtPath) {
			drift.MissingSkills = append(drift.MissingSkills, entry.Name())
			continue
		}
		rtHash, err := sha256FileHex(rtPath)
		if err != nil || rtHash != stagedHash {
			drift.DriftedSkills = append(drift.DriftedSkills, entry.Name())
		}
	}
	sort.Strings(drift.DriftedSkills)
	sort.Strings(drift.MissingSkills)
	return drift
}

func sha256FileHex(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// IsAgentsRoot reports whether dir satisfies the structural `.agents/` marker.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms a folder really holds an OmniCode `.agents/` substrate rather than
// just any folder containing a `README.md`.
//
// ### For Systems Programmers & Engine Architects:
// Requires `README.md` plus at least one signature directory (`host`,
// `skills`, or `identity`).
func IsAgentsRoot(dir string) bool {
	if !FileExists(filepath.Join(dir, "README.md")) {
		return false
	}
	return DirExists(filepath.Join(dir, "host")) ||
		DirExists(filepath.Join(dir, "skills")) ||
		DirExists(filepath.Join(dir, "identity"))
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Cross-Platform Home Prefix Expansion
// -----------------------------------------------------------------------------

// ExpandHome resolves a leading `~` segment to the user's home directory.
//
// ### For Architects, Operators & Non-Programmers:
// Allows defaults like `~/.gemini/antigravity/brain` to work reliably across
// Linux, macOS, and Windows PowerShell runs without shell expansion quirks.
//
// ### For Systems Programmers & Engine Architects:
// Handles exact `~`, `~/...`, and `~\...` prefixes via `os.UserHomeDir()`.
func ExpandHome(path string) string {
	if path == "" || path[0] != '~' {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		return filepath.Join(home, path[2:])
	}
	return path
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 1: Portable Root Resolution
// Module:        cog.agent.tools.cpi_si_cli.paths
// Mission:       4-section self-audit proving BIOS vs repo-root discrimination.
// =============================================================================

// PreflightPaths executes a 4-section pre-flight self-audit for
// substrate/paths.
//
// @triggers tests/unit/substrate/paths_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Verifies inside a clean temporary sandbox that `.agents/` discovery finds
// real
// BIOS mounts, rejects plain non-BIOS folders, and expands home paths cleanly.
//
// ### For Systems Programmers & Engine Architects:
// Self-contained isolated tempdir probe (auto-cleaned via `defer os.RemoveAll`)
// touching zero repository paths.
func PreflightPaths() CheckResult {
	const check = "paths_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-paths-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("create temp sandbox: %v", err))
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	// Micro Check 1 (Always Pass): Nominal nested .agents/ and staged
	// omnicode/.agents/ both resolve accurately.
	agents := filepath.Join(tmp, ".agents")
	if err := os.MkdirAll(filepath.Join(agents, "skills"), 0o755); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("mkdir skills: %v", err))
	}
	if err := os.WriteFile(filepath.Join(agents, "README.md"), []byte("# BIOS\n"), 0o644); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("write README: %v", err))
	}
	if err := os.WriteFile(filepath.Join(tmp, "README.md"), []byte("# Repo\n"), 0o644); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("write repo README: %v", err))
	}

	got, err := ResolveAgentsDir(tmp)
	if err != nil || got != agents {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, fmt.Sprintf("Sec 1 resolve failed: got=%q err=%v", got, err))
	}

	monorepo := filepath.Join(tmp, "monorepo")
	stagedAgents := filepath.Join(monorepo, StagedAgentsChild, ".agents")
	if err := os.MkdirAll(filepath.Join(monorepo, "![.agents]"), 0o755); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("mkdir parked root: %v", err))
	}
	if err := os.MkdirAll(filepath.Join(stagedAgents, "skills"), 0o755); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("mkdir staged skills: %v", err))
	}
	if err := os.WriteFile(filepath.Join(stagedAgents, "README.md"), []byte("# Staged BIOS\n"), 0o644); err != nil {
		return CheckFail(SeverityFatal, ModuleIDPaths, check, fmt.Sprintf("write staged README: %v", err))
	}
	if res, err := ResolveAgentsWithMeta(monorepo); err != nil || res.Path != stagedAgents || res.Mode != "staged" || !res.ParkedRoot {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, fmt.Sprintf("Sec 1 staged resolve failed: res=%+v err=%v", res, err))
	}

	// Micro Check 1b: Generalized parked-root child discovery beside ![.agents].
	altWorkspace := filepath.Join(tmp, "alt-monorepo")
	altStaged := filepath.Join(altWorkspace, "staged_core", ".agents")
	_ = os.MkdirAll(filepath.Join(altWorkspace, ParkedAgentsMarker), 0o755)
	_ = os.MkdirAll(filepath.Join(altStaged, "skills"), 0o755)
	_ = os.WriteFile(filepath.Join(altStaged, "README.md"), []byte("# Alt Staged\n"), 0o644)
	if res, err := ResolveAgentsWithMeta(altWorkspace); err != nil || res.Path != altStaged || res.Mode != "staged" || !res.ParkedRoot {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, fmt.Sprintf("Sec 1 alt staged resolve failed: res=%+v err=%v", res, err))
	}

	// Micro Check 2 (Never Fail): Plain directory with README.md alone rejected.
	emptyRepo := filepath.Join(tmp, "plain-repo")
	if err := os.MkdirAll(filepath.Join(emptyRepo, StagedAgentsChild), 0o755); err == nil {
		_ = os.WriteFile(filepath.Join(emptyRepo, "README.md"), []byte("# Plain\n"), 0o644)
		_ = os.WriteFile(filepath.Join(emptyRepo, StagedAgentsChild, "README.md"), []byte("# Plain Child\n"), 0o644)
		if _, err := ResolveAgentsDir(emptyRepo); err == nil {
			return CheckFail(SeverityCritical, ModuleIDPaths, check, "Sec 2 non-BIOS README bypassed IsAgentsRoot")
		}
	}

	// Micro Check 3 (Invariants & Limits): FileExists/DirExists disjoint +
	// read-only skill drift compares SHA-256 cleanly without writes.
	if FileExists(agents) || !DirExists(agents) || !FileExists(filepath.Join(agents, "README.md")) {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, "Sec 3 FileExists/DirExists predicate mismatch")
	}
	rtSkills := filepath.Join(tmp, "rt-skills")
	_ = os.MkdirAll(filepath.Join(agents, "skills", "boot"), 0o755)
	_ = os.MkdirAll(filepath.Join(rtSkills, "boot"), 0o755)
	_ = os.WriteFile(filepath.Join(agents, "skills", "boot", "SKILL.md"), []byte("v2"), 0o644)
	_ = os.WriteFile(filepath.Join(rtSkills, "boot", "SKILL.md"), []byte("v1"), 0o644)
	drift := CheckRuntimeSkillsDrift(agents, rtSkills)
	if !drift.RuntimeExists || drift.Checked != 1 || len(drift.DriftedSkills) != 1 || drift.DriftedSkills[0] != "boot" {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, fmt.Sprintf("Sec 3 skill drift mismatch: %+v", drift))
	}

	// Micro Check 4 (Emergence): ExpandHome expands ~/ cleanly and leaves /abs
	// intact.
	expanded := ExpandHome("~/probe")
	if expanded == "~/probe" && os.Getenv("HOME") != "" {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, "Sec 4 ExpandHome failed to resolve ~ prefix")
	}
	if ExpandHome("/abs/only") != "/abs/only" {
		return CheckFail(SeverityCritical, ModuleIDPaths, check, "Sec 4 ExpandHome altered absolute path")
	}

	return CheckPass(ModuleIDPaths, check, "Layer 1 .agents/ discovery and path guards passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 1: Portable Root Resolution
// Module:        cog.agent.tools.cpi_si_cli.paths
// Mission:       Expose readiness check confirming path discovery works.
// =============================================================================

// IsPathsReady reports whether substrate/paths passes its 4-gate preflight.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms `.agents/` lookup is ready before running higher CLI commands.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightPaths().IsPass()`.
func IsPathsReady() bool {
	return PreflightPaths().IsPass()
}

// End of substrate/paths.go
