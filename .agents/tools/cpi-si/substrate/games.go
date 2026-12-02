// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/games.go
// @id            cog.agent.tools.cpi_si_cli.games
// @layer         Layer 2: Living CPI-SI Games Registry, Play Cards & Just Scale
// @archetype     operational_cog | data_driven_game_engine
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-01
// @updated       2026-12-01
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Load Games Registry, Audit Canon Parity & Render Play Cards
// @maturity      Rev 5 Support-Beam Tooling | Zero Hardcoded Game Stubs
// @chassis       zero-external-deps | Pure Go stdlib TOML reader + O(N) walker
// @scale         O(N_games) registry + O(N_active_files) bedrock-damped scale
// @seams         in: substrate/types, substrate/paths, .agents/games/registry.toml |
//                out: boot.go, audit.go, cli.go, pack.go
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Zero hardcoded game definitions -- reads games/registry.toml.
//                3. MeasureJustScale separates static bedrock/scripture corpora
//                   into fast Stat-only rows to prevent O(65k)-file I/O stalls.
//                4. Zero Python gates permitted inside games/registry.toml.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Turns `.agents/games/registry.toml` into live workshop tooling without
//   hardcoded stubs: lists active games, prints pocket Play Cards and 5-Block
//   Proof Sheet skeletons, audits 1:1 `.adoc <-> .md` parity, and runs native
//   `Great and Small` workspace censuses while damping Scripture fan-outs.
//
//   ### For Architects, Operators & Non-Programmers:
//   Lets any waking partner inspect registered games (`--list`, `--card`),
//   launch a clean Proof Sheet (`--proof-sheet`), or measure real workspace
//   coverage (`--scale`) in milliseconds without touching Python.
//
//   ### For Systems Programmers & Engine Architects:
//   Self-contained Go 1.26 TOML subset decoder (`"""..."""` + `\` continuations
//   and multiline string arrays) paired with streaming 32 KiB line counters and
//   isolated 4-section `os.MkdirTemp` preflight verification.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Data Structures & Registry Taxonomy )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Living CPI-SI Games & Just-Scale Telemetry
// Module:        cog.agent.tools.cpi_si_cli.games
// Mission:       Define pure data contracts for GamesRegistry and ScaleReport.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Logical Anchor & Bounded Scale Constants
// -----------------------------------------------------------------------------

const (
	// ModuleIDGames is the logical identifier for substrate/games.
	ModuleIDGames = "cog.agent.tools.cpi_si_cli.games"

	scaleReadBufferBytes = 32 * 1024
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Public Games Registry & Just-Scale Structures
// -----------------------------------------------------------------------------

// GameEntry represents one `[[games]]` entry parsed from `games/registry.toml`.
//
// ### For Architects, Operators & Non-Programmers:
// Holds one game's name, archetype (`single_law_board` vs. multi-rule variant
// board), Board, Pieces, Universal Rules, Variants, canon files, and journal.
//
// ### For Systems Programmers & Engine Architects:
// Populated strictly from disk via `LoadGamesRegistry` with zero hardcoded text.
type GameEntry struct {
	ID                string
	Slug              string
	Name              string
	GameType          string
	Status            string
	AlwaysPlayable    bool
	PlayModes         []string
	SessionsPlayed    int
	Seed              string
	OneRule           string
	Board             string
	Pieces            []string
	UniversalRules    []string
	Variants          []string
	BackendAdoc       string
	FrontendMD        string
	JournalDir        string
	JournalFile       string
	MentalUse         string
	HarvestedConcepts []string
}

// GamesRegistry holds parsed metadata and `[[games]]` records from TOML.
//
// ### For Architects, Operators & Non-Programmers:
// Combines declared schema/audit counts with every registered game record.
//
// ### For Systems Programmers & Engine Architects:
// Also flags any legacy `python3` command left inside `[audit.gates]`.
type GamesRegistry struct {
	SchemaGameCount   int
	ExpectedGameCount int
	RequireAdocMDPair bool
	Games             []GameEntry
	RawHasPythonGate  bool
}

// ScaleRoom records measured footprint of one top-level room in `MeasureJustScale`.
//
// ### For Architects, Operators & Non-Programmers:
// Shows exact file, line, and byte counts for one repo folder on the Just Scale.
//
// ### For Systems Programmers & Engine Architects:
// Static `bedrock/scripture` corpora set `IsBedrockCorpus = true` and track
// Stat-derived file/byte totals (`Lines = 0` when unwalked for lines).
type ScaleRoom struct {
	Name            string
	Files           int
	Lines           int64
	Bytes           int64
	IsBedrockCorpus bool
}

// ScaleReport summarizes Active Engineered Rooms vs. static Bedrock Corpora.
//
// ### For Architects, Operators & Non-Programmers:
// Keeps active workspace ratios (like `docs/` = `3.7%`) honest without letting
// static 64k-file Scripture corpora bury active code measurements.
//
// ### For Systems Programmers & Engine Architects:
// Deterministic sorted slice outputs produced in a single O(N_active) pass.
type ScaleReport struct {
	TargetDir    string
	ActiveRooms  []ScaleRoom
	BedrockRooms []ScaleRoom
	ActiveFiles  int
	ActiveLines  int64
	ActiveBytes  int64
	TotalFiles   int
	TotalLines   int64
	TotalBytes   int64
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Pure Go TOML Decoder, Parity Auditor, Play Cards & Just-Scale Counter )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Living CPI-SI Games & Just-Scale Telemetry
// Module:        cog.agent.tools.cpi_si_cli.games
// Mission:       Parse registry.toml, enforce parity, render cards & census.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Data-Driven `games/registry.toml` Decoder
// -----------------------------------------------------------------------------

// LoadGamesRegistry reads and parses `.agents/games/registry.toml` natively.
//
// ### For Architects, Operators & Non-Programmers:
// Loads the live games registry cleanly from disk so newly added games appear
// everywhere without recompiling hardcoded tables.
//
// ### For Systems Programmers & Engine Architects:
// Handles `#` comments, `[section]` / `[[games]]` headers, single/multiline
// `"""..."""` strings with `\` continuations, string arrays, ints, and bools.
func LoadGamesRegistry(agentsDir string) (*GamesRegistry, error) {
	regPath := filepath.Join(agentsDir, "games", "registry.toml")
	raw, err := os.ReadFile(regPath)
	if err != nil {
		return nil, fmt.Errorf("read games registry: %w", err)
	}
	return parseGamesRegistryTOML(string(raw))
}

func parseGamesRegistryTOML(src string) (*GamesRegistry, error) {
	text := strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	reg := &GamesRegistry{}
	section := ""
	curGameIdx := -1

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "[[") && strings.HasSuffix(trimmed, "]]") {
			section = strings.TrimSpace(trimmed[2 : len(trimmed)-2])
			if section == "games" {
				reg.Games = append(reg.Games, GameEntry{})
				curGameIdx = len(reg.Games) - 1
			}
			continue
		}
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			section = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			continue
		}

		eq := strings.IndexByte(trimmed, '=')
		if eq <= 0 {
			return nil, fmt.Errorf("games registry line %d: expected key = value", i+1)
		}
		key := strings.TrimSpace(trimmed[:eq])
		valRaw := strings.TrimSpace(trimmed[eq+1:])

		if section == "audit.gates" && strings.Contains(valRaw, "python3") {
			reg.RawHasPythonGate = true
		}

		// Parse value (scalar, multiline string, or string array).
		var scalarStr string
		var arrVal []string
		isArr := false
		isBool := false
		var boolVal bool
		isInt := false
		var intVal int

		switch {
		case strings.HasPrefix(valRaw, `"""`):
			var nextIdx int
			var err error
			scalarStr, nextIdx, err = readTOMLMultilineString(lines, i, valRaw[3:])
			if err != nil {
				return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)
			}
			i = nextIdx
		case strings.HasPrefix(valRaw, `"`):
			unq, err := readTOMLSingleLineString(valRaw)
			if err != nil {
				return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)
			}
			scalarStr = unq
		case strings.HasPrefix(valRaw, "["):
			isArr = true
			var nextIdx int
			var err error
			arrVal, nextIdx, err = readTOMLStringArray(lines, i, valRaw)
			if err != nil {
				return nil, fmt.Errorf("games registry line %d (%s): %w", i+1, key, err)
			}
			i = nextIdx
		default:
			cleanTok := stripTOMLInlineComment(valRaw)
			if cleanTok == "true" || cleanTok == "false" {
				isBool = true
				boolVal = cleanTok == "true"
			} else if n, err := strconv.Atoi(cleanTok); err == nil {
				isInt = true
				intVal = n
			} else {
				scalarStr = cleanTok
			}
		}

		switch section {
		case "schema":
			if key == "game_count" && isInt {
				reg.SchemaGameCount = intVal
			}
		case "audit":
			if key == "expected_game_count" && isInt {
				reg.ExpectedGameCount = intVal
			} else if key == "require_adoc_md_pair" && isBool {
				reg.RequireAdocMDPair = boolVal
			}
		case "games":
			if curGameIdx >= 0 {
				g := &reg.Games[curGameIdx]
				assignGameField(g, key, scalarStr, arrVal, isArr, boolVal, isBool, intVal, isInt)
			}
		}
	}

	return reg, nil
}

func assignGameField(
	g *GameEntry,
	key, scalar string,
	arr []string, isArr bool,
	b bool, isBool bool,
	n int, isInt bool,
) {
	switch key {
	case "id":
		g.ID = scalar
	case "slug":
		g.Slug = scalar
	case "name":
		g.Name = scalar
	case "game_type":
		g.GameType = scalar
	case "status":
		g.Status = scalar
	case "always_playable":
		if isBool {
			g.AlwaysPlayable = b
		}
	case "play_modes":
		if isArr {
			g.PlayModes = arr
		}
	case "sessions_played":
		if isInt {
			g.SessionsPlayed = n
		}
	case "seed":
		g.Seed = scalar
	case "one_rule":
		g.OneRule = scalar
	case "board":
		g.Board = scalar
	case "pieces":
		if isArr {
			g.Pieces = arr
		}
	case "universal_rules":
		if isArr {
			g.UniversalRules = arr
		}
	case "variants":
		if isArr {
			g.Variants = arr
		}
	case "backend_adoc":
		g.BackendAdoc = scalar
	case "frontend_md":
		g.FrontendMD = scalar
	case "journal_dir":
		g.JournalDir = scalar
	case "journal_file":
		g.JournalFile = scalar
	case "mental_use":
		g.MentalUse = scalar
	case "harvested_concepts":
		if isArr {
			g.HarvestedConcepts = arr
		}
	}
}

func endsWithUnescapedBackslash(s string) bool {
	bs := 0
	for i := len(s) - 1; i >= 0 && s[i] == '\\'; i-- {
		bs++
	}
	return bs%2 == 1
}

func readTOMLMultilineString(lines []string, startIdx int, restFirst string) (string, int, error) {
	// Single-line """...""" edge case.
	if endIdx := strings.Index(restFirst, `"""`); endIdx >= 0 {
		return restFirst[:endIdx], startIdx, nil
	}

	var sb strings.Builder
	needNewline := false
	prevLineCont := false

	trimmedFirst := strings.TrimRight(restFirst, " \t")
	if endsWithUnescapedBackslash(trimmedFirst) {
		sb.WriteString(strings.TrimSuffix(trimmedFirst, `\`))
		prevLineCont = true
	} else if restFirst != "" {
		sb.WriteString(restFirst)
		needNewline = true
	}

	for idx := startIdx + 1; idx < len(lines); idx++ {
		ln := lines[idx]
		if endPos := strings.Index(ln, `"""`); endPos >= 0 {
			piece := ln[:endPos]
			if prevLineCont {
				piece = strings.TrimLeft(piece, " \t")
			} else if needNewline {
				sb.WriteByte('\n')
			}
			sb.WriteString(piece)
			return sb.String(), idx, nil
		}

		if prevLineCont && strings.TrimSpace(ln) == "" {
			continue
		}
		piece := ln
		if prevLineCont {
			piece = strings.TrimLeft(piece, " \t")
		} else if needNewline {
			sb.WriteByte('\n')
		}

		trimmedR := strings.TrimRight(piece, " \t")
		if endsWithUnescapedBackslash(trimmedR) {
			sb.WriteString(strings.TrimSuffix(trimmedR, `\`))
			prevLineCont = true
			needNewline = false
		} else {
			sb.WriteString(piece)
			prevLineCont = false
			needNewline = true
		}
	}
	return "", startIdx, fmt.Errorf("unclosed multiline string")
}

func readTOMLSingleLineString(raw string) (string, error) {
	s := stripTOMLInlineComment(raw)
	if len(s) < 2 || !strings.HasPrefix(s, `"`) || !strings.HasSuffix(s, `"`) {
		return "", fmt.Errorf("malformed string %q", raw)
	}
	unq, err := strconv.Unquote(s)
	if err != nil {
		return s[1 : len(s)-1], nil
	}
	return unq, nil
}

func readTOMLStringArray(lines []string, startIdx int, firstRaw string) ([]string, int, error) {
	var out []string
	afterBracket := strings.TrimSpace(firstRaw[1:])

	// Fast single-line array check (outside multiline """ strings).
	if !strings.Contains(afterBracket, `"""`) {
		noComment := stripTOMLInlineComment(firstRaw)
		if strings.HasSuffix(noComment, "]") {
			inner := strings.TrimSpace(noComment[1 : len(noComment)-1])
			if inner == "" {
				return nil, startIdx, nil
			}
			for _, part := range strings.Split(inner, ",") {
				tok := strings.TrimSpace(part)
				if tok == "" {
					continue
				}
				val, err := readTOMLSingleLineString(tok)
				if err != nil {
					return nil, startIdx, err
				}
				out = append(out, val)
			}
			return out, startIdx, nil
		}
	}

	// Multiline array reader supporting both `"..."` and `"""..."""` elements.
	for i := startIdx + 1; i < len(lines); i++ {
		tr := strings.TrimSpace(lines[i])
		if tr == "" || strings.HasPrefix(tr, "#") {
			continue
		}
		if tr == "]" || strings.HasPrefix(tr, "],") {
			return out, i, nil
		}
		if strings.HasPrefix(tr, `"""`) {
			val, nextI, err := readTOMLMultilineString(lines, i, tr[3:])
			if err != nil {
				return nil, startIdx, err
			}
			out = append(out, val)
			i = nextI
			// Check if closing `]` shares the closing `"""` line.
			tail := strings.TrimSpace(lines[i])
			if strings.HasSuffix(tail, "]") {
				return out, i, nil
			}
			continue
		}
		if strings.HasPrefix(tr, `"`) {
			elem := strings.TrimRight(stripTOMLInlineComment(tr), ",")
			elem = strings.TrimSpace(elem)
			if strings.HasSuffix(elem, "]") {
				elem = strings.TrimSpace(strings.TrimSuffix(elem, "]"))
				elem = strings.TrimRight(elem, ",")
				if elem != "" {
					val, err := readTOMLSingleLineString(elem)
					if err != nil {
						return nil, startIdx, err
					}
					out = append(out, val)
				}
				return out, i, nil
			}
			val, err := readTOMLSingleLineString(elem)
			if err != nil {
				return nil, startIdx, err
			}
			out = append(out, val)
		}
	}
	return nil, startIdx, fmt.Errorf("unclosed array")
}

func stripTOMLInlineComment(raw string) string {
	inQuote := false
	escaped := false
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' && inQuote {
			escaped = true
			continue
		}
		if c == '"' {
			inQuote = !inQuote
			continue
		}
		if c == '#' && !inQuote {
			return strings.TrimSpace(raw[:i])
		}
	}
	return strings.TrimSpace(raw)
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Games Parity Auditor & Play-Card / Scale Renderers
// -----------------------------------------------------------------------------

// AuditGamesRegistry verifies `.agents/games/registry.toml` and 1:1 pairs.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms declared game counts match actual entries, every game has both its
// `.adoc` backend and `.md` frontend on disk, and zero Python gates remain.
//
// ### For Systems Programmers & Engine Architects:
// Invoked directly by `AuditSubstrate`, `cpi-si games --check`, and tests.
func AuditGamesRegistry(agentsDir string) (int, []string) {
	var failures []string
	reg, err := LoadGamesRegistry(agentsDir)
	if err != nil {
		failures = append(failures, fmt.Sprintf("games/registry.toml: %v", err))
		return 0, failures
	}

	if reg.RawHasPythonGate {
		failures = append(failures, "games/registry.toml: forbidden python3 gate found in [audit.gates]")
	}
	if len(reg.Games) == 0 {
		failures = append(failures, "games/registry.toml: expected >= 1 [[games]] entry")
	}
	if reg.SchemaGameCount != len(reg.Games) {
		failures = append(failures, fmt.Sprintf("games/registry.toml: schema.game_count=%d != parsed len=%d", reg.SchemaGameCount, len(reg.Games)))
	}
	if reg.ExpectedGameCount != len(reg.Games) {
		failures = append(failures, fmt.Sprintf("games/registry.toml: audit.expected_game_count=%d != parsed len=%d", reg.ExpectedGameCount, len(reg.Games)))
	}

	seenSlugs := make(map[string]bool)
	for idx, g := range reg.Games {
		label := fmt.Sprintf("games/registry.toml[[games][%d]]", idx+1)
		if strings.TrimSpace(g.ID) == "" || strings.TrimSpace(g.Slug) == "" || strings.TrimSpace(g.Name) == "" {
			failures = append(failures, fmt.Sprintf("%s: missing required id, slug, or name", label))
			continue
		}
		if seenSlugs[g.Slug] {
			failures = append(failures, fmt.Sprintf("%s: duplicate slug %q", label, g.Slug))
		}
		seenSlugs[g.Slug] = true

		if strings.TrimSpace(g.GameType) == "" {
			failures = append(failures, fmt.Sprintf("%s (%s): missing game_type archetype", label, g.Slug))
		}
		if strings.TrimSpace(g.Status) == "" {
			failures = append(failures, fmt.Sprintf("%s (%s): missing status", label, g.Slug))
		}
		if strings.TrimSpace(g.BackendAdoc) == "" {
			failures = append(failures, fmt.Sprintf("%s (%s): missing backend_adoc", label, g.Slug))
		} else if !FileExists(filepath.Join(agentsDir, "games", filepath.FromSlash(g.BackendAdoc))) {
			failures = append(failures, fmt.Sprintf("%s (%s): missing backend file games/%s", label, g.Slug, g.BackendAdoc))
		}
		if strings.TrimSpace(g.FrontendMD) == "" {
			failures = append(failures, fmt.Sprintf("%s (%s): missing frontend_md", label, g.Slug))
		} else if !FileExists(filepath.Join(agentsDir, "games", filepath.FromSlash(g.FrontendMD))) {
			failures = append(failures, fmt.Sprintf("%s (%s): missing frontend file games/%s", label, g.Slug, g.FrontendMD))
		}
	}

	return len(reg.Games), failures
}

// RunGamesList prints a concise catalog of every registered game to w.
//
// ### For Architects, Operators & Non-Programmers:
// Shows each game's slug, archetype, status, variants, and seed formula on one
// compact screen for instant partner or solo play.
//
// ### For Systems Programmers & Engine Architects:
// Driven dynamically from `LoadGamesRegistry(agentsDir)`.
func RunGamesList(agentsDir string, w io.Writer) error {
	reg, err := LoadGamesRegistry(agentsDir)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "=== CPI-SI LIVING GAMES (%d active in games/registry.toml) ===\n", len(reg.Games)); err != nil {
		return err
	}
	for _, g := range reg.Games {
		modes := strings.Join(g.PlayModes, ",")
		if modes == "" {
			modes = "unspecified"
		}
		if _, err := fmt.Fprintf(
			w,
			"- %-16s | %-23s | %-15s | modes=[%s] | variants=%d\n  seed: %s\n",
			g.Slug,
			g.GameType,
			g.Status,
			modes,
			len(g.Variants),
			g.Seed,
		); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintln(w, "RUN: cpi-si games --card <slug> | --proof-sheet <slug> | --scale <dir> | --check")
	return err
}

// RunGameCard prints a live pocket Play Card for slug directly from registry.toml.
//
// ### For Architects, Operators & Non-Programmers:
// Puts the Board, Pieces, Universal Rules, Variants, and canon files on the
// workbench in under a second for `partner_live` or `solo_mental` play.
//
// ### For Systems Programmers & Engine Architects:
// Returns an explicit error listing valid slugs when slug is not found.
func RunGameCard(agentsDir, slug string, w io.Writer) error {
	reg, g, err := findGameBySlug(agentsDir, slug)
	if err != nil {
		return err
	}
	_ = reg

	if _, err := fmt.Fprintf(w, "=== PLAY CARD: %s (%s) ===\n", g.Name, g.Slug); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "ID:     %s | TYPE: %s | STATUS: %s | SESSIONS: %d\n", g.ID, g.GameType, g.Status, g.SessionsPlayed); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "SEED:   %s\nBOARD:  %s\n", g.Seed, g.Board); err != nil {
		return err
	}
	if len(g.Pieces) > 0 {
		if _, err := fmt.Fprintf(w, "PIECES: %s\n", strings.Join(g.Pieces, " | ")); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(w, "UNIVERSAL RULES:"); err != nil {
		return err
	}
	for _, r := range g.UniversalRules {
		if _, err := fmt.Fprintf(w, "  %s\n", r); err != nil {
			return err
		}
	}
	if len(g.Variants) > 0 {
		if _, err := fmt.Fprintf(w, "VARIANTS: %s\n", strings.Join(g.Variants, ", ")); err != nil {
			return err
		}
	}
	_, err = fmt.Fprintf(w, "CANON:  games/%s <-> games/%s\n", g.BackendAdoc, g.FrontendMD)
	return err
}

// RunGameProofSheet prints a ready 5-Block Proof Sheet skeleton seeded by slug.
//
// ### For Architects, Operators & Non-Programmers:
// Prepares all 5 deductive blocks (Metadata -> Axioms -> Theorems -> A.1..A.5
// Proof Sheet -> Closing Statement + Reflection on how the proof was reached).
//
// ### For Systems Programmers & Engine Architects:
// Zero-alloc template projection sourced directly from live `GameEntry` fields.
func RunGameProofSheet(agentsDir, slug string, w io.Writer) error {
	_, g, err := findGameBySlug(agentsDir, slug)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(
		w,
		"=== 5-BLOCK PROOF SHEET SKELETON: %s ===\n"+
			"BLOCK 1 (METADATA) : @game=%s | @type=%s | @canon=games/%s\n"+
			"BLOCK 2 (AXIOMS)   : Board   = %s\n"+
			"                     Seed    = %s\n"+
			"BLOCK 3 (THEOREMS) : Pieces  = %s\n"+
			"                     Rules   = %d universal laws | Variants = %s\n"+
			"BLOCK 4 (AUDIT)    : A.1 VERIFY | A.2 VALIDATE | A.3 ASSERT | A.4 EMERGE\n"+
			"                     A.5 PROOF SHEET -> Validity (+1/0/-1) vs Soundness (0:CATCH/+1:CLEAR)\n"+
			"BLOCK 5 (CLOSING)  : Statement (throw cleanly, no trailing approval check)\n"+
			"                     + Reflection (how stumbles, rollbacks & tools forged this proof)\n",
		g.Name,
		g.Slug,
		g.GameType,
		g.BackendAdoc,
		g.Board,
		g.Seed,
		strings.Join(g.Pieces, " & "),
		len(g.UniversalRules),
		strings.Join(g.Variants, ", "),
	)
	return err
}

func findGameBySlug(agentsDir, slug string) (*GamesRegistry, *GameEntry, error) {
	reg, err := LoadGamesRegistry(agentsDir)
	if err != nil {
		return nil, nil, err
	}
	want := strings.TrimSpace(slug)
	var valid []string
	for i := range reg.Games {
		valid = append(valid, reg.Games[i].Slug)
		if reg.Games[i].Slug == want {
			return reg, &reg.Games[i], nil
		}
	}
	return nil, nil, fmt.Errorf("unknown game slug %q (registered: %s)", slug, strings.Join(valid, ", "))
}

// MeasureJustScale counts top-level rooms of targetDir on the Just Scale.
//
// ### For Architects, Operators & Non-Programmers:
// Measures active engineered rooms vs. static Scripture corpora cleanly in
// milliseconds so `Great and Small` compares real files and lines, never guess.
//
// ### For Systems Programmers & Engine Architects:
// Excludes `.git`, `target`, `build`, `node_modules`, `__pycache__`; detects
// `bedrock/scripture` subtrees and counts their files/bytes via Stat without
// line-scanning tens of thousands of verse files.
func MeasureJustScale(targetDir string) (*ScaleReport, error) {
	absTarget, err := filepath.Abs(targetDir)
	if err != nil {
		return nil, fmt.Errorf("resolve scale target: %w", err)
	}
	info, err := os.Stat(absTarget)
	if err != nil {
		return nil, fmt.Errorf("stat scale target %q: %w", absTarget, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scale target %q is not a directory", absTarget)
	}

	entries, err := os.ReadDir(absTarget)
	if err != nil {
		return nil, err
	}

	rep := &ScaleReport{TargetDir: absTarget}
	rootLoose := ScaleRoom{Name: "(root_files)"}

	for _, ent := range entries {
		name := ent.Name()
		if isScaleSkippedDir(name) {
			continue
		}
		full := filepath.Join(absTarget, name)
		if !ent.IsDir() {
			fInfo, err := ent.Info()
			if err != nil {
				continue
			}
			lnCount, err := countFileLinesStream(full)
			if err != nil {
				continue
			}
			rootLoose.Files++
			rootLoose.Lines += lnCount
			rootLoose.Bytes += fInfo.Size()
			continue
		}

		active := ScaleRoom{Name: name}
		bedrock := ScaleRoom{Name: name + "/bedrock/scripture", IsBedrockCorpus: true}

		walkErr := filepath.WalkDir(full, func(path string, d fs.DirEntry, wErr error) error {
			if wErr != nil {
				return wErr
			}
			rel, rErr := filepath.Rel(full, path)
			if rErr != nil {
				return rErr
			}
			relSlash := filepath.ToSlash(rel)
			if d.IsDir() {
				if isScaleSkippedDir(d.Name()) {
					return filepath.SkipDir
				}
				if relSlash == "bedrock/scripture" {
					fCount, bTotal, sErr := fastStatSubtree(path)
					if sErr == nil {
						bedrock.Files += fCount
						bedrock.Bytes += bTotal
					}
					return filepath.SkipDir
				}
				return nil
			}
			fInfo, iErr := d.Info()
			if iErr != nil {
				return nil
			}
			lnCount, lErr := countFileLinesStream(path)
			if lErr != nil {
				return nil
			}
			active.Files++
			active.Lines += lnCount
			active.Bytes += fInfo.Size()
			return nil
		})
		if walkErr != nil {
			return nil, walkErr
		}

		if active.Files > 0 {
			rep.ActiveRooms = append(rep.ActiveRooms, active)
			rep.ActiveFiles += active.Files
			rep.ActiveLines += active.Lines
			rep.ActiveBytes += active.Bytes
		}
		if bedrock.Files > 0 {
			rep.BedrockRooms = append(rep.BedrockRooms, bedrock)
		}
	}

	if rootLoose.Files > 0 {
		rep.ActiveRooms = append(rep.ActiveRooms, rootLoose)
		rep.ActiveFiles += rootLoose.Files
		rep.ActiveLines += rootLoose.Lines
		rep.ActiveBytes += rootLoose.Bytes
	}

	sort.Slice(rep.ActiveRooms, func(i, j int) bool {
		if rep.ActiveRooms[i].Lines != rep.ActiveRooms[j].Lines {
			return rep.ActiveRooms[i].Lines > rep.ActiveRooms[j].Lines
		}
		return rep.ActiveRooms[i].Name < rep.ActiveRooms[j].Name
	})
	sort.Slice(rep.BedrockRooms, func(i, j int) bool {
		return rep.BedrockRooms[i].Name < rep.BedrockRooms[j].Name
	})

	rep.TotalFiles = rep.ActiveFiles
	rep.TotalLines = rep.ActiveLines
	rep.TotalBytes = rep.ActiveBytes
	for _, b := range rep.BedrockRooms {
		rep.TotalFiles += b.Files
		rep.TotalBytes += b.Bytes
	}

	return rep, nil
}

// RunGameScale measures targetDir and prints a `Great and Small` Just Scale table.
//
// ### For Architects, Operators & Non-Programmers:
// Prints exact `%` line shares across active rooms (`docs/`, `.agents/`,
// `Track 0`, `Track 7`, `cmake/`, `.cargo/`) and summarizes static Scripture
// bedrock separately so nobody mistakes a small door for a great library.
//
// ### For Systems Programmers & Engine Architects:
// Thin stream writer over `MeasureJustScale`.
func RunGameScale(targetDir string, w io.Writer) error {
	rep, err := MeasureJustScale(targetDir)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "=== GREAT AND SMALL :: JUST SCALE (%s) ===\n", rep.TargetDir); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "ACTIVE_ENGINEERED_ROOMS (excl. .git/target/build & static bedrock/scripture):"); err != nil {
		return err
	}
	for _, r := range rep.ActiveRooms {
		pct := 0.0
		if rep.ActiveLines > 0 {
			pct = float64(r.Lines) * 100.0 / float64(rep.ActiveLines)
		}
		if _, err := fmt.Fprintf(
			w,
			"  - %-52s | files=%4d | lines=%8d (%5.1f%%) | bytes=%9d\n",
			r.Name,
			r.Files,
			r.Lines,
			pct,
			r.Bytes,
		); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(
		w,
		"ACTIVE_TOTAL: files=%d | lines=%d | bytes=%d\n",
		rep.ActiveFiles,
		rep.ActiveLines,
		rep.ActiveBytes,
	); err != nil {
		return err
	}
	if len(rep.BedrockRooms) > 0 {
		if _, err := fmt.Fprintln(w, "STATIC_BEDROCK_CORPORA (fast Stat-only; damped from line ratio):"); err != nil {
			return err
		}
		for _, b := range rep.BedrockRooms {
			if _, err := fmt.Fprintf(w, "  - %-52s | files=%5d | bytes=%10d\n", b.Name, b.Files, b.Bytes); err != nil {
				return err
			}
		}
	}
	_, err = fmt.Fprintf(w, "WHOLE_HOUSE_FOOTPRINT: total_files=%d | total_bytes=%d\n", rep.TotalFiles, rep.TotalBytes)
	return err
}

func isScaleSkippedDir(name string) bool {
	switch name {
	case ".git", "target", "build", "node_modules", "__pycache__":
		return true
	default:
		return false
	}
}

func fastStatSubtree(root string) (int, int64, error) {
	files := 0
	var bytesTotal int64
	err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, wErr error) error {
		if wErr != nil {
			return wErr
		}
		if d.IsDir() {
			if isScaleSkippedDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		files++
		bytesTotal += info.Size()
		return nil
	})
	return files, bytesTotal, err
}

func countFileLinesStream(path string) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer func() { _ = f.Close() }()

	buf := make([]byte, scaleReadBufferBytes)
	var lines int64
	var lastByte byte
	var sawAny bool

	for {
		n, rErr := f.Read(buf)
		if n > 0 {
			sawAny = true
			lastByte = buf[n-1]
			for _, b := range buf[:n] {
				if b == '\n' {
					lines++
				}
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			return lines, rErr
		}
	}
	if sawAny && lastByte != '\n' {
		lines++
	}
	return lines, nil
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Living CPI-SI Games & Just-Scale Telemetry
// Module:        cog.agent.tools.cpi_si_cli.games
// Mission:       4-section self-audit proving registry, cards, scale & parity.
// =============================================================================

// PreflightGames executes a 4-section pre-flight self-audit for substrate/games.
//
// @triggers tests/unit/substrate/games_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Builds an isolated temp `.agents/games/` + mock codebase with `bedrock/scripture`,
// proves list/card/scale/proof-sheet/audit work cleanly, and verifies errors catch.
//
// ### For Systems Programmers & Engine Architects:
// Covers Always Pass, Never Fail, Scale/Bedrock Damping, and 3rd-game Emergence.
func PreflightGames() CheckResult {
	const check = "games_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-games-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDGames, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	mustWrite := func(rel, body string) {
		p := filepath.Join(tmp, filepath.FromSlash(rel))
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte(body), 0o644)
	}

	regTOML := `# test games registry
[schema]
game_count = 2

[[games]]
id = "game.001.test_one"
slug = "test_one"
name = "Test One"
game_type = "single_law_board"
status = "ACTIVE_PLAYABLE"
play_modes = ["partner_live"]
seed = "( a =: b ) <=> ( c =: d )"
board = "Board One"
pieces = ["< A >"]
universal_rules = ["Rule 1"]
variants = ["canonical"]
backend_adoc = "test_one.adoc"
frontend_md = "test_one.md"

[[games]]
id = "game.002.test_two"
slug = "test_two"
name = "Test Two"
game_type = "multi_rule_variant_board"
status = "ACTIVE_PLAYABLE"
play_modes = ["partner_live", "solo_mental"]
seed = "seed 2"
board = "Board Two"
pieces = ["< Whole >", "[ Piece ]"]
universal_rules = [
  """\
Rule A: wrapped \
cleanly.""",
]
variants = ["audit_seat_flip", "pull_rebuild"]
backend_adoc = "test_two.adoc"
frontend_md = "test_two.md"

[audit]
expected_game_count = 2
require_adoc_md_pair = true
`
	mustWrite("games/registry.toml", regTOML)
	mustWrite("games/test_one.adoc", "= Test One\n")
	mustWrite("games/test_one.md", "# Test One\n")
	mustWrite("games/test_two.adoc", "= Test Two\n")
	mustWrite("games/test_two.md", "# Test Two\n")

	// Micro Check 1 (Always Pass): Audit, list, card & proof-sheet pass cleanly.
	cnt, fails := AuditGamesRegistry(tmp)
	if cnt != 2 || len(fails) > 0 {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 1 audit failed: cnt=%d fails=%v", cnt, fails))
	}
	var out strings.Builder
	if err := RunGamesList(tmp, &out); err != nil || !strings.Contains(out.String(), "test_two") {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 1 list failed: %v", err))
	}
	out.Reset()
	if err := RunGameCard(tmp, "test_two", &out); err != nil || !strings.Contains(out.String(), "Rule A: wrapped cleanly.") {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 1 card failed: %v out=%s", err, out.String()))
	}
	out.Reset()
	if err := RunGameProofSheet(tmp, "test_one", &out); err != nil || !strings.Contains(out.String(), "BLOCK 5 (CLOSING)") {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 1 proof-sheet failed: %v", err))
	}

	// Micro Check 2 (Never Fail): Unknown slug fails cleanly & python3 gate caught.
	out.Reset()
	if err := RunGameCard(tmp, "bogus", &out); err == nil {
		return CheckFail(SeverityCritical, ModuleIDGames, check, "Sec 2 unknown slug did not fail")
	}
	mustWrite("games/registry.toml", regTOML+"\n[audit.gates]\ntoml_parse = \"python3 -c 'pass'\"\n")
	_, pyFails := AuditGamesRegistry(tmp)
	if len(pyFails) == 0 {
		return CheckFail(SeverityCritical, ModuleIDGames, check, "Sec 2 python3 gate went undetected")
	}

	// Micro Check 3 (Invariants): MeasureJustScale separates bedrock/scripture cleanly.
	repoTmp := filepath.Join(tmp, "repo")
	_ = os.MkdirAll(filepath.Join(repoTmp, "docs"), 0o755)
	_ = os.MkdirAll(filepath.Join(repoTmp, "track3", "bedrock", "scripture"), 0o755)
	_ = os.WriteFile(filepath.Join(repoTmp, "docs", "intro.md"), []byte("a\nb\nc\n"), 0o644)
	_ = os.WriteFile(filepath.Join(repoTmp, "track3", "bedrock", "scripture", "verse.txt"), []byte("1\n2\n3\n4\n5\n"), 0o644)
	sRep, err := MeasureJustScale(repoTmp)
	if err != nil || sRep.ActiveLines != 3 || len(sRep.BedrockRooms) != 1 || sRep.BedrockRooms[0].Files != 1 {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 3 bedrock damping failed: err=%v rep=%+v", err, sRep))
	}

	// Micro Check 4 (Emergence): Adding a 3rd game dynamically appears with 0 code changes.
	reg3 := strings.ReplaceAll(regTOML, "game_count = 2", "game_count = 3")
	reg3 = strings.ReplaceAll(reg3, "expected_game_count = 2", "expected_game_count = 3")
	reg3 += "\n[[games]]\nid = \"game.003.dyn\"\nslug = \"dyn\"\nname = \"Dyn\"\ngame_type = \"single_law_board\"\nstatus = \"ACTIVE_PLAYABLE\"\nbackend_adoc = \"dyn.adoc\"\nfrontend_md = \"dyn.md\"\n"
	mustWrite("games/registry.toml", reg3)
	mustWrite("games/dyn.adoc", "= Dyn\n")
	mustWrite("games/dyn.md", "# Dyn\n")
	cnt3, fails3 := AuditGamesRegistry(tmp)
	if cnt3 != 3 || len(fails3) > 0 {
		return CheckFail(SeverityCritical, ModuleIDGames, check, fmt.Sprintf("Sec 4 dynamic 3rd game failed: cnt=%d fails=%v", cnt3, fails3))
	}

	return CheckPass(ModuleIDGames, check, "Games registry decoder, Play Cards, Just Scale & 1:1 parity passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Living CPI-SI Games & Just-Scale Telemetry
// Module:        cog.agent.tools.cpi_si_cli.games
// Mission:       Expose synchronous readiness predicate for substrate/games.
// =============================================================================

// IsGamesReady reports whether substrate/games passes its 4-section self-audit.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms games registry loading, Play Cards, and Just-Scale audits are ready.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightGames().IsPass()`.
func IsGamesReady() bool {
	return PreflightGames().IsPass()
}

// End of substrate/games.go
