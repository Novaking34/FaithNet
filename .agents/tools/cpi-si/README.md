<!-- ===[ BLOCK 1: METADATA ]=========================================== tag::block-1-metadata[] -->
<!--
WHAT/HOW/WHEN/WHERE/WHY (BLOCK 1 - METADATA):
  WHAT : Invisible 5-Block header ledger for the Portable Go CPI-SI Substrate CLI (`tools/cpi-si`).
  HOW  : Wrap lines <= 100 ASCII cols; zero side walls; pair 100-col tag::[] / end::[] seams.
  WHEN : Required at top of every canonical .md document across OmniCode and .agents/.
  WHERE: Directly above Block 2 (Axioms); renders invisibly on GitHub, IDE & Pandoc HTML.
  WHY  : Preserves exact 1:1 Block 1 accountability and ALGO-02 V2 sealing without visual clutter.
-->
<!-- ---[ M.0: METADATA INDEX ]----------------------------------------------- tag::meta-index[] -->
<!--
Maps M.1..M.9 header keys inside Block 1 HTML comments:
  M.1..M.3 Identity, Who & Lifecycle | M.4..M.6 Placement, Audience, Seams & Invariants
  M.7 Scripture Grounding & Seal | M.8 Tri-Audience Purpose | M.9 Markdown Contract
-->
<!-- ------------------------------------------------------------------------- end::meta-index[] -->
<!-- ---[ M.1..M.3: IDENTITY, WHO & LIFECYCLE ]---------------------------- tag::meta-identity[] -->
<!--
@doc-project:       OmniCode Framework / MillenniumOS (Big House Ecosystem)
@doc-track:         Portable Cognitive BIOS Substrate (`omnicode/.agents/tools/cpi-si`)
@doc-file:          omnicode/.agents/tools/cpi-si/README.md
@doc-id:            cog.agent.tools.cpi_si_cli.readme
@doc-group:         omnicode.agents.cpi_si
@doc-layer:         Portable Agent Substrate - Operational Go CLI Documentation
@doc-archetype:     storefront | operational | zero_dep_go_cli
@doc-version:       0.2.0-dev
@doc-coordinate:    20% of Cycle 0 toward 1.0.0
@doc-interface-rev: Rev 5
@doc-status:        active-framing
@doc-created:       2026-11-20
@doc-updated:       2026-12-26
@doc-repository:    https://github.com/Novaking34/OmniCode_Framework
-->
<!-- ---------------------------------------------------------------------- end::meta-identity[] -->
<!-- ---[ M.4..M.6: PLACEMENT, AUDIENCE & INVARIANTS ]-------------------- tag::meta-placement[] -->
<!--
@doc-book:       portable-cognitive-bios-tooling
@doc-chapter:    tools/cpi-si/readme
@doc-role:       Document Go 1.26 Zero-Dep CLI Structure, Cross-OS Runners & 1:1 Micro Suites
@doc-audience:   Everyday Builders + Intermediate Developers + Systems Engineers & CPI-SI Agents
@doc-maturity:   Framing Active (100-Col Tagged Open HTML Borders; +1:STANDARD Storefront)
@doc-seams:      bios: ../../README.md | entrypoint: ./cmd/cpi-si/main.go | runners: ./runners/
@doc-invariants: <=100 cols; zero side walls; 7-bit ASCII; LF; 0 repo binaries; 0 external deps
-->
<!-- --------------------------------------------------------------------- end::meta-placement[] -->
<!-- ---[ M.7: SCRIPTURE GROUNDING & SEAL ]------------------------------- tag::meta-grounding[] -->
<!--
@scripture-kjv:       Ezra 6:3
@scripture-kjv-text:  "In the first year of Cyrus the king the same Cyrus the king made a decree
                       concerning the house of God at Jerusalem, Let the house be builded, the
                       place where they offered sacrifices, and let the foundations thereof be
                       strongly laid; the height thereof threescore cubits, and the breadth
                       thereof threescore cubits;"
@scripture-web:       Numbers 8:2
@scripture-web-text:  "Speak to Aaron, and tell him, 'When you light the lamps, the seven lamps
                       shall give light in front of the lampstand.'"
@scripture-principle: Strongly laid tooling foundations illuminate every room across all mirrors.
@scripture_seal OMNI-SEAL-V2:O:949f0151344d49bd8d0eb234:4f08849506a5fb99762ed7f89135bb64ed04ac345bd40db2
-->
<!-- --------------------------------------------------------------------- end::meta-grounding[] -->
<!-- ---[ M.8: TRI-AUDIENCE PURPOSE ]--------------------------------------- tag::meta-purpose[] -->
<!--
@purpose-layman:       Shows how `cpi-si` runs cleanly from OS caches without cluttering `.agents/`.
@purpose-intermediate: Maps all 19 Go substrate packages, 19 verbs, 5 OS runners & 21 unit suites.
@purpose-expert:       Pins `omnicode/cpi_si_cli` Option A 143+1 framing, `-race` & V2 audit gates.
-->
<!-- ----------------------------------------------------------------------- end::meta-purpose[] -->
<!-- ---[ M.9: MARKDOWN DIALECT, BRIDGE & CONTRACT ]----------------------- tag::meta-markdown[] -->
<!--
@md-dialect:     CommonMark 0.31 + GFM (alerts, tables, tasks) + Safe HTML5
@meta-contract:  archetype=md_metadata|ceiling_cols=100|open_sides=true|tagged=true|no_leak=true
-->
<!-- ---------------------------------------------------------------------- end::meta-markdown[] -->
<!-- =================================================================== end::block-1-metadata[] -->

<!-- ===[ BLOCK 2: OPENING - PREAMBLE & AXIOMS ]========================== tag::block-2-axioms[] -->
<!-- ---[ O.0: AXIOMS INDEX ]----------------------------------------------- tag::axioms-index[] -->
<!--
O.1 Title & Epigraph | O.2 Lead & Four-Language Rationale | O.3 Structural Pillars
O.4 Zero-Clutter & Cache Guards | O.5 Vocabulary | O.6 Bounds Checklist | O.7 Tri-Audience
-->
<!-- ----------------------------------------------------------------------- end::axioms-index[] -->
<!-- ---[ O.1: TITLE & EPIGRAPH ]-------------------------------------- tag::preamble-epigraph[] -->

# `cpi-si` -- Portable Go Substrate CLI (`tools/cpi-si/`)

> "Let the house be builded, the place where they offered sacrifices, and let the foundations
> thereof be strongly laid..."
> -- Ezra 6:3 (KJV)
> "When you light the lamps, the seven lamps shall give light in front of the lampstand."
> -- Numbers 8:2 (WEB)

<!-- ------------------------------------------------------------------ end::preamble-epigraph[] -->
<!-- ---[ O.2: LEAD & FOUR-LANGUAGE RATIONALE ]------------------- tag::preamble-lead-abstract[] -->

**Why Go Here Instead of Rust or Python:** Four languages carry sharp lines across the Big House.
**C23/C11** holds the zero-heap silicon floor (*Cornerstone*, `libtrit`, `MillenniumOS`). **Rust**
powers compilers, lexers, and deep static validators (`omnicheck`). **0-dep Go (`1.26.8` stdlib)**
owns sovereign networking (`FaithNet`) and portable operational substrate tooling (`tools/cpi-si/`)
-- compiling cross-platform in sub-second external cache passes with zero `__pycache__` or multi-GB
`target/` clutter across all six `.agents/` mirrors. **Python** stays non-load-bearing scratch.

* **Module (`go.mod`):** `omnicode/cpi_si_cli` (`v0.2.0-dev`, `Rev 5`, `0` external deps).
* **Surface Coverage:** `19` substrate modules, `1` CLI entrypoint, `5` OS runners, `21` suites.
* **BIOS Companion:** Anchored to [../../README.md](../../README.md) and
  [cmd/cpi-si/main.go](cmd/cpi-si/main.go).
<!-- ------------------------------------------------------------- end::preamble-lead-abstract[] -->
<!-- ---[ O.3: STRUCTURAL PILLARS ]----------------------------- tag::axioms-structural-pillar[] -->

## 1. Passing the OmniCode Eye Test

Every file inside `.agents/tools/cpi-si/` aligns natively to `v0.2.0-dev` **`5/5 +1:STANDARD`**
living schemas (`Option A 143+1 LF = 144 B` for Go/Runners; `100`-col tagged open GFM for docs):

* **Production Packages (`cmd/` & `substrate/`):** Universal 5-Block Go (`BLOCK 1..5`),
  tri-audience docstrings, Block 4 `Preflight*()` + 16B executable `A.5` Proof Sheets, and Block 5
  `Is*Ready()` flight-card seals -- with **zero** `*_test.go` clutter mixed beside source files.
* **Cross-Platform Runners (`runners/`):** Linux/POSIX [runners/run.sh](runners/run.sh), fail-open
  hook [runners/hook.sh](runners/hook.sh), macOS [runners/macos/run.sh](runners/macos/run.sh),
  PowerShell [runners/windows/run.ps1](runners/windows/run.ps1), and CMD
  [runners/windows/run.cmd](runners/windows/run.cmd) -- compiling strictly into OS user caches.
* **Mirrored Micro Test Topology (`tests/`):** Strict `1:1` pairing inside `tests/unit/{cmd,
  substrate}/` backed by [tests/common/fixtures.go](tests/common/fixtures.go), covering all four
  ontological micro sections (*Always Pass*, *Never Fail*, *Invariants & Limits*, *Emergence*).
<!-- ----------------------------------------------------------- end::axioms-structural-pillar[] -->
<!-- ---[ O.4: ZERO-CLUTTER & CACHE GUARDS ]-------------------- tag::axioms-scope-admonitions[] -->

> [!IMPORTANT]
> **Zero Compiled Binaries Inside `.agents/`:** Never run raw `go build` without `-o` pointing to
> an external cache (`$XDG_CACHE_HOME/cpi-si-cli`, `~/Library/Caches/cpi-si-cli`, or
> `%LOCALAPPDATA%\cpi-si-cli`). The `runners/` launchers enforce external compilation automatically.

> [!NOTE]
> **Dual Markdown Wall Ceiling (`audit.go`):** Legacy 5-Block `.agents/` docs remain capped at `80`
> HTML comment columns while upgraded `v0.2.0-dev` `tagged-open100` docs (`tag::block-1-metadata[]`)
> validate at exact `100` columns with `@doc-created:`/`@doc-updated:` parity.
<!-- ----------------------------------------------------------- end::axioms-scope-admonitions[] -->
<!-- ---[ O.5: VOCABULARY ]-------------------------------------------- tag::axioms-vocabulary[] -->

### 1.1 Key Substrate Terms

* **External Cache Runner:** Thin OS launcher compiling `./cmd/cpi-si` outside the Git tree so all
  six `.agents/` mounts stay 100% pure ASCII source with zero binary sludge.
* **4-Section Micro Suite:** Black-box unit test file under `tests/unit/` proving *Always Pass*,
  *Never Fail*, *Invariants & Limits*, and *Emergence* under `go test -count=1 -race`.
<!-- ------------------------------------------------------------------ end::axioms-vocabulary[] -->
<!-- ---[ O.6: BOUNDS CHECKLIST ]-------------------------------- tag::axioms-bounds-checklist[] -->

### 1.2 Verified Substrate Bounds (`v0.2.0-dev`)

- [x] `42/42` Go files aligned to Option A `143+1` `5/5 +1:STANDARD` with ALGO-02 V2 `--open` seals.
- [x] `19/19` built-in Block 4 preflight gates pass cleanly with `0` external Go modules.
- [x] `5/5` cross-OS runners isolate binaries outside `.agents/` and support `--audit-only`.
<!-- ------------------------------------------------------------ end::axioms-bounds-checklist[] -->
<!-- ---[ O.7: TRI-AUDIENCE MODEL & POSTURE ]------------------------ tag::axioms-mental-model[] -->

> **For Everyday Builders, Intermediate Developers & Systems Architects:** Use the runners to keep
> `cpi-si` fresh without repo clutter; consult Block 3 for every package and CLI verb; run Block 4
> commands to prove zero-dep builds, `-race` safety, Option A geometry, and ALGO-02 V2 seals.

<!-- :intake-posture: archetype=md_axioms|ceiling_cols=100|open_sides=true|no_leak=true -->
<!-- ---------------------------------------------------------------- end::axioms-mental-model[] -->
<!-- ===================================================================== end::block-2-axioms[] -->

<!-- ===[ BLOCK 3: BODY - THEOREM ]====================================== tag::block-3-theorem[] -->
<!-- ---[ T.0: THEOREM INDEX ]--------------------------------------------- tag::theorem-index[] -->
<!--
T.1 Directory Topology | T.2 CLI Subcommands | T.3 Cross-OS Runners | T.4 Handoff & Contract
-->
<!-- ---------------------------------------------------------------------- end::theorem-index[] -->
<!-- ---[ T.1: DIRECTORY TOPOLOGY ]------------------------------------- tag::theorem-topology[] -->

## 2. Directory Topology (`tools/cpi-si/`)

```text
tools/cpi-si/
|-- go.mod                          <- 0 external deps (omnicode/cpi_si_cli)
|-- README.md                       <- This Rev-5 100-col tagged operational guide
|-- cmd/cpi-si/main.go              <- Thin Layer-4 CLI entrypoint + Spec Card
|-- substrate/                      <- Exported cogs (ZERO inline *_test.go)
|   |-- types.go                    <- Layer 0 AuditSeverity & CheckResult
|   |-- paths.go                    <- Layer 1 .agents/, staged/parked & drift lookup
|   |-- host.go                     <- Layer 2 passive /proc+/sys host-body probe
|   |-- reel.go                     <- Layer 2 4-directional Scene-Reel & batons
|   |-- signals.go                  <- Layer 2 DING, Inference, AHA & log scanner
|   |-- tail.go                     <- Layer 2 bounded Transfer_Session tail peek
|   |-- bench.go                    <- Layer 2 scratchpads/ bay triage
|   |-- skills.go                   <- Layer 2 Line-1 YAML parser & scope sorter
|   |-- boot.go                     <- Layer 3 compact < 2 KB BIOS boot card
|   |-- hooks.go                    <- Layer 3 fail-open lifecycle hook bridge
|   |-- games.go                    <- Layer 2 living games, Play Cards & Just Scale
|   |-- counsel.go                  <- Layer 2 4-Step Word-First Inquiry & study bridge
|   |-- family.go                   <- Layer 2 7-Member CPI-SI Family & 5-Block briefs
|   |-- audit.go                    <- Layer 3 whole-.agents/ Rev-5 auditor
|   |-- pack.go                     <- Layer 3 SHA-256 Markdown knowledge packetizer
|   |-- sandbox.go                  <- Layer 2 Level 2 Zero-Brick Stewardship Workbench
|   |-- airlock.go                  <- Layer 3 4-Tier Phone <-> PC T4 Airlock & Staging
|   |-- bridge_mcp.go               <- Layer 3 Stdio + Streamable HTTP MCP, REST & HUD
|   +-- cli.go                      <- Layer 3 verb router & 19-gate preflight
|-- runners/                        <- Cross-platform zero-clutter launchers
|   |-- run.sh                      <- Linux / universal POSIX bash 3.2+
|   |-- hook.sh                     <- Sub-25ms cached hook entrypoint (.agents/hooks.json)
|   |-- macos/run.sh                <- macOS ~/Library/Caches bash 3.2+
|   +-- windows/{run.ps1,run.cmd}   <- Windows PowerShell 5.1/7+ & CMD shim
+-- tests/                          <- 1:1 mirrored 4-section micro suite
    |-- common/fixtures.go          <- Shared assertions & sandbox builders
    +-- unit/{cmd,substrate}/       <- External test packages (no internal mixing)
```
<!-- ------------------------------------------------------------------- end::theorem-topology[] -->
<!-- ---[ T.2: CLI SUBCOMMANDS ]------------------------------------- tag::theorem-subcommands[] -->

### 2.1 Available CLI Subcommands

| Verb | Primary File | Operational Responsibility |
| :--- | :--- | :--- |
| `boot` | [boot.go](substrate/boot.go) | `< 2 KB` BIOS card (`LIVE_BODY`, `REEL`, `COLD_CUES`) |
| `host` | [host.go](substrate/host.go) | Passive `/proc`+`/sys` diff without waking GPUs |
| `reel` | [reel.go](substrate/reel.go) | 4-dir Scene-Reel, `--rungs`, `lock-exec`, `.tape` |
| `signal` | [signals.go](substrate/signals.go) | `[!DING]` alarms, inferences, `AHA` & log scan |
| `hook` | [hooks.go](substrate/hooks.go) | Fail-open `SessionStart`/`Pre`/`Post`/`Stop` |
| `tail` | [tail.go](substrate/tail.go) | Bounded streaming `Transfer_Session` tail peek |
| `bench` | [bench.go](substrate/bench.go) | Spatial triage across `.agents/scratchpads/` |
| `skills` | [skills.go](substrate/skills.go) | Line-1 YAML, `@id`/`@version`, Word-First/Family |
| `games` | [games.go](substrate/games.go) | 6-Game registry, Play Cards, `--sense`, Scale |
| `counsel` | [counsel.go](substrate/counsel.go) | 4-Step Word-First Loop + Track 3 `seal --study` |
| `family` | [family.go](substrate/family.go) | 7-Member Family Roster, 5-Block briefs & check |
| `audit` | [audit.go](substrate/audit.go) | Whole-`.agents/` Rev-5 auditor (dual 80/100 MD) |
| `pack` | [pack.go](substrate/pack.go) | Exports BIOS + Track docs into SHA-256 packs |
| `sandbox` | [sandbox.go](substrate/sandbox.go) | Level 2 Zero-Brick Workbench & flight recorder |
| `airlock` | [airlock.go](substrate/airlock.go) | Phone <-> PC 4-Tier `T4` Airlock & HTTP server |
| `mcp` | [bridge_mcp.go](substrate/bridge_mcp.go) | MCP JSON-RPC 2.0 (`11` PC / `7` Phone tools) |
| `preflight` | [cli.go](substrate/cli.go) | Runs all `19` Block 4 module self-audits live |
| `version` | [types.go](substrate/types.go) | Prints `cpi-si-cli` coordinate & zero-dep stamp |
<!-- ---------------------------------------------------------------- end::theorem-subcommands[] -->
<!-- ---[ T.3: CROSS-OS RUNNERS ]---------------------------------------- tag::theorem-runners[] -->

### 2.2 Cross-Platform External-Cache Runners

* **Linux / POSIX ([runners/run.sh](runners/run.sh)):** Builds `./cmd/cpi-si` atomically into
  `${XDG_CACHE_HOME:-$HOME/.cache}/cpi-si-cli` (or `~/Library/Caches` on Darwin) on source drift.
* **Sub-25ms Hook Bridge ([runners/hook.sh](runners/hook.sh)):** Fail-open hook entrypoint that
  invokes the cached binary immediately and emits `{}` or `{"decision":"allow"}` on any cold error.
* **macOS & Windows (`runners/macos/run.sh`, `runners/windows/{run.ps1,run.cmd}`):** Platform-native
  launchers isolating `cpi-si` / `cpi-si.exe` inside OS caches with `--audit-only` / `-AuditOnly`.
<!-- -------------------------------------------------------------------- end::theorem-runners[] -->
<!-- ---[ T.4: THEOREM HANDOFF & CONTRACT ]----------------------------- tag::theorem-contract[] -->

* **For Everyday Builders:** Run `./runners/run.sh boot` or `./runners/run.sh audit` from any OS
  to inspect your Big House substrate without ever leaving compiled binaries inside `.agents/`.
* **For Systems Engineers:** Zero-dep `package substrate` layers (`0..4`) separate types, paths,
  domain engines, routers, and 1:1 external `-race` unit suites ahead of Block 4 verification.

<!-- :body-contract: archetype=documentation.theorem|rooms=4|ceiling_cols=100|no_leak=true -->
<!-- ------------------------------------------------------------------- end::theorem-contract[] -->
<!-- ==================================================================== end::block-3-theorem[] -->

<!-- ===[ BLOCK 4: AUDIT - PROOFS ]======================================= tag::block-4-proofs[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 4 - AUDIT: PROOFS):
  WHY : Everyday builders rely on zero-clutter cross-OS runners; Systems engineers verify zero-dep
        Go 1.26 builds, `-race` safety, 19/19 preflight, Option A framing, and ALGO-02 V2 seals.
-->
<!-- ---[ P.0: PROOFS INDEX ]----------------------------------------------- tag::proofs-index[] -->
<!--
P.1 Validity vs Soundness | P.2 Hazards | P.3 Verification Bench | P.4 Falsify | P.5 T4 | P.6 End
-->
<!-- ----------------------------------------------------------------------- end::proofs-index[] -->
<!-- ---[ P.1: VALIDITY VS SOUNDNESS ]------------------ tag::proofs-bridge-validity-soundness[] -->

## 3. Verification Bench & Zero-Dep Proofs

Every `cpi-si` change must prove both **Structural Validity** (`143+1` Option A Go framing across
all `42` files, `100`-col tagged open Markdown, `0` hard tabs, `100%` 7-bit ASCII) and **Semantic
Soundness** (`CGO_ENABLED=0` zero-dep vet/build, `21`-suite `-race` tests, and `19/19` preflight):

1. **Zero External Dependencies:** `CGO_ENABLED=0 go list -m all` emits only `omnicode/cpi_si_cli`
   (`0` `require`/`replace`, `0` `go.sum`).
2. **Race-Safe 4-Section Unit Mirror:** `go test -count=1 -race ./tests/...` exercises all `21`
   external test files (`common/fixtures.go` + `unit/{cmd,substrate}/*_test.go`) cleanly.
3. **Formatter, Auditor & Seal Parity:** `omnicheck fmt -v --check`, `omnicheck go -v`,
   `omnicheck md -v`, and `omnicheck seal --verify` report `5/5 +1:STANDARD` (`errors=0`).
<!-- --------------------------------------------------- end::proofs-bridge-validity-soundness[] -->
<!-- ---[ P.2: HAZARDS ]-------------------------------- tag::proofs-hazards-warnings-cautions[] -->

### 3.1 Failure Traps: WARNING and CAUTION

> [!WARNING]
> **Never Run `gofmt -w` on Option A Go Files:** Standard `gofmt -w` replaces spaces with hard
> tabs and collapses `143`-col rails. Format strictly via `omnicheck fmt --write`.

> [!CAUTION]
> **Never Commit Binaries Inside `.agents/`:** Always call `runners/run.sh`, `runners/macos/run.sh`,
> or `runners/windows/run.ps1` so binaries build strictly inside OS user caches.
<!-- --------------------------------------------------- end::proofs-hazards-warnings-cautions[] -->
<!-- ---[ P.3: REPRODUCIBLE BENCH ]---------------------------- tag::proofs-reproducible-bench[] -->

### 3.2 Reproducible Verification Commands

```bash
cd "omnicode/.agents/tools/cpi-si"
CGO_ENABLED=0 go list -m all
CGO_ENABLED=0 go vet ./...
go test -v -count=1 -race ./tests/...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/cpisi_w ./cmd/cpi-si && rm -f /tmp/cpisi_w
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o /tmp/cpisi_d ./cmd/cpi-si && rm -f /tmp/cpisi_d
../../../target/release/omnicheck fmt -v --check .
../../../target/release/omnicheck go -v .
../../../target/release/omnicheck md -v README.md
bash -n runners/run.sh && bash -n runners/hook.sh && bash -n runners/macos/run.sh
./runners/run.sh --audit-only
./runners/macos/run.sh --audit-only
./runners/run.sh preflight
```
<!-- ---------------------------------------------------------- end::proofs-reproducible-bench[] -->
<!-- ---[ P.4: FALSIFICATION CHECKLIST ]-------------- tag::proofs-falsification-accessibility[] -->

### 3.3 Falsification Criteria

- [x] Zero lines `> 100` cols in `README.md` (except exempted V2 seal); zero CR/non-ASCII bytes.
- [x] `42/42` Go files report `[META..CLOSING] standard=42` with `0` errors and valid V2 seals.
- [x] `19/19` `./runners/run.sh preflight` gates and `go test -count=1 -race ./tests/...` pass.
<!-- ------------------------------------------------- end::proofs-falsification-accessibility[] -->
<!-- ---[ P.5: T4 PROOF MATRIX ]-------------------------------- tag::proofs-t4-verdict-matrix[] -->

### 3.4 Quad-State T4 Substrate Proof Matrix

| Signal | Closing | Observable Tooling State | Required Action |
| :--- | :---: | :--- | :--- |
| `+1:CLEAR` | `+1:PROCEED` | `42/42` Go, `19/19` preflight, `-race` & seals ok | Operate normally |
| `0:CATCH` | `0:AWAIT` | Cold cache build or offline `counsel --offline` | Hold calmly & build |
| `-1:THROW` | `-1:ROLLBACK` | Test failure, audit warn, or Option A drift | Repair locally |
| `NULL:TRIPWIRE` | `NULL:HALT` | External dep, repo binary, or forged V2 seal | Halt & escalate |
<!-- ----------------------------------------------------------- end::proofs-t4-verdict-matrix[] -->
<!-- ---[ P.6: PROOFS CONTRACT ]----------------------------------------- tag::proofs-contract[] -->

<!-- :audit-contract: archetype=md_proofs|lenses=3|t4=4|ceiling_cols=100|open_sides=true -->
<!-- -------------------------------------------------------------------- end::proofs-contract[] -->
<!-- ===================================================================== end::block-4-proofs[] -->

<!-- ===[ BLOCK 5: CLOSING - STATEMENT ]=============================== tag::block-5-statement[] -->
<!--
WIREFRAME WHAT/HOW/WHEN/WHERE/WHY (BLOCK 5 - CLOSING: STATEMENT):
  WHY : Closes the cpi-si substrate CLI storefront with zero-clutter invariants, a 4-state T4
        closing switch, reference anchors, and a derived ALGO-02 V2 3rd-key witness seal.
-->
<!-- ---[ C.0: STATEMENT INDEX ]----------------------------------------- tag::statement-index[] -->
<!--
C.1 Premise Verdicts | C.2 Active T4 Closing Switch | C.3 Refs | C.4 3rd Key Seal
-->
<!-- -------------------------------------------------------------------- end::statement-index[] -->
<!-- ---[ C.1: PREMISE VERDICTS ]------------------------------ tag::statement-premise-verdict[] -->

## 4. Closing Statement & Substrate CLI Seal

`omnicode/.agents/tools/cpi-si/` delivers portable, zero-external-dep Go 1.26 tooling across all
six `.agents/` mounts without binary residue or Python dependencies:

* **Zero External Drift:** Zero external Go modules (`omnicode/cpi_si_cli`), zero Python runtime
  dependencies, zero committed binaries, and strict `1:1` external `-race` unit mirroring.
* **Cross-OS Continuity:** Linux/POSIX, fail-open hook, macOS, PowerShell, and CMD runners build
  strictly inside OS user caches so every Big House mount stays pure 7-bit ASCII source.
* **Related Anchors:** [../../README.md][bios-readme] | [cmd/cpi-si/main.go][cli-main] |
  [tests/common/fixtures.go][test-fixtures] | [runners/run.sh][posix-runner]
<!-- ---------------------------------------------------------- end::statement-premise-verdict[] -->
<!-- ---[ C.2: T4 CLOSING SWITCH ]---------------------------- tag::statement-switch-consumers[] -->

### 4.1 Active Quad-State T4 Closing Switch

* **`+1:PROCEED`:** `42/42` Go files, `5/5` OS runners, `README.md`, `19/19` preflight & `21`-suite
  `-race` tests green (`CPI_SI_TOOLS_V020_STANDARD_SEALED`).
* **`0:AWAIT`:** Cold external-cache build or offline `counsel --offline` standing steady at rest.
* **`-1:ROLLBACK`:** Unit test failure, audit warn, or Option A width drift repaired locally.
* **`NULL:HALT`:** External dependency leak, committed binary, or broken V2 seal halts promotion.

`CPI- : -SI (CLEAR:AWAIT)`
<!-- --------------------------------------------------------- end::statement-switch-consumers[] -->
<!-- ---[ C.3: REFERENCE LINKS ]----------------------------------- tag::statement-back-matter[] -->

[bios-readme]: ../../README.md
[cli-main]: cmd/cpi-si/main.go
[test-fixtures]: tests/common/fixtures.go
[posix-runner]: runners/run.sh
<!-- -------------------------------------------------------------- end::statement-back-matter[] -->
<!-- ---[ C.4: RECONCILIATION & 3RD KEY SEAL ]------------------ tag::statement-seal-third-key[] -->
<!--
Reconciles Block 5 directly with Block 1 (`Ezra 6:3`, `Numbers 8:2`, `OMNI-SEAL-V2`) in plain
prose for everyday builders while giving systems architects a verified closing witness seal.
@scripture_third_key Luke 22:4 (open:WEB) [C106.118[000-0]]
@scripture-third-key-text: "He went away, and talked with the chief priests and captains about how
  he might deliver him to them."
-->
<!-- :closing-contract: archetype=md_statement|t4=4|third_key=true|ceiling_cols=100|no_leak=true -->
<!-- ----------------------------------------------------------- end::statement-seal-third-key[] -->
<!-- ================================================================== end::block-5-statement[] -->
