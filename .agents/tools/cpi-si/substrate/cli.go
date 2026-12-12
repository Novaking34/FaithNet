// =============================================================================
// BLOCK 1: METADATA BLOCK
// ( Identity, Provenance, Scaling Telemetry & Architectural Boundaries )
// =============================================================================
// @project       OmniCode Framework / Big House Ecosystem
// @file          substrate/cli.go
// @id            cog.agent.tools.cpi_si_cli.cli
// @layer         Layer 3: Subcommand Router & Self-Preflight Orchestrator
// @archetype     cli_dispatcher | deterministic_exit_router
// @version       0.1.3-dev
// @interface_rev Rev 5
// @created       2026-11-20
// @updated       2026-12-12
// @author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
// @repository    https://github.com/Novaking34/OmniCode_Framework
// @system        CPI-SI Portable Cognitive BIOS CLI & Substrate Tooling
// @role          Dispatch boot|host|reel|signal|hook|tail|bench|skills|games|audit|pack|preflight|version
// @maturity      Rev 5 Operational Baseline | Scene A Self-Owned Tooling
// @chassis       zero-external-deps | Pure stdlib flag.ContinueOnError router
// @scale         O(1) subcommand dispatch + 14-gate preflight orchestration
// @seams         in: all substrate cogs | used_by: cmd/cpi-si/main.go
// @invariants    1. Universal 5-Block Lifecycle Protocol (Rev 5).
//                2. Deterministic exit codes: 0 ok, 1 runtime/audit fail, 2
//                CLI.
//                3. Never calls os.Exit inside testable RunCLI core.
//
// PURPOSE & ARCHITECTURAL ROLE:
//   Implements the testable subcommand dispatcher (`RunCLI`) powering `cmd/cpi-
//   si`.
//   Separates routing logic cleanly from `os.Exit` so both unit suites and the
//   compiled CLI binary test identical flag parsing, stdout/stderr, and exits.
//
//   ### For Architects, Operators & Non-Programmers:
//   Provides the single unified command interface (`boot`, `tail`, `bench`,
//   `skills`, `audit`, `pack`, `preflight`, `version`, `help`) that works
//   identically from Linux, macOS, and Windows runners.
//
//   ### For Systems Programmers & Engine Architects:
//   Uses isolated `flag.FlagSet` instances with `flag.ContinueOnError` and
//   explicit `io.Writer` injection to keep concurrent `-race` testing pure.
// =============================================================================

package substrate

// =============================================================================
// BLOCK 2: OPENING BLOCK
// ( Module Anchor, Exit Constants & Gate Slice Contract )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Orchestrated CLI Dispatcher
// Module:        cog.agent.tools.cpi_si_cli.cli
// Mission:       Route CPI-SI CLI verbs cleanly with explicit exit codes.
// =============================================================================

// --- Tier 1: Standard Go Library Packages ---
import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// --- Tier 2: External Library Dependencies (None - 100% Go Stdlib) ---

// --- Tier 3: Internal Substrate Foundation Packages (Same-package cogs) ---

// -----------------------------------------------------------------------------
// Sub-Assembly 2.1: Logical Anchor & Deterministic Exit Codes
// -----------------------------------------------------------------------------

const (
	// ModuleIDCLI is the logical identifier for substrate/cli.
	ModuleIDCLI = "cog.agent.tools.cpi_si_cli.cli"

	// ExitOK marks successful zero-violation execution.
	ExitOK = 0

	// ExitRuntimeFail marks an audit violation, corrupt JSON, or I/O failure.
	ExitRuntimeFail = 1

	// ExitUsageError marks unknown verbs or malformed CLI flags.
	ExitUsageError = 2
)

// =============================================================================
// BLOCK 3: BODY BLOCK
// ( Subcommand Dispatcher, Gate Runner & Help Text Renderer )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Orchestrated CLI Dispatcher
// Module:        cog.agent.tools.cpi_si_cli.cli
// Mission:       Execute subcommands cleanly into injected stdout/stderr
// writers.
// =============================================================================

// -----------------------------------------------------------------------------
// Sub-Assembly 3.1: Primary Verb Router
// -----------------------------------------------------------------------------

// RunCLI parses subcommands and writes output strictly to stdout / stderr.
//
// ### For Architects, Operators & Non-Programmers:
// Handles `boot`, `host`, `reel`, `signal`, `hook`, `tail`, `bench`, `skills`,
// `games`, `audit`, `pack`, `preflight`, `version`, and `help` cleanly without
// hiding errors or mutating repository files.
//
// ### For Systems Programmers & Engine Architects:
// Delegates directly to `RunCLIWithStdin` passing `os.Stdin` cleanly.
func RunCLI(args []string, stdout, stderr io.Writer) int {
	return RunCLIWithStdin(args, os.Stdin, stdout, stderr)
}

// RunCLIWithStdin parses subcommands using an explicit stdin stream cleanly.
//
// ### For Architects, Operators & Non-Programmers:
// Identical to `RunCLI`, letting tests and callers pipe hook payloads cleanly.
//
// ### For Systems Programmers & Engine Architects:
// Reentrant `-race`-safe dispatcher taking `stdin`, `stdout`, `stderr`.
func RunCLIWithStdin(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		PrintUsage(stdout)
		return ExitOK
	}

	sub := args[0]
	rest := args[1:]

	switch sub {
	case "help", "-h", "--help":
		PrintUsage(stdout)
		return ExitOK
	case "version", "--version":
		_, _ = fmt.Fprintf(stdout, "cpi-si-cli %s\n", CLIVersion)
		return ExitOK
	case "tail":
		return runTailCmd(rest, stdout, stderr)
	case "boot":
		return runBootCmd(rest, stdout, stderr)
	case "host":
		return runHostCmd(rest, stdout, stderr)
	case "reel":
		return runReelCmd(rest, stdout, stderr)
	case "signal":
		return runSignalCmd(rest, stdout, stderr)
	case "hook":
		return runHookCmd(rest, stdin, stdout, stderr)
	case "bench":
		return runSimpleSubstrateCmd(rest, stdout, stderr, RunBench)
	case "skills":
		return runSimpleSubstrateCmd(rest, stdout, stderr, RunSkills)
	case "games":
		return runGamesCmd(rest, stdout, stderr)
	case "audit":
		return runAuditCmd(rest, stdout, stderr)
	case "pack":
		return runPackCmd(rest, stdout, stderr)
	case "preflight":
		return RunPreflightCmd(rest, stdout, stderr)
	default:
		_, _ = fmt.Fprintf(stderr, "unknown subcommand: %q\n\n", sub)
		PrintUsage(stderr)
		return ExitUsageError
	}
}

// PrintUsage writes canonical CPI-SI CLI help synopsis to w.
//
// ### For Architects, Operators & Non-Programmers:
// Lists every available subcommand and key flag clearly in one screen.
//
// ### For Systems Programmers & Engine Architects:
// Used both on empty invocation and after invalid verb exit code `2`.
func PrintUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "cpi-si: 0-dependency Go CLI for the CPI-SI Portable Cognitive BIOS")
	_, _ = fmt.Fprintln(w, "Usage:")
	_, _ = fmt.Fprintln(w, "  cpi-si boot      [--agents-dir PATH] [--brain-dir PATH] [--cli-brain-dir PATH] [--exclude ID] [--skip-tail-probe] [--skip-live-host] [--skip-mirror-check]")
	_, _ = fmt.Fprintln(w, "  cpi-si host      [--agents-dir PATH] [--rootfs PATH]")
	_, _ = fmt.Fprintln(w, "  cpi-si reel      [--agents-dir PATH] [--file PATH] [--init|--check|--status|--pop ID|--sink ID|--seal ID|--pull BATON|--push BATON|rungs|lock-exec|export-tape]")
	_, _ = fmt.Fprintln(w, "  cpi-si signal    [--agents-dir PATH] [--file PATH] [--init|--check|--status|--ding|--resolve-ding ID|--inference|--verify-inference ID|--aha|--scan-session ID|--scan-latest]")
	_, _ = fmt.Fprintln(w, "  cpi-si hook      [--event session-start|pre-invocation|post-tool|stop] [--agents-dir PATH] [--state-dir PATH]")
	_, _ = fmt.Fprintln(w, "  cpi-si tail      [--brain-dir PATH] [--cli-brain-dir PATH] [--exclude ID] [--session ID] [--pairs 3] [--max-chars 700] [--list-only] [--stats] [--steps] [--limit 20]")
	_, _ = fmt.Fprintln(w, "  cpi-si bench     [--agents-dir PATH]")
	_, _ = fmt.Fprintln(w, "  cpi-si skills    [--agents-dir PATH]")
	_, _ = fmt.Fprintln(w, "  cpi-si games     [--agents-dir PATH] [--list] [--card SLUG] [--proof-sheet SLUG] [--scale DIR] [--check]")
	_, _ = fmt.Fprintln(w, "  cpi-si audit     [--agents-dir PATH]")
	_, _ = fmt.Fprintln(w, "  cpi-si pack      [--agents-dir PATH] [--repo-root PATH] [--out DIR] [--max-kb 512]")
	_, _ = fmt.Fprintln(w, "  cpi-si preflight")
	_, _ = fmt.Fprintln(w, "  cpi-si version | help")
}

// -----------------------------------------------------------------------------
// Sub-Assembly 3.2: Per-Verb Flag Parsers & All-Gate Preflight Runner
// -----------------------------------------------------------------------------

func runTailCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("tail", flag.ContinueOnError)
	fs.SetOutput(stderr)
	brainDir := fs.String("brain-dir", "", "Explicit Antigravity IDE/custom brain dir (default: auto dual-brain IDE+CLI)")
	cliBrainDir := fs.String("cli-brain-dir", "", "Optional explicit Antigravity CLI brain dir (default: auto ~/.gemini/antigravity-cli/brain)")
	excludeID := fs.String("exclude", "", "Current conversation ID to skip")
	sessionID := fs.String("session", "", "Explicit conversation ID to inspect")
	pairs := fs.Int("pairs", DefaultPairs, "Recent user/assistant pairs (clamped 1..6)")
	maxChars := fs.Int("max-chars", DefaultMaxChars, "Max runes per snippet (clamped 50..1500)")
	listOnly := fs.Bool("list-only", false, "List top 5 most recent prior transcripts without turn bodies")
	statsOnly := fs.Bool("stats", false, "Print weight-of-exchange reply rune/token telemetry")
	stepsOnly := fs.Bool("steps", false, "Print bounded recent step/tool summary lines read-only")
	stepsLimit := fs.Int("limit", DefaultStepsLimit, "Max recent steps for --steps (clamped 1..50)")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	err := RunTail(TailOptions{
		BrainDir:    *brainDir,
		CLIBrainDir: *cliBrainDir,
		ExcludeID:   *excludeID,
		SessionID:   *sessionID,
		Pairs:       *pairs,
		MaxChars:    *maxChars,
		ListOnly:    *listOnly,
		StatsOnly:   *statsOnly,
		StepsOnly:   *stepsOnly,
		StepsLimit:  *stepsLimit,
	}, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "tail error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runBootCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("boot", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	brainDir := fs.String("brain-dir", "", "Explicit Antigravity IDE/custom brain dir (default: auto dual-brain IDE+CLI)")
	cliBrainDir := fs.String("cli-brain-dir", "", "Optional explicit Antigravity CLI brain dir (default: auto ~/.gemini/antigravity-cli/brain)")
	excludeID := fs.String("exclude", "", "Current conversation ID to skip during tail check")
	skipTail := fs.Bool("skip-tail-probe", false, "Skip prior transcript metadata check")
	skipLiveHost := fs.Bool("skip-live-host", false, "Skip passive live host telemetry probe")
	hostRootFS := fs.String("host-rootfs", "", "Optional /proc+/sys root dir override")
	skipMirror := fs.Bool("skip-mirror-check", false, "Skip read-only runtime skill mirror SHA-256 comparison")
	rtSkillsDir := fs.String("runtime-skills-dir", DefaultRuntimeSkillsDir, "Runtime skills directory for read-only parity check")
	reelFile := fs.String("reel-file", "", "Optional override path to active_reel.json")
	signalsFile := fs.String("signals-file", "", "Optional override path to active_signals.json")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	res, err := ResolveAgentsWithMeta(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "boot error: %v\n", err)
		return ExitRuntimeFail
	}
	runtimeSkills := *rtSkillsDir
	if *skipMirror {
		runtimeSkills = ""
	}
	err = RunBoot(res.Path, BootOptions{
		BrainDir:          *brainDir,
		CLIBrainDir:       *cliBrainDir,
		ExcludeID:         *excludeID,
		SkipTailProbe:     *skipTail,
		SkipLiveHostProbe: *skipLiveHost,
		HostRootFS:        *hostRootFS,
		RuntimeSkillsDir:  runtimeSkills,
		ResolutionMeta:    &res,
		ReelFile:          *reelFile,
		SignalsFile:       *signalsFile,
	}, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "boot error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runHostCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	rootFS := fs.String("rootfs", "", "Optional /proc+/sys root dir override (default: / on Linux)")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "host error: %v\n", err)
		return ExitRuntimeFail
	}
	if err := RunHost(agentsDir, HostOptions{RootFS: *rootFS}, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "host error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runReelCmd(args []string, stdout, stderr io.Writer) int {
	subAction := ""
	parseArgs := args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		subAction = strings.TrimSpace(args[0])
		parseArgs = args[1:]
		switch subAction {
		case "rungs", "lock-exec", "export-tape":
		default:
			_, _ = fmt.Fprintf(stderr, "reel error: unknown reel sub-action %q\n", subAction)
			return ExitUsageError
		}
	}

	fs := flag.NewFlagSet("reel", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	filePath := fs.String("file", "", "Optional reel JSON path (default: scratchpads/active/active_reel.json)")
	sigPath := fs.String("signals-file", "", "Optional signal ledger path for open-ding/hindsight checks")
	initFlag := fs.Bool("init", false, "Initialize default active_reel.json")
	checkFlag := fs.Bool("check", false, "Validate reel invariants cleanly")
	statusFlag := fs.Bool("status", false, "Print active reel status")
	popID := fs.String("pop", "", "Pop scene ID to +1 active focus")
	sinkID := fs.String("sink", "", "Sink scene ID to -1 background")
	sealID := fs.String("seal", "", "Seal scene ID to NULL and pop overlapping sunk scopes")
	pullID := fs.String("pull", "", "Pull baton ID backward onto --scene")
	pushID := fs.String("push", "", "Push baton ID forward onto --scene (<= Current_Scene)")
	targetScene := fs.String("scene", "", "Target scene ID for baton pull/push or --rungs")
	actor := fs.String("actor", OwnerCPISI, "Acting owner (cpi-si|operator|duo)")
	scope := fs.String("scope", "", "Comma-separated scope tags for seal auto-pop")
	rungs := fs.String("rungs", "", "Comma-separated ordered micro-ladder rungs for --scene or --seal")
	pass2 := fs.Bool("pass2", false, "Confirm Pass-2 double-check complete on --seal or --scene")
	mode := fs.String("mode", "", "Tape mode override (compile|executable)")
	lockExecFlag := fs.Bool("lock-exec", false, "Lock compile reel into executable mode via Law of Hindsight")
	exportTapeFlag := fs.Bool("export-tape", false, "Export active reel + signals as 5-Block OmniCode .tape")
	outPath := fs.String("out", "", "Optional output file path for export-tape")
	if err := fs.Parse(parseArgs); err != nil {
		return ExitUsageError
	}
	if subAction == "lock-exec" {
		*lockExecFlag = true
	}
	if subAction == "export-tape" {
		*exportTapeFlag = true
	}
	if subAction == "rungs" && strings.TrimSpace(*rungs) == "" {
		_, _ = fmt.Fprintln(stderr, "reel error: --rungs CSV required for rungs sub-action")
		return ExitUsageError
	}

	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "reel error: %v\n", err)
		return ExitRuntimeFail
	}
	if err := RunReel(agentsDir, ReelOptions{
		File:        *filePath,
		SignalsFile: *sigPath,
		Init:        *initFlag,
		Check:       *checkFlag,
		Status:      *statusFlag,
		PopID:       *popID,
		SinkID:      *sinkID,
		SealID:      *sealID,
		PullBatonID: *pullID,
		PushBatonID: *pushID,
		TargetScene: *targetScene,
		Actor:       *actor,
		Scope:       *scope,
		Rungs:       *rungs,
		Pass2:       *pass2,
		Mode:        *mode,
		LockExec:    *lockExecFlag,
		ExportTape:  *exportTapeFlag,
		OutPath:     *outPath,
	}, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "reel error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runSignalCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("signal", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	filePath := fs.String("file", "", "Optional signal ledger path (default: scratchpads/active/active_signals.json)")
	initFlag := fs.Bool("init", false, "Initialize empty 5-Block signal ledger")
	checkFlag := fs.Bool("check", false, "Validate signal ledger invariants cleanly")
	statusFlag := fs.Bool("status", false, "Print signal ledger status")
	dingFlag := fs.Bool("ding", false, "Record new OPEN [!DING] mismatch")
	resolveDing := fs.String("resolve-ding", "", "Mark ding ID RESOLVED")
	infFlag := fs.Bool("inference", false, "Record new HYPOTHESIS inference")
	verifyInf := fs.String("verify-inference", "", "Verify/refute inference ID using --verdict & --evidence")
	verdict := fs.String("verdict", "", "VERIFIED|REFUTED (for inference) or PASS|HOLD (for beat-check)")
	ahaFlag := fs.Bool("aha", false, "Record multi-seam AHA synthesis (--links & --invariant)")
	beatFlag := fs.Bool("beat-check", false, "Record Pass-1/Pass-2 scene beat check")
	scene := fs.String("scene", "", "Target scene ID")
	expected := fs.String("expected", "", "Expected posture (for --ding)")
	observed := fs.String("observed", "", "Observed reality (for --ding)")
	resolution := fs.String("resolution", "", "Fix explanation (for --resolve-ding)")
	premise := fs.String("premise", "", "Observed premise (for --inference)")
	inferred := fs.String("inferred", "", "Inferred hypothesis (for --inference)")
	evidence := fs.String("evidence", "", "Concrete verification evidence (for --verify-inference)")
	links := fs.String("links", "", "Comma-separated linked seams (>=2 required for --aha)")
	invariant := fs.String("invariant", "", "Synthesized invariant (for --aha)")
	passNum := fs.Int("pass", 2, "Pass number 1 or 2 (for --beat-check)")
	notes := fs.String("notes", "", "Beat-check notes")
	scanSession := fs.String("scan-session", "", "Scan public turns of session ID for [!DING]/AHA/DRIFT cues")
	scanLatest := fs.Bool("scan-latest", false, "Scan newest prior transcript for [!DING]/AHA/DRIFT cues")
	brainDir := fs.String("brain-dir", "", "Explicit IDE brain dir for transcript scan")
	cliBrainDir := fs.String("cli-brain-dir", "", "Explicit CLI brain dir for transcript scan")
	excludeID := fs.String("exclude", "", "Conversation ID to skip during --scan-latest")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	var agentsDir string
	if strings.TrimSpace(*scanSession) == "" && !*scanLatest {
		resolved, err := ResolveAgentsDir(*agentsDirFlag)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "signal error: %v\n", err)
			return ExitRuntimeFail
		}
		agentsDir = resolved
	}
	if err := RunSignal(agentsDir, SignalOptions{
		File:          *filePath,
		Init:          *initFlag,
		Check:         *checkFlag,
		Status:        *statusFlag,
		Ding:          *dingFlag,
		ResolveDingID: *resolveDing,
		Inference:     *infFlag,
		VerifyInfID:   *verifyInf,
		Verdict:       *verdict,
		AHA:           *ahaFlag,
		BeatCheck:     *beatFlag,
		Scene:         *scene,
		Expected:      *expected,
		Observed:      *observed,
		Resolution:    *resolution,
		Premise:       *premise,
		Inferred:      *inferred,
		Evidence:      *evidence,
		Links:         *links,
		Invariant:     *invariant,
		Pass:          *passNum,
		Notes:         *notes,
		ScanSessionID: *scanSession,
		ScanLatest:    *scanLatest,
		BrainDir:      *brainDir,
		CLIBrainDir:   *cliBrainDir,
		ExcludeID:     *excludeID,
	}, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "signal error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runSimpleSubstrateCmd(args []string, stdout, stderr io.Writer, fn func(string, io.Writer) error) int {
	fs := flag.NewFlagSet("cmd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "command error: %v\n", err)
		return ExitRuntimeFail
	}
	if err := fn(agentsDir, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "command error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runHookCmd(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hook", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	event := fs.String("event", "", "Hook event (session-start|pre-invocation|post-tool|stop)")
	agentsDirFlag := fs.String("agents-dir", "", "Optional explicit path to .agents/ root")
	stateDir := fs.String("state-dir", "", "Optional external cache state directory")
	skipLiveHost := fs.Bool("skip-live-host", false, "Skip passive /proc and /sys host probe")
	skipTail := fs.Bool("skip-tail-probe", false, "Skip prior transcript metadata check")
	skipMirror := fs.Bool("skip-mirror-check", false, "Skip read-only runtime skill mirror SHA-256 comparison")
	rtSkillsDir := fs.String("runtime-skills-dir", DefaultRuntimeSkillsDir, "Runtime skills directory for read-only parity check")
	if err := fs.Parse(args); err != nil {
		if strings.EqualFold(strings.TrimSpace(*event), HookEventStop) {
			return writeHookJSON(stdout, hookStopOutput{Decision: "allow"})
		}
		return writeHookJSON(stdout, struct{}{})
	}
	rtSkills := *rtSkillsDir
	if *skipMirror {
		rtSkills = ""
	}
	return RunHook(HookOptions{
		Event:            *event,
		AgentsDir:        *agentsDirFlag,
		StateDir:         *stateDir,
		SkipLiveHost:     *skipLiveHost,
		SkipTail:         *skipTail,
		RuntimeSkillsDir: rtSkills,
	}, stdin, stdout)
}

func runAuditCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "audit error: %v\n", err)
		return ExitRuntimeFail
	}
	if _, err := RunAudit(agentsDir, stdout); err != nil {
		return ExitRuntimeFail
	}
	return ExitOK
}

func runPackCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pack", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	repoRootFlag := fs.String("repo-root", "", "Optional repository root for Track docs & grammar specs")
	defaultOut := filepath.Join(os.TempDir(), "cpisi-knowledge-pack")
	outDir := fs.String("out", defaultOut, "Output directory outside .agents/ for knowledge packets")
	maxKB := fs.Int("max-kb", DefaultMaxPacketBytes/1024, "Maximum size per Markdown packet in KiB")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}
	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "pack error: %v\n", err)
		return ExitRuntimeFail
	}
	if _, err := RunPack(PackOptions{
		AgentsDir:      agentsDir,
		RepoRoot:       *repoRootFlag,
		OutDir:         *outDir,
		MaxPacketBytes: *maxKB * 1024,
	}, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "%v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

func runGamesCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("games", flag.ContinueOnError)
	fs.SetOutput(stderr)
	agentsDirFlag := fs.String("agents-dir", "", "Explicit path to .agents/ root")
	listFlag := fs.Bool("list", false, "List active registered CPI-SI games")
	cardSlug := fs.String("card", "", "Print pocket Play Card for game slug")
	proofSlug := fs.String("proof-sheet", "", "Print 5-Block Proof Sheet skeleton for game slug")
	scaleDir := fs.String("scale", "", "Measure active rooms vs. static bedrock on the Just Scale")
	checkFlag := fs.Bool("check", false, "Verify games/registry.toml 1:1 parity & zero Python gates")
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}

	if strings.TrimSpace(*scaleDir) != "" {
		if err := RunGameScale(*scaleDir, stdout); err != nil {
			_, _ = fmt.Fprintf(stderr, "games scale error: %v\n", err)
			return ExitRuntimeFail
		}
		return ExitOK
	}

	agentsDir, err := ResolveAgentsDir(*agentsDirFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "games error: %v\n", err)
		return ExitRuntimeFail
	}

	if *checkFlag {
		cnt, fails := AuditGamesRegistry(agentsDir)
		if len(fails) > 0 {
			for _, f := range fails {
				_, _ = fmt.Fprintf(stderr, "  - %s\n", f)
			}
			return ExitRuntimeFail
		}
		_, _ = fmt.Fprintf(stdout, "CPI_SI_GAMES_CHECK_OK: games=%d failures=0\n", cnt)
		return ExitOK
	}

	if strings.TrimSpace(*cardSlug) != "" {
		if err := RunGameCard(agentsDir, *cardSlug, stdout); err != nil {
			_, _ = fmt.Fprintf(stderr, "games card error: %v\n", err)
			return ExitRuntimeFail
		}
		return ExitOK
	}

	if strings.TrimSpace(*proofSlug) != "" {
		if err := RunGameProofSheet(agentsDir, *proofSlug, stdout); err != nil {
			_, _ = fmt.Fprintf(stderr, "games proof-sheet error: %v\n", err)
			return ExitRuntimeFail
		}
		return ExitOK
	}

	_ = *listFlag
	if err := RunGamesList(agentsDir, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "games list error: %v\n", err)
		return ExitRuntimeFail
	}
	return ExitOK
}

// RunPreflightCmd executes all 14 substrate Block 4 self-audit cogs cleanly.
//
// ### For Architects, Operators & Non-Programmers:
// Runs every module's built-in 4-section self-audit (`types`, `paths`, `host`,
// `signals`, `reel`, `hooks`, `tail`, `bench`, `skills`, `games`, `boot`,
// `audit`, `pack`, `cli`) in under a second and prints a clear 14/14 summary.
//
// ### For Systems Programmers & Engine Architects:
// Rejects extraneous flags via FlagSet cleanly, invokes every Block 4 gate
// once, and returns `ExitRuntimeFail` if any CheckResult fails `IsPass()`.
func RunPreflightCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("preflight", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return ExitUsageError
	}

	checks := []func() CheckResult{
		PreflightTypes,
		PreflightPaths,
		PreflightHost,
		PreflightSignals,
		PreflightReel,
		PreflightHooks,
		PreflightTail,
		PreflightBench,
		PreflightSkills,
		PreflightGames,
		PreflightBoot,
		PreflightAudit,
		PreflightPack,
		PreflightCLI,
	}

	passed := 0
	for _, fn := range checks {
		res := fn()
		_, _ = fmt.Fprintln(stdout, res.FormatLine())
		if res.IsPass() {
			passed++
		}
	}
	_, _ = fmt.Fprintf(stdout, "PREFLIGHT_SUMMARY: %d/%d Block 4 gates passed\n", passed, len(checks))
	if passed != len(checks) {
		return ExitRuntimeFail
	}
	return ExitOK
}

// =============================================================================
// BLOCK 4: AUDIT PROCEDURES BLOCK
// ( Contract Verification Cogs & Pre-Flight Validation Tripwires )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Orchestrated CLI Dispatcher
// Module:        cog.agent.tools.cpi_si_cli.cli
// Mission:       4-section self-audit proving exit codes 0, 2, and help
// routing.
// =============================================================================

// PreflightCLI executes a 4-section pre-flight self-audit for substrate/cli.
//
// @triggers tests/unit/substrate/cli_test.go
//
// ### For Architects, Operators & Non-Programmers:
// Checks in memory that empty args, `version`, invalid verbs, and bad flags
// each produce their exact expected exit code cleanly.
//
// ### For Systems Programmers & Engine Architects:
// Avoids recursion into `RunPreflightCmd`; inspects `ExitOK` and
// `ExitUsageError`
// contracts cleanly via `bytes.Buffer`.
func PreflightCLI() CheckResult {
	const check = "cli_preflight_4section"

	// Micro Check 1 (Always Pass): Empty args & version return ExitOK cleanly.
	var out, errBuf bytes.Buffer
	if code := RunCLI(nil, &out, &errBuf); code != ExitOK || !strings.Contains(out.String(), "Usage:") {
		return CheckFail(SeverityCritical, ModuleIDCLI, check, fmt.Sprintf("Sec 1 help exit mismatch: %d", code))
	}
	out.Reset()
	if code := RunCLI([]string{"version"}, &out, &errBuf); code != ExitOK || !strings.Contains(out.String(), CLIVersion) {
		return CheckFail(SeverityCritical, ModuleIDCLI, check, fmt.Sprintf("Sec 1 version exit mismatch: %d", code))
	}

	// Micro Check 2 (Never Fail): Unknown verb returns ExitUsageError (2).
	out.Reset()
	errBuf.Reset()
	if code := RunCLI([]string{"bogus-verb"}, &out, &errBuf); code != ExitUsageError {
		return CheckFail(SeverityCritical, ModuleIDCLI, check, fmt.Sprintf("Sec 2 unknown verb expected 2, got %d", code))
	}

	// Micro Check 3 (Invariants & Limits): Malformed flag returns ExitUsageError
	// (2).
	out.Reset()
	errBuf.Reset()
	if code := RunCLI([]string{"tail", "--unknown-flag"}, &out, &errBuf); code != ExitUsageError {
		return CheckFail(SeverityCritical, ModuleIDCLI, check, fmt.Sprintf("Sec 3 bad flag expected 2, got %d", code))
	}

	// Micro Check 4 (Emergence): PrintUsage advertises every live subcommand.
	out.Reset()
	PrintUsage(&out)
	usage := out.String()
	for _, verb := range []string{"boot", "host", "reel", "signal", "hook", "tail", "bench", "skills", "games", "audit", "pack", "preflight", "version"} {
		if !strings.Contains(usage, verb) {
			return CheckFail(SeverityCritical, ModuleIDCLI, check, fmt.Sprintf("Sec 4 PrintUsage missing verb %q", verb))
		}
	}

	return CheckPass(ModuleIDCLI, check, "CLI dispatcher & exit-code matrix passed all 4 micro gates.")
}

// =============================================================================
// BLOCK 5: CLOSING BLOCK
// ( Epilogue Readiness Handshake & Seal )
// =============================================================================
// Engine:        CPI-SI Portable Cognitive BIOS Tooling (cpi-si-cli)
// Stratum:       Layer 3: Orchestrated CLI Dispatcher
// Module:        cog.agent.tools.cpi_si_cli.cli
// Mission:       Expose synchronous readiness predicate for substrate/cli.
// =============================================================================

// IsCLIReady reports whether substrate/cli passes its 4-section self-audit.
//
// ### For Architects, Operators & Non-Programmers:
// Confirms the full CPI-SI command dispatcher is ready for binary launch.
//
// ### For Systems Programmers & Engine Architects:
// Calls `PreflightCLI().IsPass()`.
func IsCLIReady() bool {
	return PreflightCLI().IsPass()
}

// End of substrate/cli.go
