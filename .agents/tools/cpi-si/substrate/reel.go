// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/reel.go
// @id            cog.agent.tools.cpi_si_cli.reel
// @layer         Layer 2: Operational Tooling (4-Directional Scene-Reel Chassis)
// @archetype     scene_reel_memory | bounded_baton_state_machine
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-12-03
// @updated       2026-12-03
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Enforce Scene Priority (-1/0/+1/NULL), Batons, Ownership & Cycles
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | 5-Block JSON + 3-color cycle detector
// @scale         O(V+E) DFS dependency validation + O(N_scenes) baton transitions
// @seams         in: substrate/types, substrate/signals | used_by: boot, cli
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. No-Registry Law: persists inside scratchpads/active/.
//                3. Zero dependency cycles (`ERR_CYCLE_LOCK`).
//                4. Strict <= Current_Scene baton frontier (`ERR_PAST_FRONTIER`).
//                5. Enforces ownership boundaries (`ERR_OWNERSHIP_BOUNDARY`) &
//                   compile vs. executable mutability (`ERR_EXECUTABLE_IMMUTABLE`).
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Moves the 4-directional Scene-Reel execution chassis out of fragile
//   prose summaries into verified Go code inside `tools/cpi-si/`.
//
//   ### For Architects, Operators & Non-Programmers:
//   Tracks which scenes on a loaded tape are sunk (`-1`), level (`0`), popped
//   into active focus (`+1`), or sealed (`NULL`), who owns each scene
//   (`operator`, `cpi-si`, `duo`), whether the tape is compiling or locked as
//   an executable, and ensures concluding scenes pop overlapping sunk scopes.
//
//   ### For Systems Programmers & Engine Architects:
//   Implements deterministic validation (`ValidateReel`), cycle detection, open
//   `DING` seal gating via `HasOpenDingsForScene`, and compact `boot` rendering.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Priority/Mode Sentinels & Scene-Reel Contracts )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Scene-Reel Memory & Control Chassis
// Module:        cog.agent.tools.cpi_si_cli.reel
// Mission:       Enforce tape frontier, cycles, ownership, and baton passing.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package signals) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Priority Levels, Modes, Ownership & Error Codes
// -----------------------------------------------------------------------------

const (
	// ModuleIDReel is the logical identifier for substrate/reel.
	ModuleIDReel = "cog.agent.tools.cpi_si_cli.reel"

	// DefaultReelRelPath lives in scratchpads/active/ per No-Registry Law.
	DefaultReelRelPath = "scratchpads/active/active_reel.json"

	PrioritySunk   = -1
	PriorityLevel  = 0
	PriorityPopped = 1

	ReelStateSunk   = "-1"
	ReelStateLevel  = "0"
	ReelStatePopped = "+1"
	ReelStateSealed = "NULL"

	ReelModeCompile    = "compile"
	ReelModeExecutable = "executable"

	OwnerOperator = "operator"
	OwnerCPISI    = "cpi-si"
	OwnerDuo      = "duo"

	BatonPush = "push"
	BatonPull = "pull"
	BatonHold = "hold"

	ErrCycleLock           = "ERR_CYCLE_LOCK"
	ErrPastFrontier        = "ERR_PAST_FRONTIER"
	ErrOwnershipBoundary   = "ERR_OWNERSHIP_BOUNDARY"
	ErrExecutableImmutable = "ERR_EXECUTABLE_IMMUTABLE"
	ErrOpenDings           = "ERR_OPEN_DINGS"
	ErrHindsightIncomplete = "ERR_HINDSIGHT_INCOMPLETE"
)

// -----------------------------------------------------------------------------
// Sub-Assembly 2.2: Public Scene-Reel Structures & CLI Options
// -----------------------------------------------------------------------------

// ReelScene describes one scene frame on the loaded tape.
//
// ### For Architects, Operators & Non-Programmers:
// Holds who owns the scene (`operator`, `cpi-si`, `duo`), its reel state
// (`-1` sunk, `0` level, `+1` popped, `NULL` sealed), scope tags, dependencies,
// vertical lenses riding above it, and climbable internal micro-ladder rungs.
//
// ### For Systems Programmers & Engine Architects:
// Serialized in slice order inside `ReelDoc.Block3.Scenes`.
type ReelScene struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Owner          string   `json:"owner"`
	State          string   `json:"state"`
	Scope          []string `json:"scope,omitempty"`
	DependsOn      []string `json:"depends_on,omitempty"`
	VerticalLenses []string `json:"vertical_lenses,omitempty"`
	LadderRungs    []string `json:"ladder_rungs,omitempty"`
	Pass2Checked   bool     `json:"pass2_checked"`
	Notes          string   `json:"notes,omitempty"`
}

// ReelBaton tracks an active execution/attention baton on the tape.
//
// ### For Architects, Operators & Non-Programmers:
// Shows where an actor's attention baton is currently sitting (`push`, `pull`,
// or `hold`), clamped strictly within `Current_Scene`.
//
// ### For Systems Programmers & Engine Architects:
// Validated against `sceneIdx[CurrentScene]` by `ValidateReel`.
type ReelBaton struct {
	ID        string   `json:"id"`
	Actor     string   `json:"actor"`
	SceneID   string   `json:"scene_id"`
	Direction string   `json:"direction"`
	Scope     []string `json:"scope,omitempty"`
}

// ReelDoc wraps scenes and batons in a compliant Rev-5 5-Block JSON document.
//
// ### For Architects, Operators & Non-Programmers:
// Keeps tape mode (`compile` vs. `executable`) and frontier (`current_scene`)
// inspectable cleanly from disk across compactions or cold restarts.
//
// ### For Systems Programmers & Engine Architects:
// Satisfies `cpi-si audit` 5-Block JSON validation automatically.
type ReelDoc struct {
	Block1 map[string]any `json:"block_1_metadata"`
	Block2 struct {
		TapeID       string `json:"tape_id"`
		Mode         string `json:"mode"`
		CurrentScene string `json:"current_scene"`
		Updated      string `json:"updated"`
	} `json:"block_2_opening"`
	Block3 struct {
		Scenes []ReelScene `json:"scenes"`
		Batons []ReelBaton `json:"batons"`
	} `json:"block_3_body"`
	Block4 map[string]any `json:"block_4_audit"`
	Block5 map[string]any `json:"block_5_closing"`
}

// ReelOptions configures `cpi-si reel` CLI invocations.
//
// ### For Architects, Operators & Non-Programmers:
// Supports inspecting, validating (`--check`), initializing, popping, sinking,
// sealing, pulling, and pushing batons safely.
//
// ### For Systems Programmers & Engine Architects:
// Consumed by `RunReel` via `cli.go` `runReelCmd`.
type ReelOptions struct {
	File        string
	SignalsFile string
	Init        bool
	Check       bool
	Status      bool
	PopID       string
	SinkID      string
	SealID      string
	PullBatonID string
	PushBatonID string
	TargetScene string
	Actor       string
	Scope       string
	Rungs       string
	Pass2       bool
	Mode        string
	LockExec    bool
	ExportTape  bool
	OutPath     string
}

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Structural Validation, Ownership/Compile Guards & Baton Transitions )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Scene-Reel Memory & Control Chassis
// Module:        cog.agent.tools.cpi_si_cli.reel
// Mission:       Validate reel invariants and perform safe baton/scene updates.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Constructor, I/O & Graph/Frontier Invariants
// -----------------------------------------------------------------------------

// NewReelDoc initializes a baseline 5-Block compile-mode Scene-Reel document.
//
// ### For Architects, Operators & Non-Programmers:
// Creates a valid starting tape anchored at `currentScene`.
//
// ### For Systems Programmers & Engine Architects:
// Embeds standard Block 1..5 metadata keys cleanly.
func NewReelDoc(tapeID, mode, currentScene string, scenes []ReelScene, batons []ReelBaton) ReelDoc {
	var doc ReelDoc
	today := time.Now().Format("2006-01-02")
	doc.Block1 = map[string]any{
		"project":       "OmniCode Framework",
		"file":          ".agents/" + DefaultReelRelPath,
		"id":            "cog.agent.scratchpad.active_reel",
		"version":       "0.1.3-dev",
		"interface_rev": "Rev 5",
		"created":       today,
		"updated":       today,
	}
	doc.Block2.TapeID = tapeID
	doc.Block2.Mode = mode
	doc.Block2.CurrentScene = currentScene
	doc.Block2.Updated = today
	doc.Block3.Scenes = append([]ReelScene(nil), scenes...)
	doc.Block3.Batons = append([]ReelBaton(nil), batons...)
	doc.Block4 = map[string]any{
		"laws": []string{
			"Zero dependency cycles (ERR_CYCLE_LOCK).",
			"No baton past Current_Scene (ERR_PAST_FRONTIER).",
			"Ownership and executable immutability strictly enforced.",
		},
	}
	doc.Block5 = map[string]any{
		"posture": "CLEAR:AWAIT",
	}
	return doc
}

// LoadReel reads and validates a Scene-Reel JSON document from disk.
//
// ### For Architects, Operators & Non-Programmers:
// Fails immediately if any dependency cycle, broken owner, or out-of-bounds
// baton sits inside the loaded file.
//
// ### For Systems Programmers & Engine Architects:
// Pairs JSON unmarshaling with `ValidateReel`.
func LoadReel(path string) (ReelDoc, error) {
	var doc ReelDoc
	if err := readJSONFile(path, &doc); err != nil {
		return ReelDoc{}, err
	}
	if errs := ValidateReel(doc); len(errs) > 0 {
		return ReelDoc{}, fmt.Errorf("invalid reel: %s", strings.Join(errs, "; "))
	}
	return doc, nil
}

// SaveReel validates and writes doc as indented Rev-5 5-Block JSON.
//
// ### For Architects, Operators & Non-Programmers:
// Ensures no invalid state transition is ever persisted to disk.
//
// ### For Systems Programmers & Engine Architects:
// Re-runs `ValidateReel` as a mandatory pre-write invariant gate.
func SaveReel(path string, doc ReelDoc) error {
	if errs := ValidateReel(doc); len(errs) > 0 {
		return fmt.Errorf("refusing to save invalid reel: %s", strings.Join(errs, "; "))
	}
	today := time.Now().Format("2006-01-02")
	doc.Block2.Updated = today
	if doc.Block1 != nil {
		doc.Block1["updated"] = today
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// ValidateReel checks tape mode, scene states, owners, frontier, and cycles.
//
// ### For Architects, Operators & Non-Programmers:
// Guarantees the tape has zero infinite `A <-> B` loops and zero batons
// pretending to operate past `Current_Scene`.
//
// ### For Systems Programmers & Engine Architects:
// Executes O(V+E) 3-color DFS across `DependsOn` edges plus linear frontier
// index bounds verification.
func ValidateReel(doc ReelDoc) []string {
	var fails []string
	if doc.Block2.Mode != ReelModeCompile && doc.Block2.Mode != ReelModeExecutable {
		fails = append(fails, fmt.Sprintf("invalid mode %q (want %q or %q)", doc.Block2.Mode, ReelModeCompile, ReelModeExecutable))
	}
	if len(doc.Block3.Scenes) == 0 {
		fails = append(fails, "tape has zero scenes loaded")
		return fails
	}

	idxMap := make(map[string]int, len(doc.Block3.Scenes))
	for i, s := range doc.Block3.Scenes {
		if strings.TrimSpace(s.ID) == "" {
			fails = append(fails, fmt.Sprintf("scene[%d] missing id", i))
			continue
		}
		if _, dup := idxMap[s.ID]; dup {
			fails = append(fails, fmt.Sprintf("duplicate scene id %q", s.ID))
		}
		idxMap[s.ID] = i
		if !isValidOwner(s.Owner) {
			fails = append(fails, fmt.Sprintf("scene %s invalid owner %q", s.ID, s.Owner))
		}
		if !isValidReelState(s.State) {
			fails = append(fails, fmt.Sprintf("scene %s invalid state %q", s.ID, s.State))
		}
	}

	frontierIdx, ok := idxMap[doc.Block2.CurrentScene]
	if !ok {
		fails = append(fails, fmt.Sprintf("current_scene %q not on loaded tape", doc.Block2.CurrentScene))
	}

	// Dependency validity & 3-color cycle detection (0=unvisited, 1=visiting, 2=done).
	deps := make(map[string][]string, len(doc.Block3.Scenes))
	for _, s := range doc.Block3.Scenes {
		for _, dep := range s.DependsOn {
			if _, exists := idxMap[dep]; !exists {
				fails = append(fails, fmt.Sprintf("scene %s depends_on unknown scene %q", s.ID, dep))
			}
			deps[s.ID] = append(deps[s.ID], dep)
		}
	}
	color := make(map[string]int, len(doc.Block3.Scenes))
	cycleReported := false
	var dfs func(id string)
	dfs = func(id string) {
		color[id] = 1
		for _, dep := range deps[id] {
			if color[dep] == 1 && !cycleReported {
				fails = append(fails, fmt.Sprintf("%s: circular dependency involving %s <-> %s", ErrCycleLock, id, dep))
				cycleReported = true
				return
			}
			if color[dep] == 0 {
				dfs(dep)
			}
		}
		color[id] = 2
	}
	for _, s := range doc.Block3.Scenes {
		if color[s.ID] == 0 {
			dfs(s.ID)
		}
	}

	batonSeen := make(map[string]bool)
	for _, b := range doc.Block3.Batons {
		if strings.TrimSpace(b.ID) == "" {
			fails = append(fails, "baton missing id")
		}
		if batonSeen[b.ID] {
			fails = append(fails, fmt.Sprintf("duplicate baton id %q", b.ID))
		}
		batonSeen[b.ID] = true
		if !isValidOwner(b.Actor) {
			fails = append(fails, fmt.Sprintf("baton %s invalid actor %q", b.ID, b.Actor))
		}
		if b.Direction != BatonPush && b.Direction != BatonPull && b.Direction != BatonHold {
			fails = append(fails, fmt.Sprintf("baton %s invalid direction %q", b.ID, b.Direction))
		}
		bIdx, bOK := idxMap[b.SceneID]
		if !bOK {
			fails = append(fails, fmt.Sprintf("%s: baton %s references unloaded scene %q", ErrPastFrontier, b.ID, b.SceneID))
		} else if ok && bIdx > frontierIdx {
			fails = append(fails, fmt.Sprintf("%s: baton %s at scene %q lies past current_scene %q", ErrPastFrontier, b.ID, b.SceneID, doc.Block2.CurrentScene))
		}
	}

	return fails
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Ownership, Compile/Executable & Conclusion Transitions
// -----------------------------------------------------------------------------

// PopScene brings sceneID into `+1` popped focus respecting ownership & mode.
//
// ### For Architects, Operators & Non-Programmers:
// Elevates a sunk or level scene back into foreground focus when legally owned
// (and inside `compile` mode if upstream behind `Current_Scene`).
//
// ### For Systems Programmers & Engine Architects:
// Rejects unauthorized cross-owner writes and frozen executable backpatches.
func PopScene(doc *ReelDoc, sceneID, actor string) error {
	s, err := findSceneForMutation(doc, sceneID, actor)
	if err != nil {
		return err
	}
	s.State = ReelStatePopped
	return nil
}

// SinkScene benches sceneID to `-1` while keeping its scope intact.
//
// ### For Architects, Operators & Non-Programmers:
// Freezes work in the background rather than forgetting it; concluding downstream
// scenes whose scope overlaps can pop it back to level automatically.
//
// ### For Systems Programmers & Engine Architects:
// Enforces ownership and executable immutability via `findSceneForMutation`.
func SinkScene(doc *ReelDoc, sceneID, actor string) error {
	s, err := findSceneForMutation(doc, sceneID, actor)
	if err != nil {
		return err
	}
	s.State = ReelStateSunk
	return nil
}

// SealScene seals sceneID (`NULL`) and pops overlapping sunk scenes (`-1 -> 0`).
//
// ### For Architects, Operators & Non-Programmers:
// Refuses to seal a scene if open `[!DING]` alarms still exist for it in
// signalsPath, and naturally returns matching sunk scenes back to level `0`.
//
// ### For Systems Programmers & Engine Architects:
// Returns slice of auto-popped scene IDs (`-1 -> 0`) cleanly alongside error.
func SealScene(doc *ReelDoc, sceneID, actor string, closingScope []string, signalsPath string) ([]string, error) {
	s, err := findSceneForMutation(doc, sceneID, actor)
	if err != nil {
		return nil, err
	}
	openDings, err := HasOpenDingsForScene(signalsPath, sceneID)
	if err != nil {
		return nil, fmt.Errorf("check open dings: %w", err)
	}
	if openDings > 0 {
		return nil, fmt.Errorf("%s: scene %s has %d unresolved OPEN ding(s)", ErrOpenDings, sceneID, openDings)
	}

	s.State = ReelStateSealed
	effectiveScope := cleanNonEmptySlice(closingScope)
	if len(effectiveScope) == 0 {
		effectiveScope = cleanNonEmptySlice(s.Scope)
	}

	var popped []string
	if len(effectiveScope) > 0 {
		scopeSet := make(map[string]bool, len(effectiveScope))
		for _, sc := range effectiveScope {
			scopeSet[strings.ToLower(sc)] = true
		}
		for i := range doc.Block3.Scenes {
			cand := &doc.Block3.Scenes[i]
			if cand.ID == sceneID || cand.State != ReelStateSunk {
				continue
			}
			for _, sc := range cand.Scope {
				if scopeSet[strings.ToLower(strings.TrimSpace(sc))] {
					cand.State = ReelStateLevel
					popped = append(popped, cand.ID)
					break
				}
			}
		}
	}
	return popped, nil
}

// PullBaton pulls a baton backward (`<--`) onto an upstream loaded scene.
//
// ### For Architects, Operators & Non-Programmers:
// Enables compile-mode backpatching (`C -> A`) to revisit an earlier scene
// safely while rejecting retroactive rewinds on locked `executable` tapes.
//
// ### For Systems Programmers & Engine Architects:
// Requires target index `<=` current baton index and `Mode == compile`.
func PullBaton(doc *ReelDoc, batonID, targetSceneID string) error {
	if doc.Block2.Mode != ReelModeCompile {
		return fmt.Errorf("%s: cannot pull baton %s backward in %s mode", ErrExecutableImmutable, batonID, doc.Block2.Mode)
	}
	idxMap := buildSceneIndex(doc)
	tIdx, ok := idxMap[targetSceneID]
	if !ok {
		return fmt.Errorf("%s: target scene %q not on loaded tape", ErrPastFrontier, targetSceneID)
	}
	fIdx := idxMap[doc.Block2.CurrentScene]
	if tIdx > fIdx {
		return fmt.Errorf("%s: cannot move to %q beyond current_scene %q", ErrPastFrontier, targetSceneID, doc.Block2.CurrentScene)
	}
	b := findBaton(doc, batonID)
	if b == nil {
		return fmt.Errorf("baton %q not found", batonID)
	}
	if cIdx := idxMap[b.SceneID]; tIdx > cIdx {
		return fmt.Errorf("pull requires target %q (idx %d) <= baton current %q (idx %d)", targetSceneID, tIdx, b.SceneID, cIdx)
	}
	b.SceneID = targetSceneID
	b.Direction = BatonPull
	return nil
}

// PushBaton advances a baton forward (`-->`) up to Current_Scene.
//
// ### For Architects, Operators & Non-Programmers:
// Lets a pulled baton walk forward again cleanly across compiled scenes, while
// refusing to step past `Current_Scene` (`<= Current_Scene` law).
//
// ### For Systems Programmers & Engine Architects:
// Rejects targets ahead of `Current_Scene` with `ErrPastFrontier`.
func PushBaton(doc *ReelDoc, batonID, targetSceneID string) error {
	idxMap := buildSceneIndex(doc)
	tIdx, ok := idxMap[targetSceneID]
	if !ok {
		return fmt.Errorf("%s: target scene %q not on loaded tape", ErrPastFrontier, targetSceneID)
	}
	fIdx := idxMap[doc.Block2.CurrentScene]
	if tIdx > fIdx {
		return fmt.Errorf("%s: target %q exceeds current_scene %q", ErrPastFrontier, targetSceneID, doc.Block2.CurrentScene)
	}
	b := findBaton(doc, batonID)
	if b == nil {
		return fmt.Errorf("baton %q not found", batonID)
	}
	if cIdx := idxMap[b.SceneID]; tIdx < cIdx {
		return fmt.Errorf("push requires target %q (idx %d) >= baton current %q (idx %d)", targetSceneID, tIdx, b.SceneID, cIdx)
	}
	b.SceneID = targetSceneID
	b.Direction = BatonPush
	return nil
}

// SetSceneRungsInDoc stores ordered Micro ladder rungs on sceneID in doc.
//
// ### For Architects, Operators & Non-Programmers:
// Attaches the bidirectional climbable rungs (`--^` bottom-up / `--v` top-down)
// inside a single scene without introducing horizontal dependencies across scenes.
//
// ### For Systems Programmers & Engine Architects:
// Rejects frozen `executable` tapes (`ERR_EXECUTABLE_IMMUTABLE`), ownership
// breaches (`ERR_OWNERSHIP_BOUNDARY`), and empty rung slices.
func SetSceneRungsInDoc(doc *ReelDoc, sceneID, actor string, rungs []string) error {
	if doc.Block2.Mode == ReelModeExecutable {
		return fmt.Errorf("%s: cannot edit ladder rungs on scene %s in executable mode", ErrExecutableImmutable, sceneID)
	}
	cleaned := cleanNonEmptySlice(rungs)
	if len(cleaned) == 0 {
		return fmt.Errorf("at least one non-empty ladder rung required for scene %s", sceneID)
	}
	s, err := findSceneForMutation(doc, sceneID, actor)
	if err != nil {
		return err
	}
	s.LadderRungs = cleaned
	return nil
}

// SetSceneRungs loads default active_reel.json, sets ladder_rungs, and saves.
//
// ### For Architects, Operators & Non-Programmers:
// Convenience helper for assigning vertical micro rungs onto a scene in compile mode.
//
// ### For Systems Programmers & Engine Architects:
// Resolves default reel path inside `agentsDir` and enforces `SetSceneRungsInDoc`.
func SetSceneRungs(agentsDir, sceneID, actor string, rungs []string) (*ReelDoc, error) {
	target := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	doc, err := LoadReel(target)
	if err != nil {
		return nil, err
	}
	if err := SetSceneRungsInDoc(&doc, sceneID, actor, rungs); err != nil {
		return nil, err
	}
	if err := SaveReel(target, doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// LockReelExecutableInDoc enforces the Law of Hindsight to lock compile -> executable.
//
// ### For Architects, Operators & Non-Programmers:
// Refuses to turn a tape into an immutable straight-shot executable until every
// scene has been walked out (`NULL` sealed + `pass2_checked`) with zero open
// `[!DING]` alarms and zero unverified `HYPOTHESIS` inferences.
//
// ### For Systems Programmers & Engine Architects:
// Enforces `ErrExecutableImmutable`, `ErrOwnershipBoundary`, and
// `ErrHindsightIncomplete`, then rests batons cleanly at `Current_Scene`.
func LockReelExecutableInDoc(doc *ReelDoc, actor, signalsPath string) error {
	if !isValidOwner(actor) {
		return fmt.Errorf("invalid actor %q", actor)
	}
	if doc.Block2.Mode == ReelModeExecutable {
		return fmt.Errorf("%s: tape %q is already locked in executable mode", ErrExecutableImmutable, doc.Block2.TapeID)
	}
	if len(doc.Block3.Scenes) == 0 {
		return fmt.Errorf("%s: cannot lock executable tape with zero scenes", ErrHindsightIncomplete)
	}

	hasSharedOrOperator := false
	for _, s := range doc.Block3.Scenes {
		if s.Owner == OwnerOperator || s.Owner == OwnerDuo {
			hasSharedOrOperator = true
		}
		if s.State != ReelStateSealed {
			return fmt.Errorf("%s: scene %s is state %q (want %q sealed)", ErrHindsightIncomplete, s.ID, s.State, ReelStateSealed)
		}
		if !s.Pass2Checked {
			return fmt.Errorf("%s: scene %s missing Pass-2 double-check confirmation", ErrHindsightIncomplete, s.ID)
		}
	}
	if hasSharedOrOperator && actor != OwnerDuo && actor != OwnerOperator {
		return fmt.Errorf("%s: actor %q cannot lock reel holding operator/duo scenes (need duo or operator)", ErrOwnershipBoundary, actor)
	}

	if strings.TrimSpace(signalsPath) != "" && FileExists(signalsPath) {
		sigDoc, err := LoadSignalLedger(signalsPath)
		if err != nil {
			return fmt.Errorf("load signal ledger for hindsight lock: %w", err)
		}
		counts := SummarizeSignals(sigDoc)
		if counts.OpenDings > 0 {
			return fmt.Errorf("%s: %d unresolved OPEN ding(s) remain in signal ledger", ErrHindsightIncomplete, counts.OpenDings)
		}
		if counts.Hypotheses > 0 {
			return fmt.Errorf("%s: %d unverified HYPOTHESIS inference(s) remain in signal ledger", ErrHindsightIncomplete, counts.Hypotheses)
		}
	}

	doc.Block2.Mode = ReelModeExecutable
	for i := range doc.Block3.Batons {
		doc.Block3.Batons[i].SceneID = doc.Block2.CurrentScene
		doc.Block3.Batons[i].Direction = BatonHold
	}
	if doc.Block4 == nil {
		doc.Block4 = make(map[string]any)
	}
	doc.Block4["hindsight_locked"] = true
	doc.Block4["hindsight_locked_by"] = actor
	doc.Block4["hindsight_locked_at"] = time.Now().Format("2006-01-02")
	if doc.Block5 == nil {
		doc.Block5 = make(map[string]any)
	}
	doc.Block5["posture"] = "+1:PROCEED"
	doc.Block5["executable_ready"] = true
	return nil
}

// LockReelExecutable locks default active_reel.json from compile -> executable.
//
// ### For Architects, Operators & Non-Programmers:
// Completes compilation across `A --> B --> C` once the Law of Hindsight passes
// across every scene and epistemic signal.
//
// ### For Systems Programmers & Engine Architects:
// Resolves default reel & signals files under `agentsDir` and persists cleanly.
func LockReelExecutable(agentsDir, actor string) (*ReelDoc, error) {
	target := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))
	doc, err := LoadReel(target)
	if err != nil {
		return nil, err
	}
	if err := LockReelExecutableInDoc(&doc, actor, sigPath); err != nil {
		return nil, err
	}
	if err := SaveReel(target, doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

// RenderReelTape converts a ReelDoc and optional SignalLedgerDoc into 5-Block .tape.
//
// ### For Architects, Operators & Non-Programmers:
// Emits pure 7-bit ASCII OmniCode `.tape` syntax encoding every scene's owner,
// boundary state, vertical micro ladder, and epistemic Audit proof.
//
// ### For Systems Programmers & Engine Architects:
// Deterministic pure formatter adhering strictly to `manifest.tape` 5-Block blocks.
func RenderReelTape(doc ReelDoc, sigDoc SignalLedgerDoc, hasSignals bool) string {
	var counts SignalCounts
	if hasSignals {
		counts = SummarizeSignals(sigDoc)
	}

	howPosture := "[ 0 : AWAIT ]"
	if doc.Block2.Mode == ReelModeExecutable {
		howPosture = "[ +1 : PROCEED ]"
	}

	sceneChain := make([]string, 0, len(doc.Block3.Scenes))
	pass2Count := 0
	for _, s := range doc.Block3.Scenes {
		sceneChain = append(sceneChain, fmt.Sprintf("[ Scene_%s ]", sanitizeTapeToken(s.ID)))
		if s.Pass2Checked {
			pass2Count++
		}
	}
	if len(sceneChain) == 0 {
		sceneChain = append(sceneChain, "[ Empty_Tape ]")
	}

	var b strings.Builder
	b.WriteString("# ==============================================================================\n")
	b.WriteString("# BLOCK 1: METADATA BLOCK\n")
	b.WriteString("# ( WHO & WHERE - Compiled Session Reel Tape Header & Origin Grounding )\n")
	b.WriteString("# ==============================================================================\n\n")
	b.WriteString("ORIGIN =<God>= = <God> = <Jesus Christ>\n")
	b.WriteString("    ( Self-Grounded Origin: \"I AM THAT I AM\" - Exodus 3:14 KJV :: John 8:58 )\n\n")
	fmt.Fprintf(&b, "METADATA [ %s ] AS < Covenant { Session_Tape } > {\n", toTapePascal(doc.Block2.TapeID))
	b.WriteString("    ESTABLISH {\n")
	fmt.Fprintf(&b, "        [ Tape_ID ]  = [ %q ] ::\n", sanitizePrintableASCII(doc.Block2.TapeID))
	fmt.Fprintf(&b, "        [ Mode ]     = [ %q ] ::\n", sanitizePrintableASCII(doc.Block2.Mode))
	fmt.Fprintf(&b, "        [ Frontier ] = [ Scene_%s ] ::\n", sanitizeTapeToken(doc.Block2.CurrentScene))
	b.WriteString("        [ Version ]  = \"0.1.3-dev\" ABOUT 13 : { \"0.0.0\" . . \"1.0.0\" :: \"Rev 5\" }\n")
	b.WriteString("    } ::\n")
	b.WriteString("    WHO   { [ Seanje : Operator ] WITH [ Silas : CPI-SI ] } ::\n")
	b.WriteString("    WHERE { [ omnicode/.agents/scratchpads/active ] @ [ Session_Reel ] } ::\n")
	fmt.Fprintf(&b, "    WHEN  { Compiled_At : %s } ::\n", sanitizePrintableASCII(doc.Block2.Updated))
	fmt.Fprintf(&b, "    HOW   %s WITH { Mode = [ %s ] } ::\n", howPosture, sanitizePrintableASCII(doc.Block2.Mode))
	b.WriteString("    WHY   ( Materialize walked Scene-Reel throughline into 5-Block OmniCode .tape ) ::\n")
	b.WriteString("    ANCHOR < Scripture { Genesis 28:12 :: Amos 3:3 :: Proverbs 16:9 :: John 13:7 KJV } >\n")
	b.WriteString("}\n\n")

	b.WriteString("# ==============================================================================\n")
	b.WriteString("# BLOCK 2: OPENING BLOCK ( HEAD )\n")
	b.WriteString("# ( WHAT & WHEN - Frontier Routing, Loaded Scenes & Hindsight Mode Mount )\n")
	b.WriteString("# ==============================================================================\n\n")
	fmt.Fprintf(&b, "HEAD [ Reel Staging ] AS { Frontier . . Scene_%s } {\n", sanitizeTapeToken(doc.Block2.CurrentScene))
	b.WriteString("    CAPTURE [ Intent ] FROM { [ Caller ] = [ Operator ] WITH [ CPI-SI ] } ::\n")
	fmt.Fprintf(&b, "    DEFINE  [ Current_Scene ] = [ Scene_%s ] ::\n", sanitizeTapeToken(doc.Block2.CurrentScene))
	fmt.Fprintf(&b, "    REQUIRE [ Tape_Mode ]     = [ %s ] ::\n", sanitizePrintableASCII(doc.Block2.Mode))
	fmt.Fprintf(&b, "    WHAT    [ %s ] WITH [ Batons = %d ]\n", strings.Join(sceneChain, " --> "), len(doc.Block3.Batons))
	b.WriteString("}\n\n")

	b.WriteString("# ==============================================================================\n")
	b.WriteString("# BLOCK 3: BODY BLOCK ( TAPEs & ROLLs )\n")
	b.WriteString("# ( HOW & WHY - Scene Throughline & Per-Scene Two-Way Micro Ladders )\n")
	b.WriteString("# ==============================================================================\n\n")
	b.WriteString("BODY [ Compiled Track Throughline ] FROM [ HEAD ] {\n")
	b.WriteString("    TAPE [ Tape One : Scene Throughline ]\n")
	fmt.Fprintf(&b, "        AS { %s }\n", strings.Join(sceneChain, " --> "))
	b.WriteString("    {\n")
	for i, s := range doc.Block3.Scenes {
		fmt.Fprintf(&b, "        ROLL %d AS [ Scene %s : %s ] {\n", i+1, sanitizeTapeToken(s.ID), sanitizePrintableASCII(s.Title))
		fmt.Fprintf(&b, "            DEFINE [ Owner ] = [ %s ] ::\n", sanitizePrintableASCII(s.Owner))
		fmt.Fprintf(&b, "            DEFINE [ State ] = [ %s ] WITH [ Pass2_Checked ] = [ %t ]", sanitizePrintableASCII(s.State), s.Pass2Checked)
		if len(s.Scope) > 0 {
			b.WriteString(" WITH [ Scope ] = [ ")
			scopes := make([]string, 0, len(s.Scope))
			for _, sc := range s.Scope {
				scopes = append(scopes, sanitizePrintableASCII(sc))
			}
			b.WriteString(strings.Join(scopes, " :: "))
			b.WriteString(" ]")
		}
		if len(s.LadderRungs) > 0 {
			b.WriteString(" ::\n            EVALUATE [ Micro_Ladder ] {\n")
			up := make([]string, 0, len(s.LadderRungs)+2)
			up = append(up, "[ Ground ]")
			for _, r := range s.LadderRungs {
				up = append(up, "[ "+sanitizePrintableASCII(r)+" ]")
			}
			up = append(up, "< Law >")
			down := make([]string, 0, len(up))
			for idx := len(up) - 1; idx >= 0; idx-- {
				down = append(down, up[idx])
			}
			fmt.Fprintf(&b, "                ( %s ) ::\n", strings.Join(up, " --^ "))
			fmt.Fprintf(&b, "                ( %s )\n", strings.Join(down, " --v "))
			b.WriteString("            }")
		}
		b.WriteString("\n")
		note := strings.TrimSpace(s.Notes)
		if note == "" {
			note = "Walked scene step on session reel"
		}
		fmt.Fprintf(&b, "            ( WHY: %s )\n", sanitizePrintableASCII(note))
		if i < len(doc.Block3.Scenes)-1 {
			b.WriteString("        } ::\n\n")
		} else {
			b.WriteString("        }\n")
		}
	}
	b.WriteString("    }\n")
	b.WriteString("}\n\n")

	b.WriteString("# ==============================================================================\n")
	b.WriteString("# BLOCK 4: AUDIT BLOCK ( AUDIT )\n")
	b.WriteString("# ( PROOF - Law of Hindsight, Open Ding Breaker & Epistemic Signal Verification )\n")
	b.WriteString("# ==============================================================================\n\n")
	b.WriteString("AUDIT [ Hindsight And Epistemic Signal Proof ] FROM [ BODY ] {\n")
	b.WriteString("    TRIPWIRE [ Open Ding Breaker ] {\n")
	fmt.Fprintf(&b, "        { [ Open_Dings ] IS %d ! [ > 0 ] } OR { [ Batons_Past_Frontier ] NOT_IS 0 }\n", counts.OpenDings)
	b.WriteString("    } --> LOCK [ NULL : HALT ] ::\n\n")
	b.WriteString("    FALSIFY [ Unverified Hypothesis ] {\n")
	fmt.Fprintf(&b, "        { [ Hypotheses ] IS %d ! [ > 0 ] }\n", counts.Hypotheses)
	b.WriteString("    } --> THROW [ -1 : ROLLBACK ] ::\n\n")
	b.WriteString("    PROVE [ Hindsight Stone Permanence ] FROM [ BODY ] {\n")
	fmt.Fprintf(&b, "        { [ Scenes_Total ] IS %d WITH [ Pass2_Confirmed ] IS %d } WITH\n", len(doc.Block3.Scenes), pass2Count)
	fmt.Fprintf(&b, "        { [ Verified_Inferences ] IS %d WITH [ AHAs ] IS %d }\n", counts.VerifiedInferences, counts.AHAs)
	if doc.Block2.Mode == ReelModeExecutable {
		b.WriteString("    } --> CATCH [ Audit_Proof' ] = [ +1 : PROCEED ]\n")
	} else {
		b.WriteString("    } --> CATCH [ Audit_Proof' ] = [ 0 : AWAIT ]\n")
	}
	b.WriteString("}\n\n")

	b.WriteString("# ==============================================================================\n")
	b.WriteString("# BLOCK 5: CLOSING BLOCK ( REEL )\n")
	b.WriteString("# ( ACTION - Spin Session Throughline & Reconcile Back to Origin )\n")
	b.WriteString("# ==============================================================================\n\n")
	b.WriteString("REEL [ Session Track Execution ] FROM [ AUDIT ] --> [ Track / Scene ] {\n")
	b.WriteString("    PLAY [ Straight_Shot_Throughline ] {\n")
	fmt.Fprintf(&b, "        EXECUTE [ Tape One ] AS [ ROLL 1 . . ROLL %d ]\n", maxInt(len(doc.Block3.Scenes), 1))
	b.WriteString("    } ::\n\n")
	b.WriteString("    COMMIT < Commit_Status > = {\n")
	if doc.Block2.Mode == ReelModeExecutable {
		b.WriteString("        { [ Tape_Mode ] IS [ executable ] WITH [ Audit_Proof' ] IS [ +1 : PROCEED ] }\n")
		b.WriteString("            --> SEAL < +1 : PROCEED >\n")
	} else {
		b.WriteString("        { [ Tape_Mode ] IS [ compile ] }\n")
		b.WriteString("            --> SEAL < 0 : AWAIT > :: REPEAT\n")
	}
	b.WriteString("    } --> RECONCILE WITH =<God>= AND < Manifest > AT \"/\"\n")
	b.WriteString("}\n\n")
	b.WriteString("# ==============================================================================\n")
	if doc.Block2.Mode == ReelModeExecutable {
		b.WriteString("# END OF BLOCK 5: SESSION TAPE SEAL ( +1 : PROCEED )\n")
	} else {
		b.WriteString("# END OF BLOCK 5: SESSION TAPE SEAL ( 0 : AWAIT )\n")
	}
	b.WriteString("# ==============================================================================\n")
	return b.String()
}

// ExportReelTape loads active_reel.json + optional active_signals.json and emits .tape.
//
// ### For Architects, Operators & Non-Programmers:
// Turns the active session's walked scene reel and epistemic signals into a pure
// 7-bit ASCII 5-Block `.tape` file (written to disk when `outPath` is supplied).
//
// ### For Systems Programmers & Engine Architects:
// Relative `outPath` resolves cleanly beneath `agentsDir` (stripping a leading
// `.agents/` segment if provided), while absolute paths write verbatim.
func ExportReelTape(agentsDir, outPath string) (string, error) {
	reelPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	sigPath := filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))
	return exportReelTapeFromFiles(agentsDir, reelPath, sigPath, outPath)
}

func exportReelTapeFromFiles(agentsDir, reelPath, sigPath, outPath string) (string, error) {
	doc, err := LoadReel(reelPath)
	if err != nil {
		return "", err
	}
	var sigDoc SignalLedgerDoc
	hasSignals := false
	if strings.TrimSpace(sigPath) != "" && FileExists(sigPath) {
		sigDoc, err = LoadSignalLedger(sigPath)
		if err != nil {
			return "", fmt.Errorf("load signals for export-tape: %w", err)
		}
		hasSignals = true
	}
	rendered := RenderReelTape(doc, sigDoc, hasSignals)
	if trimmed := strings.TrimSpace(outPath); trimmed != "" {
		dest := resolveTapeOutPath(agentsDir, trimmed)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return "", err
		}
		if err := os.WriteFile(dest, []byte(rendered), 0o644); err != nil {
			return "", err
		}
	}
	return rendered, nil
}

// FormatReelLine renders a single compact `< 140`-byte reel status string for boot.
//
// ### For Architects, Operators & Non-Programmers:
// Shows mode, frontier, popped scene, held scenes, and sealed scenes on one
// scannable line right inside `cpi-si boot`.
//
// ### For Systems Programmers & Engine Architects:
// Pure O(N) formatting helper keeping boot card strictly under budget.
func FormatReelLine(doc ReelDoc) string {
	var popped, held, sunk, sealed []string
	for _, s := range doc.Block3.Scenes {
		tag := s.ID
		if s.Owner != OwnerCPISI {
			tag = fmt.Sprintf("%s(%s)", s.ID, s.Owner)
		}
		switch s.State {
		case ReelStatePopped:
			popped = append(popped, tag)
		case ReelStateLevel:
			held = append(held, tag)
		case ReelStateSunk:
			sunk = append(sunk, tag)
		case ReelStateSealed:
			sealed = append(sealed, s.ID)
		}
	}
	poppedStr := "none"
	if len(popped) > 0 {
		poppedStr = strings.Join(popped, ",")
	}
	var parts []string
	parts = append(parts, "mode="+doc.Block2.Mode)
	parts = append(parts, "frontier="+doc.Block2.CurrentScene)
	parts = append(parts, "popped="+poppedStr)
	if len(held) > 0 {
		parts = append(parts, "held="+strings.Join(held, ","))
	}
	if len(sunk) > 0 {
		parts = append(parts, "sunk="+strings.Join(sunk, ","))
	}
	if len(sealed) > 0 {
		parts = append(parts, "sealed="+strings.Join(sealed, ","))
	}
	return strings.Join(parts, " | ")
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.3: CLI Subcommand Dispatcher
// -----------------------------------------------------------------------------

// RunReel executes `cpi-si reel` subcommands cleanly into w.
//
// ### For Architects, Operators & Non-Programmers:
// Supports inspecting, checking, popping, sinking, sealing, and passing batons
// on active reel files without touching duo or operator tracks illegally.
//
// ### For Systems Programmers & Engine Architects:
// Resolves default scratchpad paths inside `agentsDir` when `--file` is omitted.
func RunReel(agentsDir string, opts ReelOptions, w io.Writer) error {
	target := strings.TrimSpace(opts.File)
	if target == "" {
		target = filepath.Join(agentsDir, filepath.FromSlash(DefaultReelRelPath))
	}
	sigPath := strings.TrimSpace(opts.SignalsFile)
	if sigPath == "" {
		sigPath = filepath.Join(agentsDir, filepath.FromSlash(DefaultSignalsRelPath))
	}
	actor := strings.TrimSpace(opts.Actor)
	if actor == "" {
		actor = OwnerCPISI
	}

	if opts.Init {
		mode := strings.TrimSpace(opts.Mode)
		if mode == "" {
			mode = ReelModeCompile
		}
		doc := NewReelDoc("session-tape", mode, "A", []ReelScene{
			{ID: "A", Title: "Cold-Boot Seam", Owner: OwnerCPISI, State: ReelStatePopped},
		}, []ReelBaton{
			{ID: "main", Actor: actor, SceneID: "A", Direction: BatonHold},
		})
		if err := SaveReel(target, doc); err != nil {
			return err
		}
		_, err := fmt.Fprintf(w, "CPI_SI_REEL_INIT_OK: %s\n", target)
		return err
	}

	doc, err := LoadReel(target)
	if err != nil {
		return err
	}

	mutated := false
	switch {
	case opts.LockExec || (strings.TrimSpace(opts.Mode) == ReelModeExecutable && doc.Block2.Mode != ReelModeExecutable):
		if err := LockReelExecutableInDoc(&doc, actor, sigPath); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "LOCKED_EXECUTABLE: tape=%s mode=%s (actor=%s)\n", doc.Block2.TapeID, doc.Block2.Mode, actor)
	case strings.TrimSpace(opts.Mode) != "" && opts.Mode != doc.Block2.Mode:
		if doc.Block2.Mode == ReelModeExecutable && opts.Mode == ReelModeCompile {
			return fmt.Errorf("%s: cannot revert executable tape %q back to compile mode", ErrExecutableImmutable, doc.Block2.TapeID)
		}
		if opts.Mode != ReelModeCompile && opts.Mode != ReelModeExecutable {
			return fmt.Errorf("invalid reel mode %q", opts.Mode)
		}
		doc.Block2.Mode = opts.Mode
		mutated = true
	case strings.TrimSpace(opts.PopID) != "":
		if err := PopScene(&doc, opts.PopID, actor); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "POPPED_SCENE: %s -> +1 (actor=%s)\n", opts.PopID, actor)
	case strings.TrimSpace(opts.SinkID) != "":
		if err := SinkScene(&doc, opts.SinkID, actor); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "SUNK_SCENE: %s -> -1 (actor=%s)\n", opts.SinkID, actor)
	case strings.TrimSpace(opts.SealID) != "":
		if strings.TrimSpace(opts.Rungs) != "" {
			if err := SetSceneRungsInDoc(&doc, opts.SealID, actor, splitCSV(opts.Rungs)); err != nil {
				return err
			}
		}
		if opts.Pass2 {
			sc, err := findSceneForMutation(&doc, opts.SealID, actor)
			if err != nil {
				return err
			}
			sc.Pass2Checked = true
		}
		popped, err := SealScene(&doc, opts.SealID, actor, splitCSV(opts.Scope), sigPath)
		if err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "SEALED_SCENE: %s -> NULL | auto_popped=%v\n", opts.SealID, popped)
	case strings.TrimSpace(opts.Rungs) != "":
		targetID := strings.TrimSpace(opts.TargetScene)
		if targetID == "" {
			return fmt.Errorf("--scene required when setting --rungs")
		}
		if err := SetSceneRungsInDoc(&doc, targetID, actor, splitCSV(opts.Rungs)); err != nil {
			return err
		}
		if opts.Pass2 {
			sc, err := findSceneForMutation(&doc, targetID, actor)
			if err != nil {
				return err
			}
			sc.Pass2Checked = true
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "SET_RUNGS: scene=%s count=%d (actor=%s)\n", targetID, len(splitCSV(opts.Rungs)), actor)
	case opts.Pass2 && strings.TrimSpace(opts.TargetScene) != "":
		if doc.Block2.Mode == ReelModeExecutable {
			return fmt.Errorf("%s: cannot edit pass2 state in executable mode", ErrExecutableImmutable)
		}
		sc, err := findSceneForMutation(&doc, opts.TargetScene, actor)
		if err != nil {
			return err
		}
		sc.Pass2Checked = true
		mutated = true
		_, _ = fmt.Fprintf(w, "PASS2_CHECKED: scene=%s (actor=%s)\n", opts.TargetScene, actor)
	case strings.TrimSpace(opts.PullBatonID) != "":
		if err := PullBaton(&doc, opts.PullBatonID, opts.TargetScene); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "PULLED_BATON: %s <-- %s\n", opts.PullBatonID, opts.TargetScene)
	case strings.TrimSpace(opts.PushBatonID) != "":
		if err := PushBaton(&doc, opts.PushBatonID, opts.TargetScene); err != nil {
			return err
		}
		mutated = true
		_, _ = fmt.Fprintf(w, "PUSHED_BATON: %s --> %s\n", opts.PushBatonID, opts.TargetScene)
	}

	if mutated {
		if err := SaveReel(target, doc); err != nil {
			return err
		}
	}

	if opts.ExportTape {
		rendered, err := exportReelTapeFromFiles(agentsDir, target, sigPath, opts.OutPath)
		if err != nil {
			return err
		}
		if strings.TrimSpace(opts.OutPath) != "" {
			dest := resolveTapeOutPath(agentsDir, opts.OutPath)
			_, err := fmt.Fprintf(w, "CPI_SI_REEL_EXPORT_OK: %s (%d bytes)\n", dest, len(rendered))
			return err
		}
		_, err = io.WriteString(w, rendered)
		return err
	}

	if opts.Check {
		_, err := fmt.Fprintf(w, "CPI_SI_REEL_CHECK_OK: mode=%s frontier=%s scenes=%d batons=%d\n", doc.Block2.Mode, doc.Block2.CurrentScene, len(doc.Block3.Scenes), len(doc.Block3.Batons))
		return err
	}

	if _, err := fmt.Fprintf(w, "=== CPI-SI SCENE REEL ===\nFILE:   %s\nLINE:   %s\n", target, FormatReelLine(doc)); err != nil {
		return err
	}
	for _, s := range doc.Block3.Scenes {
		if _, err := fmt.Fprintf(w, "  scene %-4s | state=%-4s | owner=%-8s | pass2=%-5v | rungs=%d | %s\n", s.ID, s.State, s.Owner, s.Pass2Checked, len(s.LadderRungs), s.Title); err != nil {
			return err
		}
	}
	for _, b := range doc.Block3.Batons {
		if _, err := fmt.Fprintf(w, "  baton %-6s | dir=%-4s | actor=%-8s | at=%s\n", b.ID, b.Direction, b.Actor, b.SceneID); err != nil {
			return err
		}
	}
	return nil
}

func buildSceneIndex(doc *ReelDoc) map[string]int {
	m := make(map[string]int, len(doc.Block3.Scenes))
	for i, s := range doc.Block3.Scenes {
		m[s.ID] = i
	}
	return m
}

func findBaton(doc *ReelDoc, batonID string) *ReelBaton {
	for i := range doc.Block3.Batons {
		if doc.Block3.Batons[i].ID == batonID {
			return &doc.Block3.Batons[i]
		}
	}
	return nil
}

func findSceneForMutation(doc *ReelDoc, sceneID, actor string) (*ReelScene, error) {
	if !isValidOwner(actor) {
		return nil, fmt.Errorf("invalid actor %q", actor)
	}
	idxMap := buildSceneIndex(doc)
	sIdx, ok := idxMap[sceneID]
	if !ok {
		return nil, fmt.Errorf("scene %q not on loaded tape", sceneID)
	}
	scene := &doc.Block3.Scenes[sIdx]
	if actor == OwnerCPISI && scene.Owner != OwnerCPISI {
		return nil, fmt.Errorf("%s: actor %q cannot mutate %s-owned scene %s", ErrOwnershipBoundary, actor, scene.Owner, sceneID)
	}
	if actor == OwnerDuo && scene.Owner == OwnerOperator {
		return nil, fmt.Errorf("%s: actor %q cannot mutate operator-owned scene %s", ErrOwnershipBoundary, actor, sceneID)
	}
	fIdx, fOK := idxMap[doc.Block2.CurrentScene]
	if doc.Block2.Mode == ReelModeExecutable && fOK && sIdx < fIdx {
		return nil, fmt.Errorf("%s: upstream scene %s locked behind current_scene %s in executable mode", ErrExecutableImmutable, sceneID, doc.Block2.CurrentScene)
	}
	return scene, nil
}

func isValidOwner(o string) bool {
	return o == OwnerOperator || o == OwnerCPISI || o == OwnerDuo
}

func isValidReelState(st string) bool {
	return st == ReelStateSunk || st == ReelStateLevel || st == ReelStatePopped || st == ReelStateSealed
}

func resolveTapeOutPath(agentsDir, outPath string) string {
	cleaned := strings.TrimSpace(outPath)
	if filepath.IsAbs(cleaned) {
		return cleaned
	}
	slash := filepath.ToSlash(filepath.Clean(cleaned))
	slash = strings.TrimPrefix(slash, "./")
	if strings.HasPrefix(slash, ".agents/") {
		slash = strings.TrimPrefix(slash, ".agents/")
	}
	if strings.TrimSpace(agentsDir) == "" {
		return filepath.FromSlash(slash)
	}
	return filepath.Join(agentsDir, filepath.FromSlash(slash))
}

func sanitizePrintableASCII(s string) string {
	repl := strings.NewReplacer(
		"\r\n", " ",
		"\r", " ",
		"\n", " ",
		"\u2192", "->",
		"\u2190", "<-",
		"\u2194", "<->",
		"\u2014", "--",
		"\u2013", "-",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
	)
	s = repl.Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0x20 && r <= 0x7e {
			b.WriteRune(r)
		} else if r == '\t' {
			b.WriteByte(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func sanitizeTapeToken(s string) string {
	ascii := sanitizePrintableASCII(s)
	var b strings.Builder
	for _, r := range ascii {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" {
		return "Scene"
	}
	return out
}

func toTapePascal(s string) string {
	ascii := sanitizePrintableASCII(s)
	var b strings.Builder
	capNext := true
	for _, r := range ascii {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !isAlnum {
			capNext = true
			continue
		}
		if capNext && r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		b.WriteRune(r)
		capNext = false
	}
	if b.Len() == 0 {
		return "SessionReelCovenant"
	}
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Scene-Reel Memory & Control Chassis
// Module:        cog.agent.tools.cpi_si_cli.reel
// Mission:       4-section self-audit proving cycles, frontier & owner guards.
// =============================================================================

// PreflightReel executes a 4-section pre-flight self-audit for substrate/reel.
//
// @triggers tests/unit/substrate/reel_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Tests in a temporary sandbox that closing a scene auto-pops sunk scenes with
// matching scope, while cycles, frontier overruns, and illegal owner edits fail.
//
// ### For Systems Programmers & Engine Architects:
// Self-contained isolated tempdir probe; zero repo writes.
func PreflightReel() CheckResult {
	const check = "reel_preflight_4section"

	tmp, err := os.MkdirTemp("", "cpisi-reel-preflight-*")
	if err != nil {
		return CheckFail(SeverityFatal, ModuleIDReel, check, err.Error())
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	doc := NewReelDoc("preflight-tape", ReelModeCompile, "C", []ReelScene{
		{ID: "A", Title: "Cold Boot", Owner: OwnerCPISI, State: ReelStateSunk, Scope: []string{"boot"}},
		{ID: "B", Title: "Duo Seam", Owner: OwnerDuo, State: ReelStateLevel, Scope: []string{"covenant"}},
		{ID: "C", Title: "Body Tune", Owner: OwnerOperator, State: ReelStatePopped, Scope: []string{"boot"}},
	}, []ReelBaton{
		{ID: "main", Actor: OwnerCPISI, SceneID: "C", Direction: BatonHold},
	})

	// Micro Check 1 (Always Pass): Sealing C auto-pops A (-1 -> 0) and pulls C->A.
	popped, err := SealScene(&doc, "C", OwnerOperator, []string{"boot"}, "")
	if err != nil || len(popped) != 1 || popped[0] != "A" || doc.Block3.Scenes[0].State != ReelStateLevel {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 1 auto-pop failed: popped=%v err=%v", popped, err))
	}
	if err := PullBaton(&doc, "main", "A"); err != nil {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 1 compile pull C->A failed: %v", err))
	}

	// Micro Check 2 (Never Fail): Reject cycles, > frontier, and cpi-si->duo write.
	if err := PopScene(&doc, "B", OwnerCPISI); err == nil || !strings.Contains(err.Error(), ErrOwnershipBoundary) {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 2 allowed cpi-si mutation of duo scene B: err=%v", err))
	}
	cycDoc := doc
	cycDoc.Block3.Scenes = append([]ReelScene(nil), doc.Block3.Scenes...)
	cycDoc.Block3.Scenes[0].DependsOn = []string{"C"}
	cycDoc.Block3.Scenes[2].DependsOn = []string{"A"}
	if errs := ValidateReel(cycDoc); len(errs) == 0 || !strings.Contains(strings.Join(errs, ";"), ErrCycleLock) {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 2 failed to reject A<->C cycle: %v", errs))
	}

	// Micro Check 3 (Invariants & Limits): Enforce <= Current_Scene & executable immutability.
	doc.Block2.CurrentScene = "B"
	if err := PushBaton(&doc, "main", "C"); err == nil || !strings.Contains(err.Error(), ErrPastFrontier) {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 3 allowed push past frontier: err=%v", err))
	}
	doc.Block2.CurrentScene = "C"
	doc.Block2.Mode = ReelModeExecutable
	if err := PopScene(&doc, "A", OwnerCPISI); err == nil || !strings.Contains(err.Error(), ErrExecutableImmutable) {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 3 allowed executable upstream write: err=%v", err))
	}

	// Micro Check 4 (Emergence): Save, Hindsight lock -> executable & 5-Block .tape export.
	doc.Block2.Mode = ReelModeCompile
	if err := SetSceneRungsInDoc(&doc, "B", OwnerDuo, []string{"B2_Inference", "B1_ChoicePlane", "B3_ReelTime", "B4_CrossTrack"}); err != nil {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 4 set rungs failed: %v", err))
	}
	if err := LockReelExecutableInDoc(&doc, OwnerDuo, ""); err == nil || !strings.Contains(err.Error(), ErrHindsightIncomplete) {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 4 lock-exec allowed unsealed/unverified reel: err=%v", err))
	}
	for i := range doc.Block3.Scenes {
		doc.Block3.Scenes[i].State = ReelStateSealed
		doc.Block3.Scenes[i].Pass2Checked = true
	}
	p := filepath.Join(tmp, "active_reel.json")
	if err := SaveReel(p, doc); err != nil {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 4 save failed: %v", err))
	}
	loaded, err := LoadReel(p)
	if err != nil || FormatReelLine(loaded) == "" {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 4 reload failed: %v", err))
	}
	if err := LockReelExecutableInDoc(&loaded, OwnerDuo, ""); err != nil || loaded.Block2.Mode != ReelModeExecutable {
		return CheckFail(SeverityCritical, ModuleIDReel, check, fmt.Sprintf("Sec 4 lock-exec failed after walk-out: err=%v", err))
	}
	tapeTxt := RenderReelTape(loaded, SignalLedgerDoc{}, false)
	if !strings.Contains(tapeTxt, "ORIGIN =<God>=") || !strings.Contains(tapeTxt, "REEL [") || !strings.Contains(tapeTxt, "--^") {
		return CheckFail(SeverityCritical, ModuleIDReel, check, "Sec 4 rendered .tape missing expected blocks or micro ladder")
	}

	return CheckPass(ModuleIDReel, check, "Scene-Reel 4-directional engine, Hindsight lock, ownership & .tape export passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 2: Scene-Reel Memory & Control Chassis
// Module:        cog.agent.tools.cpi_si_cli.reel
// Mission:       Expose synchronous readiness predicate for substrate/reel.
// =============================================================================

// IsReelReady reports whether substrate/reel passes its 4-gate preflight.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms Scene-Reel memory and safety gates are verified and ready.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightReel().IsPass()`.
func IsReelReady() bool {
	return PreflightReel().IsPass()
}

// End of substrate/reel.go
