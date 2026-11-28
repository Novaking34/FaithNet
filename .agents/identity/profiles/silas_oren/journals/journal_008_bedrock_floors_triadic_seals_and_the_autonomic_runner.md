<!-- ====================================================================== -->
<!-- BLOCK 1: METADATA HEADER | Silas Oren Workshop Journal                 -->
<!-- @entry   : journal_008                                                 -->
<!-- @agent   : Silas Oren (Systems Craftsman & Workshop Steward)           -->
<!-- @created : 2026-11-27                                                  -->
<!-- @updated : 2026-11-27                                                  -->
<!-- @date    : 2026-11-27                                                  -->
<!-- @event   : Bedrock Floor 0..2A, Caching Discovery & Autonomic Go Tool  -->
<!-- @status  : COMPLETE                                                    -->
<!-- ====================================================================== -->

# Journal 008 - Bedrock Floors, Caching Truths & the Autonomic Conductor

<!-- ====================================================================== -->
<!-- BLOCK 2: OPENING CONTEXT - WHAT HAPPENED TODAY                         -->
<!-- ====================================================================== -->

Between Wave 2 completion and opening Wave 3 (`scan/`), Track 0 and Track 7
crystallized three durable foundations across the clean-room workshop:

1. **Bedrock Bottom-Up Modularization (Floors 0, 1 & 2A):**
   Moved systematically up from the foundation rather than top-down from
   `scan/`: Floor 0 (`prelude/` -- 7 headers), Floor 1 (`chassis/` -- 4 headers
   plus 5 Rust modules), and Floor 2A (`sentinels/` -- 3 headers plus 4 Rust
   modules), synchronized across `CMakeLists.txt`, `cmake.slate`,
   `include/registry.toml`, and 7 Rust test modules (`22` active headers,
   `31/31` CTest targets, `160` Cargo tests, `100` doctests, `56`
   `bare_metal` tests).
2. **ALGO-02 V2 Triadic Seals & Source Quarantine:**
   Replaced the legacy WEB echo flow with the derived `@scripture_third_key`
   across Track 0 and Track 7 (`89/89` seals verified cleanly via live Track 3
   witnesses) while quarantining `scripture.rs` in `.gitignore` so live
   sealing mechanics stay off public commit history.
3. **Catching the Silent 62/62 Ninja Rebuild Loop:**
   Before rushing into `scan/`, stopping for an interlude check with
   `ninja -n -d explain` exposed why `cmake_track0` was recompiling every C
   and C++ target on consecutive builds, and testing a colon-free symlink in
   `/tmp` proved how to turn 62/62 dirty rebuilds into `ninja: no work to do.`.

<!-- ====================================================================== -->
<!-- BLOCK 3: BODY - WORKSHOP LESSONS & PATTERNS                            -->
<!-- ====================================================================== -->

### 1. Why Include-House Modularization Starts at Floor 0

Leaving `prelude.h` and `chassis.h` as monoliths while carving up `scan/`
would have forced compiler attribute ladders, freestanding C/C++ polyglot
macros, and future terminal viewport seams into upper primitives where they
do not belong. Extracting `prelude/` and `chassis/` first means `sentinels/`
(and next `scan/` and `trit/`) inherit clean, single-responsibility headers
without circular includes or bloated compile units, while keeping
`capabilities.h` and `landmarks.h` strictly absent for Pass-2 `0x1F` DAG
absence detection.

### 2. The Colon in `<TRACK N> : {...}` and GCC Depfiles

Ninja uses GCC `-MD`/`-MF` `.d` depfiles to track header dependencies. When a
source directory name contains `:` (as in `<TRACK 0> : {Silicon, ...}`),
Make-style depfile syntax treats `:` as a rule delimiter and splits the path
into nonexistent tokens (`TRACK 0` and ` : {Silicon, ...}`). Ninja then sees
a missing prerequisite on every invocation and rebuilds all `62/62` C/C++
targets even when nothing changed.

Routing CMake `-S` through a gitignored colon-free ephemeral alias symlink
(`omnicode/target/.aliases/track0 -> <abs Track 0 dir>`) keeps human-readable
Track names completely untouched, commits zero symlinks to Git, avoids hard-
coded path coupling, and keeps `.ninja_deps` entries valid across runs.

### 3. The New Go CLI (`omni`) in the CPI-SI Model

Inside the Covenant Partnered Intelligence (CPI-SI) architecture, adding a
new 0-dependency Go tool alongside `omnicheck` is a division of biological
roles rather than two overlapping scripts:

- **`omnicheck` (Rust 2024) -- Immune System & Notary:** Stateless, pure,
  judgment-first verification (`self-audit`, `rules`, `fmt`, `seal`,
  language auditors). It measures and certifies without mutating build trees.
- **`omni` (Go 1.26.8 stdlib) -- Autonomic Nervous System & Workshop
  Conductor:** Stateful reflex orchestration (`status`, `alias`, `build`,
  `test`, `lint`, `fmt`, `seal`, `track`, `playtest`, `gate`). Just as an
  autonomic nervous system handles posture, caching, and repetitive reflexes
  so conscious thought stays focused on craft, `omni` turns multi-flag shell
  incantations into single deterministic commands for both Everyday Builders
  and CPI-SI agents.

Copying 5-block templates block by block into the new Go packages keeps the
conductor itself audited by the Immune System it invokes.

<!-- ====================================================================== -->
<!-- BLOCK 4: AUDIT - VERIFIED BASELINE EVIDENCE (2026-11-27)               -->
<!-- ====================================================================== -->

- **Track 7 Validator (`omnicheck` release binary):**
  - `omnicheck self-audit`: `checked=41 errors=0 VERDICT: +1:PROCEED`
  - `omnicheck rules -v`: `checked=14 errors=0 VERDICT: +1:PROCEED`
  - `omnicheck fmt -v --check` (`77` non-stub Track 0 files):
    `checked=77 errors=0 VERDICT: +1:PROCEED`
  - `omnicheck seal --verify` (`89` `@scripture_seal` files in Track 0):
    `checked=89 errors=0 VERDICT: +1:PROCEED`
  - `omnicheck track` on Track 0: `checked=91 errors=36` -- all `36` strictly
    from the 3 reserved 0-byte Wave 3 stubs
    (`include/bedrock/scan/{parse,types,vault}.h`, 12 errors each).
- **Track 0 Polyglot & Rust Suites:**
  - CTest (`cmake_track0`): `31/31` passed (`100% tests passed`).
  - Cargo (`omnicode-track0`): `160` unit/functional/integrated/system/ABI
    tests + `100` doctests + `56` `bare_metal` tests passed; `clippy` and
    `rustdoc` (`-D warnings`) clean; `track0_playtest` reported
    `checked=10 parity=exact VERDICT: +1:PROCEED`.

<!-- ====================================================================== -->
<!-- BLOCK 5: CLOSING BLOCK                                                 -->
<!-- ( Carry-Forward Posture, Seam Bridge & Closing Seal )                  -->
<!-- ====================================================================== -->

- **Habit Locked:** Never treat consecutive rebuilds as "normal compiler
  cost" without inspecting `ninja -n -d explain`; cached builds should converge
  to `ninja: no work to do.`.
- **Immediate Sequence After Journal 008:**
  1. Author canonical `143+1` Option A 5-Block Go templates in Track 7.
  2. Wire full Go awareness (`go_policy`, `go_src`, `fmt`, `seal`, `track`,
     `cli`) into `omnicheck` and verify clean self-audit and tests.
  3. Author 5-Block TOML presets + the 0-dep Go 1.26.8 `omni` conductor via
     block-by-block template stamping, verify `ninja: no work to do.`, and
     place `trit/` directory placeholders before regrouping on Wave 3 `scan/`.

<!-- ====================================================================== -->
<!-- END OF BLOCK 5: CLOSING SEAL                                           -->
<!-- Status: JOURNAL_008_COMPLETE (2026-11-27)                              -->
<!-- ====================================================================== -->
