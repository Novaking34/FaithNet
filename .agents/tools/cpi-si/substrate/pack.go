// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/pack.go
// @id            cog.agent.tools.cpi_si_cli.pack
// @layer         Layer 3: Deterministic Living Knowledge Packet Exporter
// @archetype     knowledge_exporter | hash_addressed_packetizer
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-28
// @updated       2026-12-01
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Export Curated BIOS & Track Docs Into SHA-256 Markdown Packets
// @maturity      Rev 5 Operational Baseline | Tier 0 Ecosystem Bridge
// @chassis       zero-external-deps | Pure Go stdlib crypto/sha256 + filepath
// @scale         O(N_curated_docs) bounded stream/chunk deterministic export
// @seams         in: substrate/types, substrate/paths | out: OutDir/*.md +
//                KNOWLEDGE_PACK_MANIFEST.json
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Refuses OutDir inside or equal to AgentsDir cleanly.
//                3. Hard-skips secrets (.env*), scripture.rs, _INCOMING/,
//                   .git/, target/, active drafts & non-UTF-8 binaries.
//                4. Zero wall-clock timestamps inside .md packets or manifest
//                   sources so SHA-256 digests stay byte-identical across runs.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Produces deterministic, chunked, SHA-256-indexed Markdown knowledge packets
//   for Gemini Notebook, Google Drive incremental sync, or local `ollama`
//   retrieval without introducing external dependencies or exposing secrets.
//
//   ### For Architects, Operators & Non-Programmers:
//   Turns the live `.agents/` Portable Cognitive BIOS and curated Track specs
//   into tidy Markdown volumes with a table-of-contents manifest so your cloud
//   or offline AI notebooks stay fresh without manual Chrome PDF re-exports.
//
//   ### For Systems Programmers & Engine Architects:
//   Pure stdlib exporter clamping `MaxPacketBytes` into `[16 KiB, 4 MiB]`,
//   enforcing symlink/subdir containment guards against writing into
//   `.agents/`,
//   filtering quarantine patterns, and emitting stable SHA-256 digests.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Bounds Constants & Export Manifest Contracts )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Deterministic Living Knowledge Packet Exporter
// Module:        cog.agent.tools.cpi_si_cli.pack
// Mission:       Define pack bounds, manifests, and quarantine constants.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Logical Anchor & Bounded Packet Sizing Constants
// -----------------------------------------------------------------------------

const (
	// ModuleIDPack is the logical identifier for substrate/pack.
	ModuleIDPack = "cog.agent.tools.cpi_si_cli.pack"

	// DefaultMaxPacketBytes targets <= 512 KiB packets for Gemini Notebook.
	DefaultMaxPacketBytes = 512 * 1024

	// MinMaxPacketBytes enforces a sane lower chunk bound (16 KiB).
	MinMaxPacketBytes = 16 * 1024

	// MaxMaxPacketBytes caps single-packet growth (4 MiB).
	MaxMaxPacketBytes = 4 * 1024 * 1024

	// PackManifestName is the deterministic JSON index filename in OutDir.
	PackManifestName = "KNOWLEDGE_PACK_MANIFEST.json"
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Public Pack Configuration & Manifest Contracts
// -----------------------------------------------------------------------------

// PackOptions configures deterministic knowledge packet generation.
//
// ### For Architects, Operators & Non-Programmers:
// Names where `.agents/` lives, optional repository root for Track docs, where
// to write output bundles, and max file size per Markdown packet.
//
// ### For Systems Programmers & Engine Architects:
// `OutDir` must never equal or reside inside `AgentsDir`; `MaxPacketBytes`
// defaults to 512 KiB and clamps strictly inside `[MinMaxPacketBytes,
// MaxMaxPacketBytes]`.
type PackOptions struct {
	AgentsDir      string
	RepoRoot       string
	OutDir         string
	MaxPacketBytes int
}

// PacketRecord summarizes one generated Markdown packet and its SHA-256 digest.
//
// ### For Architects, Operators & Non-Programmers:
// Identifies a packet filename, category, document count, size, and hash so
// incremental cloud uploaders can skip unchanged bundles.
//
// ### For Systems Programmers & Engine Architects:
// All `Sources` entries use portable forward-slash paths relative to their
// logical root (`agents/...` or `repo/...`).
type PacketRecord struct {
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	SourceCount int      `json:"source_count"`
	ByteSize    int64    `json:"byte_size"`
	SHA256      string   `json:"sha256"`
	Sources     []string `json:"sources"`
}

// PackManifest inventories every packet emitted by one BuildPack run.
//
// ### For Architects, Operators & Non-Programmers:
// Provides an auditable index of everything packaged plus how many sensitive
// or disposable items were cleanly skipped.
//
// ### For Systems Programmers & Engine Architects:
// Contains zero wall-clock fields so identical inputs yield byte-identical
// JSON manifests across repeated invocations.
type PackManifest struct {
	SchemaVersion string         `json:"schema_version"`
	Coordinate    string         `json:"coordinate"`
	GeneratedBy   string         `json:"generated_by"`
	TotalSources  int            `json:"total_sources"`
	TotalBytes    int64          `json:"total_bytes"`
	DeniedSkipped int            `json:"denied_skipped"`
	Packets       []PacketRecord `json:"packets"`
}

type packBucketSpec struct {
	prefix   string
	category string
	title    string
	repoWide bool
}

type packSourceItem struct {
	logicalPath string
	absPath     string
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Security Quarantine Guards, Bucket Collection & Chunked Export Engine )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Deterministic Living Knowledge Packet Exporter
// Module:        cog.agent.tools.cpi_si_cli.pack
// Mission:       Assemble hash-stable Markdown packets cleanly outside
// .agents/.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Quarantine & Output-Containment Guards
// -----------------------------------------------------------------------------

// ClampMaxPacketBytes normalizes size bounds into `[16 KiB, 4 MiB]`.
//
// ### For Architects, Operators & Non-Programmers:
// Ensures packet size defaults safely to `512 KiB` and never collapses to empty
// files or multi-hundred-megabyte blobs.
//
// ### For Systems Programmers & Engine Architects:
// Pure O(1) bounds helper shared by CLI flags and `BuildPack`.
func ClampMaxPacketBytes(limit int) int {
	if limit <= 0 {
		return DefaultMaxPacketBytes
	}
	if limit < MinMaxPacketBytes {
		return MinMaxPacketBytes
	}
	if limit > MaxMaxPacketBytes {
		return MaxMaxPacketBytes
	}
	return limit
}

// isWithinDir checks whether clean target equals base or lives beneath base.
func isWithinDir(target, base string) bool {
	if target == "" || base == "" {
		return false
	}
	ct := filepath.Clean(target)
	cb := filepath.Clean(base)
	if ct == cb {
		return true
	}
	sep := string(filepath.Separator)
	if !strings.HasSuffix(cb, sep) {
		cb += sep
	}
	return strings.HasPrefix(ct, cb)
}

// isDeniedPackPath enforces strict secret, build, and draft quarantine.
func isDeniedPackPath(relSlash string) bool {
	norm := strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(relSlash)), "./")
	if norm == "" || norm == "." {
		return false
	}
	lower := strings.ToLower(norm)
	if strings.HasPrefix(lower, "scratchpads/active/") || lower == "scratchpads/active" ||
		strings.HasPrefix(lower, "scratchpads/report_outs/") || lower == "scratchpads/report_outs" ||
		strings.Contains(lower, "/scratchpads/active/") || strings.Contains(lower, "/scratchpads/report_outs/") {
		return true
	}
	segs := strings.Split(lower, "/")
	for _, seg := range segs {
		if seg == "" {
			continue
		}
		if seg == ".git" || seg == "target" || seg == "node_modules" ||
			seg == "_incoming" || seg == "knowledge.lock" ||
			seg == "scripture.rs" || seg == "__pycache__" {
			return true
		}
		if seg == ".env" || strings.HasPrefix(seg, ".env.") {
			return true
		}
	}
	return false
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Deterministic Curated Collection & Markdown Serialization
// -----------------------------------------------------------------------------

// RunPack executes BuildPack and writes a concise packet ledger to w.
//
// ### For Architects, Operators & Non-Programmers:
// Prints each generated packet's byte size, source count, and leading SHA-256
// digest followed by a single `CPI_SI_KNOWLEDGE_PACK_OK` summary line.
//
// ### For Systems Programmers & Engine Architects:
// Thin CLI streaming wrapper delegating all validation and hashing to
// `BuildPack`.
func RunPack(opts PackOptions, w io.Writer) (*PackManifest, error) {
	manifest, err := BuildPack(opts)
	if err != nil {
		return nil, err
	}
	for _, p := range manifest.Packets {
		shortHash := p.SHA256
		if len(shortHash) > 12 {
			shortHash = shortHash[:12]
		}
		if _, err := fmt.Fprintf(
			w,
			"  - %-42s sources=%2d bytes=%7d sha256=%s\n",
			p.Name,
			p.SourceCount,
			p.ByteSize,
			shortHash,
		); err != nil {
			return manifest, err
		}
	}
	_, err = fmt.Fprintf(
		w,
		"CPI_SI_KNOWLEDGE_PACK_OK: packets=%d sources=%d bytes=%d denied_skipped=%d out=%s\n",
		len(manifest.Packets),
		manifest.TotalSources,
		manifest.TotalBytes,
		manifest.DeniedSkipped,
		filepath.Clean(opts.OutDir),
	)
	return manifest, err
}

// BuildPack exports deterministic curated Markdown bundles + JSON manifest.
//
// ### For Architects, Operators & Non-Programmers:
// Reads only approved BIOS and Track documentation, skips secrets/build junk,
// splits oversized groups cleanly into numbered parts, and writes packets plus
// `KNOWLEDGE_PACK_MANIFEST.json` to `opts.OutDir`.
//
// ### For Systems Programmers & Engine Architects:
// Resolves all input/output boundaries upfront, audits quarantine skips across
// `.agents/`, clears stale `0*.md` packet files inside `OutDir`, and hashes
// written UTF-8 packet payloads deterministically.
func BuildPack(opts PackOptions) (*PackManifest, error) {
	if strings.TrimSpace(opts.AgentsDir) == "" {
		return nil, fmt.Errorf("pack error: empty AgentsDir")
	}
	absAgents, err := filepath.Abs(opts.AgentsDir)
	if err != nil {
		return nil, fmt.Errorf("resolve AgentsDir: %w", err)
	}
	if !IsAgentsRoot(absAgents) {
		return nil, fmt.Errorf("pack error: %q is not a valid .agents substrate root", absAgents)
	}
	if strings.TrimSpace(opts.OutDir) == "" {
		return nil, fmt.Errorf("pack error: empty OutDir")
	}
	absOut, err := filepath.Abs(opts.OutDir)
	if err != nil {
		return nil, fmt.Errorf("resolve OutDir: %w", err)
	}
	if filepath.Clean(absOut) == string(filepath.Separator) || isWithinDir(absOut, absAgents) {
		return nil, fmt.Errorf("pack security halt: OutDir %q cannot live inside or equal AgentsDir %q", absOut, absAgents)
	}

	absRepo := ""
	if strings.TrimSpace(opts.RepoRoot) != "" {
		absRepo, err = filepath.Abs(opts.RepoRoot)
		if err != nil {
			return nil, fmt.Errorf("resolve RepoRoot: %w", err)
		}
		if filepath.Clean(absOut) == filepath.Clean(absRepo) {
			return nil, fmt.Errorf("pack security halt: OutDir %q cannot equal RepoRoot %q", absOut, absRepo)
		}
	}

	maxBytes := ClampMaxPacketBytes(opts.MaxPacketBytes)
	deniedSkipped := countQuarantinedAgentsEntries(absAgents)

	if err := os.MkdirAll(absOut, 0o755); err != nil {
		return nil, fmt.Errorf("create OutDir: %w", err)
	}
	cleanStalePackOutputs(absOut)

	specs := []packBucketSpec{
		{prefix: "01_bios_identity_and_host", category: "bios_identity_and_host", title: "BIOS Identity, Voice & Host Calibration"},
		{prefix: "02_silas_workshop_journals", category: "silas_workshop_journals", title: "Silas Oren Reflective & Architecture Journals"},
		{prefix: "03_living_grammar_and_lineage", category: "living_grammar_and_lineage", title: "OmniCode Living Grammar & Provenance Lineage"},
		{prefix: "04_plans_and_offshoots", category: "plans_and_offshoots", title: "Active Runway, Vision & Offshoot Plans"},
		{prefix: "05_empirical_reports_and_skills", category: "empirical_reports_and_skills", title: "Empirical Dissertation Reports & Operational Skills"},
		{prefix: "06_omnicode_tracks_and_docs", category: "omnicode_tracks_and_docs", title: "OmniCode Language Specs & Track Architecture", repoWide: true},
	}

	manifest := &PackManifest{
		SchemaVersion: "1.0.0",
		Coordinate:    "0.1.3-dev",
		GeneratedBy:   "cpi-si pack (go1.26.8 stdlib, zero external deps)",
		DeniedSkipped: deniedSkipped,
		Packets:       []PacketRecord{},
	}

	for _, spec := range specs {
		if spec.repoWide && absRepo == "" {
			continue
		}
		items := collectBucketSources(spec.prefix, absAgents, absRepo)
		if len(items) == 0 {
			continue
		}
		recs, skipped, err := emitBucketPackets(spec, items, absOut, maxBytes)
		if err != nil {
			return nil, err
		}
		manifest.DeniedSkipped += skipped
		for _, r := range recs {
			manifest.Packets = append(manifest.Packets, r)
			manifest.TotalSources += r.SourceCount
			manifest.TotalBytes += r.ByteSize
		}
	}

	manifestBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal pack manifest: %w", err)
	}
	manifestBytes = append(manifestBytes, '\n')
	if err := os.WriteFile(filepath.Join(absOut, PackManifestName), manifestBytes, 0o644); err != nil {
		return nil, fmt.Errorf("write pack manifest: %w", err)
	}
	return manifest, nil
}

func countQuarantinedAgentsEntries(absAgents string) int {
	skipped := 0
	_ = filepath.WalkDir(absAgents, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(absAgents, path)
		if err != nil || rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if isDeniedPackPath(relSlash) {
			if d.IsDir() {
				if relSlash == "scratchpads/active" || relSlash == "scratchpads/report_outs" {
					entries, rerr := os.ReadDir(path)
					if rerr == nil {
						counted := false
						for _, e := range entries {
							if e.Name() != ".gitkeep" {
								skipped++
								counted = true
							}
						}
						if counted {
							return fs.SkipDir
						}
					}
				}
				skipped++
				return fs.SkipDir
			}
			skipped++
		}
		return nil
	})
	return skipped
}

func cleanStalePackOutputs(absOut string) {
	entries, err := os.ReadDir(absOut)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if name == PackManifestName || (strings.HasPrefix(name, "0") && strings.HasSuffix(name, ".md")) {
			_ = os.Remove(filepath.Join(absOut, name))
		}
	}
}

func collectBucketSources(prefix, absAgents, absRepo string) []packSourceItem {
	var rawCandidates []string
	root := absAgents
	rootTag := "agents"

	addGlobs := func(base string, patterns ...string) {
		for _, pat := range patterns {
			matches, err := filepath.Glob(filepath.Join(base, filepath.FromSlash(pat)))
			if err == nil {
				rawCandidates = append(rawCandidates, matches...)
			}
		}
	}
	addWalkExt := func(sub, ext string) {
		dir := filepath.Join(root, filepath.FromSlash(sub))
		if !DirExists(dir) {
			return
		}
		_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, rerr := filepath.Rel(root, p)
			if rerr == nil && isDeniedPackPath(filepath.ToSlash(rel)) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			if !d.IsDir() && strings.HasSuffix(strings.ToLower(d.Name()), ext) {
				rawCandidates = append(rawCandidates, p)
			}
			return nil
		})
	}

	switch prefix {
	case "01_bios_identity_and_host":
		addGlobs(
			absAgents,
			"README.md",
			"host/*.md",
			"host/hardware_calibration.json",
			"identity/*.md",
			"identity/profiles/silas_oren/profile.md",
			"identity/profiles/silas_oren/profile.json",
			"identity/profiles/operator/operator_database.json",
			"identity/profiles/operator/seanje_lenox_wise/profile.md",
		)
	case "02_silas_workshop_journals":
		addGlobs(absAgents, "identity/profiles/silas_oren/journals/*.md")
		addWalkExt("identity/profiles/silas_oren/decisions", ".md")
	case "03_living_grammar_and_lineage":
		addWalkExt("language", ".md")
		addGlobs(
			absAgents,
			"language/language_registry.json",
			"lineage/lineage_quarry_guide.md",
			"lineage/chronicles/*.md",
			"lineage/dives/dive_*.md",
		)
	case "04_plans_and_offshoots":
		addGlobs(
			absAgents,
			"plans/plans_charter.md",
			"plans/vision/*.md",
			"plans/active/*.md",
			"plans/completed/*.md",
		)
	case "05_empirical_reports_and_skills":
		addGlobs(
			absAgents,
			"reports/reports_charter.md",
			"reports/cognitive_and_behavioral/*.md",
			"reports/architecture_and_verification/*.md",
			"reports/field_and_monographs/*.md",
			"skills/*/SKILL.md",
			"games/*.md",
			"games/registry.toml",
		)
	case "06_omnicode_tracks_and_docs":
		root = absRepo
		rootTag = "repo"
		addGlobs(
			absRepo,
			"docs/KEYWORD.md",
			"docs/SYNTAX.md",
			"omnicode/docs/architecture/*.adoc",
			"omnicode/<TRACK 0> : {Silicon, Boot & Hardware Probes}/TRACK.adoc",
			"omnicode/<TRACK 0> : {Silicon, Boot & Hardware Probes}/include/registry.toml",
			"omnicode/<TRACK 7> : {Toolchain, Validation, Ops & Publishing}/TRACK.adoc",
		)
	}

	seen := make(map[string]bool)
	var items []packSourceItem
	for _, abs := range rawCandidates {
		if !FileExists(abs) {
			continue
		}
		rel, err := filepath.Rel(root, abs)
		if err != nil {
			continue
		}
		relSlash := filepath.ToSlash(rel)
		if isDeniedPackPath(relSlash) {
			continue
		}
		logical := rootTag + "/" + relSlash
		if seen[logical] {
			continue
		}
		seen[logical] = true
		items = append(items, packSourceItem{logicalPath: logical, absPath: abs})
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].logicalPath < items[j].logicalPath
	})
	return items
}

func emitBucketPackets(spec packBucketSpec, items []packSourceItem, absOut string, maxBytes int) ([]PacketRecord, int, error) {
	type builtChunk struct {
		sources []string
		body    []byte
	}
	var chunks []builtChunk
	var curSources []string
	var curBuf bytes.Buffer
	skipped := 0

	startHeader := func(buf *bytes.Buffer) {
		buf.WriteString("# OmniCode Knowledge Packet: ")
		buf.WriteString(spec.title)
		buf.WriteString("\n\n")
		buf.WriteString("- **Category:** `")
		buf.WriteString(spec.category)
		buf.WriteString("`\n")
		buf.WriteString("- **Coordinate:** `v0.1.3-dev`\n\n---\n\n")
	}
	startHeader(&curBuf)

	flushChunk := func() {
		if len(curSources) == 0 {
			return
		}
		copied := make([]byte, curBuf.Len())
		copy(copied, curBuf.Bytes())
		srcs := make([]string, len(curSources))
		copy(srcs, curSources)
		chunks = append(chunks, builtChunk{sources: srcs, body: copied})
		curSources = nil
		curBuf.Reset()
		startHeader(&curBuf)
	}

	for _, it := range items {
		if isDeniedPackPath(it.logicalPath) {
			skipped++
			continue
		}
		raw, err := os.ReadFile(it.absPath)
		if err != nil || !utf8.Valid(raw) {
			skipped++
			continue
		}
		clean := strings.ReplaceAll(string(raw), "\r\n", "\n")
		clean = strings.TrimRight(clean, "\n")

		var entry bytes.Buffer
		entry.WriteString("## Source: `")
		entry.WriteString(it.logicalPath)
		entry.WriteString("`\n\n")
		entry.WriteString(clean)
		entry.WriteString("\n\n---\n\n")

		if len(curSources) > 0 && curBuf.Len()+entry.Len() > maxBytes {
			flushChunk()
		}
		curBuf.Write(entry.Bytes())
		curSources = append(curSources, it.logicalPath)
	}
	flushChunk()

	var records []PacketRecord
	total := len(chunks)
	for i, ch := range chunks {
		filename := spec.prefix + ".md"
		if total > 1 {
			filename = fmt.Sprintf("%s_part%02d.md", spec.prefix, i+1)
		}
		outPath := filepath.Join(absOut, filename)
		if err := os.WriteFile(outPath, ch.body, 0o644); err != nil {
			return nil, skipped, fmt.Errorf("write packet %s: %w", filename, err)
		}
		sum := sha256.Sum256(ch.body)
		records = append(records, PacketRecord{
			Name:        filename,
			Category:    spec.category,
			SourceCount: len(ch.sources),
			ByteSize:    int64(len(ch.body)),
			SHA256:      hex.EncodeToString(sum[:]),
			Sources:     ch.sources,
		})
	}
	return records, skipped, nil
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Deterministic Living Knowledge Packet Exporter
// Module:        cog.agent.tools.cpi_si_cli.pack
// Mission:       4-section self-audit proving containment, determinism & splits.
// =============================================================================

// PreflightPack executes a 4-section pre-flight self-audit for substrate/pack.
//
// @triggers tests/unit/substrate/pack_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Proves in an isolated sandbox that packets export cleanly, `.env` and
// `active/` drafts never leak, outputting into `.agents/` halts loudly, and
// hashes match across repeated runs.
//
// ### For Systems Programmers & Engine Architects:
// Covers Always Pass, Quarantine Refusal, SHA-256 Determinism + Chunk Split,
// and `RunPack` CLI receipt emission inside `os.MkdirTemp`.
func PreflightPack() CheckResult {
	const check = "pack_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-pack-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDPack, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	agents := filepath.Join(tmp, "agents")
	out := filepath.Join(tmp, "out")
	_ = os.MkdirAll(filepath.Join(agents, "host"), 0o755)
	_ = os.MkdirAll(filepath.Join(agents, "scratchpads", "active"), 0o755)
	_ = os.WriteFile(filepath.Join(agents, "README.md"), []byte("# BIOS\n"), 0o644)
	_ = os.WriteFile(filepath.Join(agents, "host", "profile.md"), []byte("# Host\n"), 0o644)
	_ = os.WriteFile(filepath.Join(agents, ".env"), []byte("SECRET_KEY=DO_NOT_LEAK\n"), 0o600)
	_ = os.WriteFile(filepath.Join(agents, "scratchpads", "active", "secret_note.md"), []byte("# Draft\n"), 0o644)

	// Micro Check 1 (Always Pass): Pack & manifest export cleanly.
	m1, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: out})
	if err != nil || len(m1.Packets) == 0 || !FileExists(filepath.Join(out, PackManifestName)) {
		return CheckFail(SeverityCritical, ModuleIDPack, check, fmt.Sprintf("Sec 1 BuildPack failed: err=%v m=%+v", err, m1))
	}

	// Micro Check 2 (Never Fail): Refuse OutDir inside AgentsDir & skip .env.
	if _, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: filepath.Join(agents, "bad_out")}); err == nil {
		return CheckFail(SeverityCritical, ModuleIDPack, check, "Sec 2 permitted OutDir inside AgentsDir")
	}
	rawPkt, err := os.ReadFile(filepath.Join(out, m1.Packets[0].Name))
	if err != nil || strings.Contains(string(rawPkt), "DO_NOT_LEAK") || strings.Contains(string(rawPkt), "secret_note.md") || m1.DeniedSkipped < 2 {
		return CheckFail(SeverityCritical, ModuleIDPack, check, fmt.Sprintf("Sec 2 quarantine bypass: skipped=%d err=%v", m1.DeniedSkipped, err))
	}

	// Micro Check 3 (Invariants & Limits): Deterministic SHA-256 + chunk split.
	m2, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: out})
	if err != nil || len(m2.Packets) != len(m1.Packets) || m2.Packets[0].SHA256 != m1.Packets[0].SHA256 {
		return CheckFail(SeverityCritical, ModuleIDPack, check, "Sec 3 SHA-256 determinism check failed")
	}
	_ = os.MkdirAll(filepath.Join(agents, "plans", "active"), 0o755)
	bigText := strings.Repeat("Sovereign deterministic telemetry line.\n", 260)
	_ = os.WriteFile(filepath.Join(agents, "plans", "active", "a.md"), []byte(bigText), 0o644)
	_ = os.WriteFile(filepath.Join(agents, "plans", "active", "b.md"), []byte(bigText), 0o644)
	mSplit, err := BuildPack(PackOptions{AgentsDir: agents, OutDir: out, MaxPacketBytes: MinMaxPacketBytes})
	if err != nil || mSplit.TotalSources < 4 {
		return CheckFail(SeverityCritical, ModuleIDPack, check, fmt.Sprintf("Sec 3 split run failed: err=%v", err))
	}
	foundSplit := false
	for _, p := range mSplit.Packets {
		if strings.Contains(p.Name, "_part02.md") {
			foundSplit = true
			break
		}
	}
	if !foundSplit {
		return CheckFail(SeverityCritical, ModuleIDPack, check, "Sec 3 chunk splitting did not produce _part02.md")
	}

	// Micro Check 4 (Emergence): RunPack prints crisp summary & OK badge.
	var log strings.Builder
	if _, err := RunPack(PackOptions{AgentsDir: agents, OutDir: out}, &log); err != nil || !strings.Contains(log.String(), "CPI_SI_KNOWLEDGE_PACK_OK") {
		return CheckFail(SeverityCritical, ModuleIDPack, check, fmt.Sprintf("Sec 4 RunPack output failed: err=%v", err))
	}

	return CheckPass(ModuleIDPack, check, "Living knowledge packetizer passed all 4 micro gates (quarantine, SHA-256 & chunking).")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Deterministic Living Knowledge Packet Exporter
// Module:        cog.agent.tools.cpi_si_cli.pack
// Mission:       Expose synchronous readiness predicate for substrate/pack.
// =============================================================================

// IsPackReady reports whether substrate/pack passes its 4-section self-audit.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms knowledge packet bundling and secret guards are ready for use.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightPack().IsPass()`.
func IsPackReady() bool {
	return PreflightPack().IsPass()
}

// End of substrate/pack.go
