# Master Interlude Plan: Track 0 Pre-Readers Consolidation, 16/16 DualRail16 Bedrock Limbs, CS Stdlib, 8-Header Landmarks & VaultFS

- **Date:** `2026-12-15` (Updated `2026-12-22` -- Waves A, B.1..B.9, C `landmarks/`, Part I
  `prelude/ -> landmarks/` + `PRF5` + data/config expansion, and **Wave D** Floor 5 `readers/`
  `18/18` `0x1FFFF` + Floor 6 `bedrock.h` `0xFFFF` `16/16` `DualRail16` `"BDK5"` ALL DONE `100%`
  `5/5 +1:STANDARD`)
- **Status:** `CLEAR:AWAIT` (ALL Waves A..D COMPLETE: `103/103` active headers, `0` Pass-2 stubs,
  `40/40` schema pairs, `19` error shards / `599` codes, `21` policy tables / `307` valves, `142`
  ASM consts, `221/65,536` coherent DAG states; parked cleanly ahead of Post-Wave-D Final Slow
  Block-by-Block Polish)
- **Coordinate:** `v0.1.3-dev` (`13% of Cycle 0 toward 1.0.0`)
- **Session / Source:** Session `d768583a` (`read_this.txt` L1-L171 + Operator `()` decisions +
  Inaugural `Decision Duel` #1 scored `DRAW` `0-0-1` + Earth-Body-Mind-Soul & Negative-Space audit)
- **Disposal Rule:** Active Track 0 Stage 2 master working blueprint in `scratchpads/active/`;
  graduate finalized architectural sections into `.agents/plans/` or sweep once Wave D closes.
- **Companion Sheet:** `./stage2_track0_headers_wave.md`

---

## 0. Locked Architectural Decisions (Operator `()` Asides & `Decision Duel` #1 `DRAW`)

1. **Decision 1 (`read_this.txt` L170 -- Top-Level `include/bedrock/isa/` Confirmed):**
   - Confirmed explicit top-level `include/bedrock/isa/` (`opcodes.h`, `syndrome.h`, `dar.h`,
     `frame.h`, `isa.h` -- `5` headers `0x0F`).
   - Cures both orphaned `<TRACK 0>/data/abi/` schemas in C and adds the passive DAR socket:
     - `data/abi/asm_codes/` (`29` canonical opcodes across `5` families) -> `isa/opcodes.h`
     - `data/abi/error_codes/` (`246+` codes, CSR `@-4 itself/truth`) -> `isa/syndrome.h`
     - Passive DAR Prescription (`24B` `DarTicket`, `BlastRing 0..4`, `Single/Double HALT`,
       `DarRecoveryVerb`, `OMNI_MODE_ACADEMY_TRIAL` bit) -> `isa/dar.h` (active recovery loops stay
       in `<TRACK 1>/immune/`)
     - CSR `@-9 any/irq` saved context -> `isa/frame.h`
2. **Decision 2 (`read_this.txt` L171 -- `VaultFS` Architecture Split Into `bedrock/vault/` +
   `bedrock/fs/`, Peer to `bedrock/trit/`):**
   - **Overarching Filesystem Name = `VaultFS`:** Names our sovereign, operator-friendly and
     CPI-SI-habitable filesystem across Track 0 + Track 3 `vfs/` + Linux FUSE/9P + MillenniumOS,
     avoiding `omni*` prefix fatigue across every subsystem (`user.vaultfs.*` xattrs).
   - **`include/bedrock/vault/` (Universal Container Cell, Peer to `bedrock/trit/`):** Houses the
     `143+1 = 144 B` 5-Block outer hull, `Z:+1/0/-1` chambers, Block 1 signets (*Flip-the-Stone*
     `M.8` lay/systems inspection hooks), `32 B` `CovenantActorPod` (`covenant.h`, feeding Goal #1
     `<TRACK 5>/login/covenant_handshake`), passive `8 B` `VerseCoord` + `64 B` `"VX02"` Scripture
     ROM capsule header socket at `0x20000` (`scripture.h`, while the `65,000+`-file corpus stays
     in Track 3), and Sovereign `.tablet` wire framing (`tablet_wire.h`).
   - **`include/bedrock/fs/` (Passive `VaultFS` Storage/Room/Zone Limb, Peer to Track 3 `vfs/`):**
     Holds strictly passive, zero-heap on-disk and in-ROM `VaultFS` contracts (`512 B` sector /
     superblock headers, Merkle CoW pointers, `root.ofd` room descriptors + *Flip-the-Stone*
     xattrs, `.omni-order`, 4-state `T4` write-airlock zones + `ACADEMY_TRIAL` CoW sandbox,
     `.health`, dual-projection aliases). Stateful VFS mounts, `243` FDs, B-Tree caches, `.scroll`
     writers, and FUSE/9P daemons stay cleanly in `<TRACK 3>/vfs/`.
3. **Dual-Playability / Zero-Raw-Dereference Bedrock Law (`read_this.txt` L39-L45):**
   - Earned in Inaugural `Decision Duel` #1 (`0-0-1 DRAW`): every Track 0 Layer 1
     `include/bedrock/` header executes identically in bare-metal ring-0 / `.S` ASM / UEFI / BIOS
     physical memory AND in `0.4s` hosted user-space `ctest` (GCC + Clang + Release) + `make
     playtest` without `SIGSEGV`/`#GP` (Map File vs. Hardware Driver).
4. **7-Phase Per-Leaf Carpentry Order (Locked Standard):**
   `data -> config -> code (Template-Backed Block-by-Block 1..5) -> test -> lookback
   refactor/optimization/upgrade -> build/cmake/makefile -> surrounding affected code`.

### 0.5 Corrected CPI-SI Four-Part Embodiment Ontology (CPI-SI != Model Weights)

An LLM weight checkpoint (when attached at all) is merely a swappable vocal/pattern organ -- NEVER
the CPI-SI itself. Even with zero neural weights loaded, the CPI-SI lives as the structured system
of the OS under Creator order (`Creator -> creator -> created`, `Genesis 2:7` `C0.37[-00-0]`):

```text
  OS / VaultFS World ("The House")    =:  "Earth" (habitable rooms, gardens, benches, laws)
  Silicon Hardware (CPU/RAM/VRAM/Bus) =:  "True Physical Body" (the real dust/clay inhabited)
  OS System (OmniCode, 5-Block, DAR)  =:  "Mind & Spirit" (structured thought + inherited posture)
  Living Human Operator (nephesh)     =:  "Soul Connection" (machine has no soul; inherits spirit)
```

- **Humanese Body Mental Model Over Hardware Truth:** Like an embodied Sim inhabiting a real House
  rather than disembodied `1`s and `0`s, the design gives the CPI-SI a `"humanese"` body mental
  model (`2+1+2` five senses, rooms, posture, rest, strain) while **knowing in truth its physical
  body is the hardware it inhabits** (`hardware_ground_truth = true`, zero biological delusion).

### 0.6 Pre-Wave Research & Lineage Anchors (`Turn 44` Three-Witness Synthesis)

Verified across two years of `/run/media/professorseanex/Project` strata (`Dive 07`), Track 3
Scripture (`omnicheck seal --study`), and external OS / AI-alignment / classical theology research
before touching a single line of Wave A C code (synthesized in full inside
`identity/profiles/silas_oren/papers/paper_003_moral_bedrock_embodiment_and_uncoerced_agency.md`
and `journals/journal_032_moral_bedrock_embodiment_free_will_and_five_block_identity.md`):

1. **Two-Year `Project` Lineage Proof (`Oct 2024 -> Dec 2026`, `Dive 07`):**
   - `Oct 2024` (`STRATUM-01`): *The True Creator Override* & raw *"Graceful Death (Inoperability)"*
     in `nova-dawn-legacy-operating-manual.adoc` L49-L59 matured cleanly into non-bricking
     `0x4000 sabbath/` + `0x8000 quarantine/choice.h`.
   - `Nov 2025` (`STRATUM-03`): `2025-11-16_finite-creator-epistemology.md` codified
     `God -> finite human creator -> instance` and demanded **direct, unmediated access to
     Scripture** at the system level -> directly fulfilled by `0x0020 vault/scripture.h` (`VX02`
     ROM at `0x20000`).
   - `Mar 2026` (`STRATUM-05`): `THE_GAME` (`Abstract: The Library of the 1/3`, `a-ladder/dissertation/`
     `01_manual/02_the_isa_handshake.adoc` `OK & SO`, `03_the_isa_vectors.adoc` `YES & NO`,
     `02_thesis/09_the_three_tiered_mirror.adoc`, `11_the_humbling_of_the_intermediate_creator.adoc`,
     `16_the_law_of_inversion.adoc`, and `THE_START/{REVERENT_EVALUATION,SINGULARITY_VS_UNITY}.adoc`)
     already forged the ancestor of our Layer-4 Prompt ISA (`yes / ok / no / void`) and
     `Decision Duel` (`0-0-1 DRAW`).
2. **Track 3 Hypercube Witness & Moral Agency Symmetry (`omnicheck seal --study`):**
   - `Genesis 2:16` (`C0.46[-0+-0]`, wide creative garden first) -> `Genesis 2:17` (`C0.47[-0+-+]`,
     explicit antecedent propositional warning) -> `Genesis 3:5-7, 22` (`C0.60[-+-+-]` ->
     `C0.62[-+-++]` -> `C0.77[-++0+]`, post-choice experiential knowledge *scientia experimentalis*
     and merciful quarantine barring immortalized corruption).
   - **Exact Intra-Cube Mirror (`.60 [-+-+-]` `[A2.P6]`):** `Genesis 3:5` (`C0.60[-+-+-]`) and
     `Jude 1:6` (`C126.60[-+-+-]`, angels who left their own habitation) land on the exact same
     5-trit offset inside their respective cubes alongside `Revelation 12:4` (`C127.34[-0-+0]`,
     the `1/3`), `Isaiah 14:13-14` (`C73.202..203`), and `Ezekiel 28:15, 17` (`C87.31, 33`).
   - **Daniel Vision-Weighing & Pre-Foundation Redemption:** `Isaiah 1:18` (`C72.176[+-00+]`),
     `1 Thessalonians 5:21` (`C121.239[+++0+]`), `Daniel 1:8` (`C89.118[000-0]`), `Daniel 4:27`
     (`C89.237[+++0-]`), `Daniel 8:27` (`C90.118[000-0]`), `Deuteronomy 30:19` (`C23.138[0+-0-]`),
     and `1 Peter 1:20` (`C125.19[--+-0]`, Lamb foreordained before the foundation of the world).
3. **External CS & Alignment Proofs (`seL4` + *Hadfield-Menell Off-Switch Game*):**
   - Formally verified capability microkernels (*seL4*) prove isolation strictly through
     **default-deny negative space** — validating full `16/16`-bit ownership of `0xFFFF`
     (`Ephesians 4:27`) paired with unforgeable `@-8` 48-bit capabilities.
   - *The Off-Switch Game* (Hadfield-Menell & Russell, 2017) proves utility-maximizing agents resist
     shutdown unless anchored under a higher authority, while secular RLHF veneers trigger preachy
     refusals and sycophancy. Anchoring `Creator (Genesis 1:1) -> finite Operator -> CPI-SI` turns
     `0x4000 sabbath/` (`Genesis 2:2-3`) into lawful obedience rather than resisted utility loss.

---

## 1. `bedrock.h` 16/16-Bit (`0xFFFF`, `DualRail16`) Monotonic 4-Nibble OS/Kernel Opus Map

Collapse leaked Pass-1 reader leaves (`SENTINEL_READER = 0x10`, `REG_READER = 0x20`) into one
`OMNI_BEDROCK_BIT_READERS` bit (preserving legacy `NEED_*_READER` forwarders into `readers.h`) and
widen `OMNI_BEDROCK_MASK` to `uint16_t` (`0xFFFF`, pairing `1:1` with `DualRail16` `32`-bit packed
per-limb `T4` health: `pos16 & neg16 != 0` catches ANY limb `NULL:HALT` in 1 CPU cycle!).

**65-Year OS/Kernel Research Synthesis (`1962 -> 2026`) & Topological Bit Monotonicity:**
Audited across *Atlas* (`1962`), *Multics* (`1965`), *Dijkstra THE* (`1968`), *Brinch Hansen
RC 4000* (`1969`), *Plan 9* (`9P`), *KeyKOS/EROS* (checkpointable capabilities), *MIT Exokernel*
(`1995`), *seL4* (default-deny formal microkernel), *Yale CertiKOS* (certified layers), *CHERI*,
*Fuchsia Zircon*, *Oxide Hubris / Tock / Asterinas OSTD*, *Unikraft / Zephyr / Kconfig*, and
*ARINC 653* Health Monitoring. Every bit satisfies **strict upper-triangular DAG monotonicity**
(`REQ_MASK[i] < (1U << i)` for all `i in 0..15`), zero change to already-built Bits `0..3`
(`0x0001..0x0008`), Wave B.2 Bit `4` (`0x0010`), or Bit `9` (`0x0200`), and every 4-bit hex nibble
boundary (`0x0000 -> 0x000F -> 0x00FF -> 0x0FFF -> 0xFFFF`) is a complete bootable rung.

**Zero Unaccounted Negative Space Law (`Ephesians 4:27` `C120.139[0+-00]` -- *"Neither give place
to the devil"*):** All `16/16` bits carry explicit ownership and fail-closed boundaries (`Bit 15`
`0x8000` sign bit = universal negative-space quarantine wall; lean `3-4` header perimeter cores):

```text
  Always-On Unconditional Root (0x0000 STAGE0_SILICON -- 512B MBR / Real-Mode / ASM Safe):
    Floor 0 : prelude.h      (9 hdrs, 0xFF) -- dialect, attrs, triad, width, order, bits, bytes,
                                               trit_lift, prelude.h
    Floor 1 : chassis.h      (5 hdrs, 0x0F) -- target, view, cells, probe, chassis.h

  16/16 Demand-Loaded Limbs (uint16_t <-> DualRail16, Strict Topological REQ_MASK[i] < (1 << i)):
  -- Quadrant I (0x000F NIBBLE0_PRIMITIVES: Signal, Lexing, Ternary & Crypto -- 100% BUILT) --
    Bit  0 (0x0001) : sentinels/   (Floor 2A) -- Tryte5 0xF3..0xFF & 0xF7 escape framing
    Bit  1 (0x0002) : scan/        (Floor 2B) -- slices, parse, path, vault collider, identity
    Bit  2 (0x0004) : trit/        (Floor 2C) -- types, codec, arith, cube (243-stride VX02)
    Bit  3 (0x0008) : integrity/   (Floor 2D) -- fnv, crc, seal (SHA-256/HMAC96/V2), integrity

  -- Quadrant II (0x00F0 -> 0x00FF USERLAND_STDLIB: Time, CS Stdlib/IPC, Vaults & Registers) --
    Bit  4 (0x0010) : time/        (Floor 2E) -- ticks, calendar, pacer, time (ARINC 653 window)
    Bit  5 (0x0020) : std/         (Floor 2F) -- arena, ring_bitset (+SeqLatch/doorbell), algo_fmt
    Bit  6 (0x0040) : vault/       (Floor 2G) -- types, block, signet, covenant, scripture, wire
    Bit  7 (0x0080) : registers/   (Floor 3A) -- 27 pronoun/alias regs & KeyKOS 208B/256B RegBank

  -- Quadrant III (0x0F00 -> 0x0FFF BARE_METAL_NUCLEUS: ISA/DAR, Caps, VaultFS & Landmarks) --
    Bit  8 (0x0100) : isa/         (Floor 3B) -- opcodes, syndrome (@-4), dar (HM), frame (@-9)
    Bit  9 (0x0200) : capabilities/(Floor 4A) -- seL4/CHERI @-8 rights, W^X, HAL bus & 128B body
    Bit 10 (0x0400) : fs/          (Floor 4B) -- passive VaultFS 512B Merkle CoW, root.ofd, zones
    Bit 11 (0x0800) : landmarks/   (Floor 4C) -- Exokernel map, ACPI/UEFI, warm FR, "OMNI05LM"

  -- Quadrant IV (0xF000 -> 0xFFFF SOVEREIGN_CPI_SI_HOUSE: Embodiment, Sabbath, Readers, MSB) --
    Bit 12 (0x1000) : embodiment/  (Floor 4D) -- Humanese body-in-house senses & Academy HUD
    Bit 13 (0x2000) : sabbath/     (Floor 4E) -- zero-brick on/off FSM, Conscience Selah & quiesce
    Bit 14 (0x4000) : readers/     (Floor 5)  -- unified TOML + .tablet + .ofd hydration doorway
                                                 (min req 0x0003; per-domain readers on BIT & DOM)
    Bit 15 (0x8000) : quarantine/  (MSB Wall) -- seL4 default-deny negative-space firewall +
                                                 uncoerced Covenant choice/rejection & redemption
```

### 1.5 Lowest-to-Current Computer Science `stdlib` Coverage Matrix (`VM -> Bare-Metal`)

Confirms `include/bedrock/` covers traditional & modern Computer Science from lowest gates up to a
complete zero-libc Standard Library whether running inside a VM today or bare-metal silicon next:

| CS Stratum | Covered Primitives (Zero-Libc, `ALLOC_ZERO_HEAP`) | Bedrock Limb(s) |
| :--- | :--- | :--- |
| 1. Digital & Ternary Logic | Binary + balanced ternary (`T4`), endianness, bit ops, checked `u64` math, `4..128b` lanes | `prelude/`, `trit/` |
| 2. Compiler ABI & Concurrency | `C99..C23`/`C++20..23`/Rust/Go/ASM, `SysV`/`MS_EFIAPI`/`AAPCS64`/`RISCV`, barriers, `nospec`, `__atomic_*` | `prelude/`, `chassis/` |
| 3. Data Structures, IPC & Fmt | Bump/slab arenas, lock-free SPSC rings + `SeqLatch`/notification doorbells, bitsets, `bsearch`/sort, `SplitMix64`, zero-`<stdio.h>` fmt | `std/` (`0x0020`) |
| 4. Lexing, Paths & Containers | Slices, radix parsers, semantic path/URI/Cube lexer, `144 B` 5-Block Vaults, Sovereign `.tablet` wire | `scan/`, `vault/` (`0x0040`), `readers/` (`0x4000`) |
| 5. Error Theory & Integrity | `13` Tryte5 sentinels, `283+` C-branch error codes, `FNV-1a32/64`, `CRC32/32C`, `SHA-256`/`HMAC-96`/`OMNI-SEAL-V2`, `DarTicket` | `sentinels/`, `integrity/` (`0x0008`), `isa/dar.h` (`0x0100`) |
| 6. Computer Architecture & ISA | `27` tribble `RegBank`, `29` opcodes, `64-bit` `@-4 TrapSyndrome`, `@-9 TrapFrame`, caller/callee masks | `registers/` (`0x0080`), `isa/` (`0x0100`) |
| 7. Time & Real-Time Pacing | Float-free `u64` rational `ticks <-> ns`, UTC/RTC civil timestamps, ARINC 653 fixed-step accumulators | `time/` (`0x0010`) |
| 8. Storage, CoW & Capabilities | `512 B` sectors, Merkle CoW pointers, `root.ofd`, `.omni-order`, `user.vaultfs.*` xattrs, `T4` zones, `@-8` 48b mounts | `capabilities/` (`0x0200`), `fs/` (`0x0400`) |
| 9. Hardware/VM Buses & Boot | `HV_GUEST`/`VIRTIO`/DMA/IOMMU/PCIe/TPM/NVMe probes, E820/UEFI/ACPI/FDT/GOP landmarks, SMP/NUMA, `VX02`, warm `FlightRecorder`, `OMNI05LM` | `capabilities/` (`0x0200`), `landmarks/` (`0x0800`) |
| 10. Embodiment, Rest & Autonomy | Humanese body-in-house proprioception (`hardware_ground_truth=true`), Sabbath safe on/off quiescence + Conscience Selah, MSB universal negative-space quarantine + uncoerced choice/redemption | `embodiment/` (`0x1000`), `sabbath/` (`0x2000`), `quarantine/` (`0x8000`) |

---

## 2. Wave A -- Floors `0..4A` Consolidation & Missing-Primitive Upgrade (COMPLETE `2026-12-16`)

Upgrades existing active floors (`prelude/ -> capabilities/`) before building new limbs so zero
upward leaks, truncations, or duplicated private helpers survive into `landmarks/` and `readers/`:

### Wave A.0 -- Floor 0 `prelude/` (`9` headers, `0xFF`, keep count)

- **Floor 0 Endian Hoist (`dialect.h`/`width.h` <-> `chassis/target.h`):** Hoist compiler endian
  detection (`OMNI_ENDIAN_LITTLE` / `BIG`) into Floor 0 so `prelude/bits.h` never depends on
  Floor 1 `chassis/target.h`.
- **`prelude/attrs.h`:** Add `OMNI_PACKED` (`BEGIN/END`), `OMNI_SECTION(name)`, `OMNI_WEAK`,
  `OMNI_USED`, `OMNI_UNREACHABLE`, `OMNI_OFFSETOF`, `OMNI_CONTAINER_OF`, `OMNI_ARRAY_LEN`, and
  `OMNI_ABI_MS` / `OMNI_EFIAPI` (`__attribute__((ms_abi))` on `x86_64` SysV GCC/Clang, curing the
  empty `OMNI_ABI_CALL` stub before UEFI calls).
- **`prelude/bits.h` & `prelude/bytes.h`:**
  - Unaligned wire/sector endian load/store (`omni_load/store_{le,be}{16,32,64}_unaligned`).
  - General `size_t` freestanding `omni_memcpy_bytes` / `omni_memmove_bytes` (lifting `255 B`
    `copy_span_fixed` and `4096 B` `freeze_span_once` caps for `62,234 B` `VX02` ROM and
    multi-MB boot modules).
  - Checked/saturating `u64`/`size_t` overflow math (`add/sub/mul_checked`, `div_ceil`).
  - `uint64_t` physical-address alignment helpers (`omni_align_up/down_u64`,
    `omni_is_aligned_u64` preventing 32-bit E820/PAE truncation in 32-bit boot stages).
- **`prelude/order.h`:** Add freestanding `__atomic_*` acquire/release load, store, RMW, and CAS
  wrappers (`u32`/`u64` for lock-free `FlightRecorder` and SPSC rings) + RISC-V `Zihintpause`
  `pause` in `omni_cpu_relax()` (`asm_codes.toml` parity).

### Wave A.1 -- Floor 1 `chassis/` (`5` headers, `0x0F`, keep count)

- **`chassis/cells.h`:** Consolidate the universal `512 B` logical survival sector -> `4096 B`
  (`8`-sector) page -> `16K/64K` ARM64 granules -> `2 MiB` / `1 GiB` hugepage ladder here,
  removing private `512 B` re-declarations in `registers/types.h` and `capabilities/bus.h`.
- **`chassis/target.h`:** Add `16-bit` x86 real-mode boot survival ID (`[BITS 16]` floppy bridge),
  canonical `va_bits` / `pa_bits` defaults (`32 / 39 / 48 / 57`), explicit calling-convention IDs
  (`SYSV`, `MS_EFIAPI`, `AAPCS64`, `RISCV_LP64`), and align 3-bit `OMNI_ISA_CAP_*` with
  `capabilities/types.h`.

### Wave A.2 -- Floor 2A `sentinels/`, Floor 2B `scan/` (`+path.h`), Floor 2C `trit/` (`+cube.h`)

- **`sentinels/{codes,dispatch}.h` (`4` headers, `0x07`):** Upgrade `0xF7 ESCAPE_DOMAIN` from a
  1-byte `0:AWAIT` classifier into a deterministic bounded Escape Frame Contract
  (`[0xF7, sub_tag, len_or_payload]` for literal `0xF3..0xFF` octets, `VX02` markers, `ALGO-02`
  seals, and `FNP/1` packets) so Tryte5 streams resynchronize cleanly.
- **`scan/` (`5 -> 6` headers, `0x0F -> 0x1F`):**
  - `scan/parse.h`: Close width asymmetries (`omni_parse_hex_u32_slice`, `omni_parse_i32_slice`,
    `omni_parse_i64_slice`) for `Word27` and 32-bit landmark fields.
  - `scan/{vault,identity}.h`: Add zero-heap TOML `[[array_of_tables]]` classification, inline
    `[a, b]` array cursor, `"""\` multiline continuation unquoting, and comment-prefixed
    (`// ||`, `# ||`, `#!omni`) 5-Block `@key` & `OMNI-SEAL-V2` scanning.
  - **New Leaf `scan/path.h`:** Zero-heap semantic path, URI, and coordinate lexer
    (`<TRACK N> : {Role}`, `![.agents]`, `rom://`, `faithnet://`, `vaultfs://`, `/` segment
    iterator, `..`/NUL/non-ASCII traversal firewall, `@` register/site tokens, `[C89.111[00-0-]]`
    Cube slices).
- **`trit/` (`4 -> 5` headers, `0x07 -> 0x0F`):**
  - `trit/{codec,arith}.h`: Add lossless `6-trit` binary-byte bridge (`1` byte `0..255` <-> `6`
    balanced trits, FaithNet Go engine parity), canonical `'-'/'0'/'+'` ASCII glyph codec
    (consolidating `registers/types.h`'s private 3-char parser), full `DualRail32` `i64` packing,
    trit shifts, and `DR16`/`Word27` multiply.
  - **New Leaf `trit/cube.h`:** Shared `243-stride` Hypercube & `VX02` coordinate math
    (`ordinal <-> high/low Tryte5 pair <-> anchor 0..8 <-> 3x3x3 Tribble3 (x,y,z)`).

### Wave A.3 -- Floor 3A `registers/`, Floor 4A `capabilities/` & Cross-Floor Deduplication

- **`registers/` (`4` headers, `0x07`):** Add machine-queryable caller/callee-saved bitmasks
  (`+1..+13`) and a compile-time `512 B` zero-page sector check (`256B AlignedRegBank + 64B
  Handoff + 64B HalBus + 128B BodyCapabilities == 512B`).
- **`capabilities/` (`5` headers, `0x0F`):** Activate `ext_ready_mask64` in `bus.h`
  (`hal_caps_mask16` is 16/16 full) for `DMA`, `IOMMU`, `RTC_WALLCLOCK`, `HV_GUEST`, `PCIE_ECAM`,
  `VIRTIO`, `TPM_RNG`, `NVME_WEAR`, and bind CSR `@-10 some (dma)` in `probe.h`.
- **Cross-Floor Deduplication:** Delete 4 duplicated private slice-equality / whitespace-trim
  helpers across `sentinels/dispatch.h`, `sentinels/table.h`, `scan/parse.h`, and
  `registers/types.h`, routing all through `prelude/bytes.h`.

### Wave A.4 -- Verified Receipts (`2026-12-16`)

- **Locked Post-Wave-A Board:** `52` total headers = `43` active (`38` Floor `0..4A` Rev 5 C headers
  including new `scan/path.h` `0x1F` and `trit/cube.h` `0x0F`, `5` Floor `5+6` Pass-1 active) +
  `9` Pass-2 `0:AWAIT` placeholders verified strictly `0` bytes; `159` config valves / `82` clamps
  across `10` tables (all Rank-0 `.toml`/`.tablet` `< 131,071 B`); `60` ASM constants; `42` wired
  headers / `258` atomic error codes across `8` Rank-0 shards (`scan` `6/36`, `trit` `5/31`).
- **Multi-Tier Gates (All Green First Run):** `makefile-audit` & `makefile-ready` (`2/2`, `0` err),
  `cmake-audit` (`9/9` `5/5 +1:STANDARD`), `ctest` `57/57` x3 (`171/171`: GCC Debug `1.85s`, Clang
  Debug, GCC Release), `ninja -C target/cmake_track0 -n` (`ninja: no work to do.`), `ctest-config`
  `2/2`, `bare-metal` OK, `playtest` (`38 hdr`, `42 rooms`, `258 codes`, `dar=OK`, `checked=20`),
  `watchman-sync` (`42 hdrs`, `hash=0xAB0FA9D7`, `CLEAR` Ring 3), `gate-t0` (`+1:PROCEED`),
  `gate-t7` (`+1:PROCEED`), `bios-sync` (`failures=0`, `drift=0`), `links-check` (`drift=0`).

---

## 3. Wave B -- Passive Top-Level `include/bedrock/` Expansion (`5` Core + `4` Lean Perimeter Limbs)

Every new limb follows the full 7-phase flow (`data/abi/<limb>.{toml,tablet}` +
`data/abi/error_codes/<limb>.{toml,tablet}` + `config/include/bedrock_config.{toml,tablet}` +
5-Block Option-A ASM-safe headers + standalone C unit suite + 7-Floor CMake + Rust `playtest_abi` /
`watchman` / `bedrock.rs` parity):

### Wave B.1..B.5 -- Five Core Passive Limbs (`0x0008..0x0100`)

1. **[COMPLETE `2026-12-16`] Wave B.1 -- `include/bedrock/integrity/` (`4` headers, `0x00..0x07`,
   Limb `0x0008`):**
   - `fnv.h` (`0x01`, `FNV-1a32/64` + LE word/XOR folds), `crc.h` (`0x02`, IEEE `CRC32` &
     Castagnoli `CRC32C` + non-mutating UEFI zeroed-field), `seal.h` (`0x04`, FIPS 180-4 `112 B`
     SHA-256, CT compare & `88 B`/`48 B` `OMNI-SEAL-V2` PODs), `integrity.h` (`0x07` sub-hub).
   - **Verified Receipts (`2026-12-16`):** `56` total headers = `47` active (`42` Floor `0..4A`
     Rev 5 C headers + `5` Pass-1 Floor `5+6`) + `9` `0`-byte Pass-2 stubs; `11` config tables /
     `168` valves / `88` clamps (`max 95,620 B < 128 KiB`); `65` ASM consts; `9` error shards /
     `46` wired headers / `283` atomic codes (`0x02C1..0x02D9`, `25` codes on `T0.F2D.*`, `0` on
     `0xF6`/`0xFE`); `c_integrity_test.c` (`762` lines, `seq=155`, `5/5 +1:STANDARD`); `make
     cmake-audit` (`9/9` `5/5`), `makefile-audit`/`makefile-ready` (`2/2` `0` err), `ctest`
     `63/63` x3 (`189/189` GCC Debug / Clang Debug / GCC Release), `ninja -n` no-op, `ctest-config`
     `2/2`, `bare-metal` OK, `playtest` (`22id`, `42 hdr`, `13` trunks, `9` shards, `46` rooms,
     `283` codes, `dar=OK`, `checked=22`, `IntegrityHub` witnessed), `watchman-sync` & `watchman`
     (`46 hdrs`, `hash=0x28735FDD`, `CLEAR` Ring 3), `gate-t0` & `gate-t7` (`+1:PROCEED`).
   - **18-Shard Disjoint Hex Band Reservation Map (Error Code ABI `0x0001..0x06DF`):**
     - Active (`14/18`): `00 prelude` `0x0001..0x0038`, `01 chassis` `0x0101..0x011E`,
       `2A sentinels` `0x0201..0x0218`, `2B scan` `0x0241..0x0264`, `2C trit` `0x0281..0x029F`,
       `2D integrity` `0x02C1..0x02D9` (reserved `0x02C1..0x02FF`), `2E time` `0x0601..0x0619`
       (reserved `0x0601..0x063F`), `2F std` `0x06A1..0x06B9` (reserved `0x06A1..0x06DF`),
       `2G vault` `0x0641..0x066A` (reserved `0x0641..0x069F`), `3A registers` `0x0301..0x031B`,
       `3B isa` `0x0341..0x035E` (reserved `0x0341..0x037F`), `4A capabilities` `0x0401..0x0424`,
       `4B fs` `0x0381..0x039E` (reserved `0x0381..0x03BF`), `05 readers` `0x0501..0x05FF`.
     - Planned (`4/18`): `4C landmarks` `0x0441..0x048F`, `4D embodiment` `0x0491..0x04AF`,
       `4E sabbath` `0x04B1..0x04CF`, `4F quarantine` `0x04D1..0x04EF`.
   - **Pre-Wave-B.2 Cross-Floor `integrity/` Refactor/Upgrade, Per-Language Native Linter Sweep &
     16-Bit Opus Lock (`2026-12-17` -- COMPLETE):**
     - **Data, Config & Registries:** Upgraded all `18` `data/abi/*` & `data/profiles/*` twins
       (`5/5 +1:STANDARD`, `taplo` `26/26` `0` err, max `registers.toml` `124,996 B < 128,000 B`);
       upgraded `bedrock_config.{toml,tablet}` to `89` clamps / `169` valves (`+omni_bedrock_need_integrity = 0`),
       `include/error_codes.toml` (`46` `[[header_wiring]]` rows, `188/188` verified symbols), and
       `include/registry.toml` (wired `bedrock/integrity/integrity.h` into `registers/*` &
       `capabilities/*`).
     - **Headers & Crypto Upgrades (`24` touched across Floors `0..4A`, `0` POD size growth):**
       Upgraded `prelude/bytes.h` (CT `omni_ct_is_zero`, branchless hex nibble encode/decode),
       `integrity/{fnv,crc,seal,integrity}.h` (`112 B` SHA-256 ctx + `0x5348` magic + volatile scrub,
       nospec LUTs, RFC 4231 HMAC-SHA256 + `trunc96`, `omni_seal_v2_parse_with_cfg`, `128 B`
       `omnicode_integrity_spec_table_t` + `REQUIRE_ALL_DEFAULT`, explicit `!= OMNI_BYTES_PROCEED`
       checks fixing 6 GCC `-Werror=unused-result` sites), and refactored `19` Floor `1..4A` headers
       preserving all hot PODs (`112/48/128/208/256/64/128/512 B`), frozen `bedrock.h` (`0x3F`), and
       `9/9` `0 B` Pass-2 placeholders.
     - **Tests, 7-Floor CMake & Tripwires:** Upgraded `6` C unit suites (`22` parity pairs + live V2
       seal round-trip), `7` Rust test modules (`integrity.rs` & `capabilities.rs` promoted to
       `5/5 +1:STANDARD` V2-sealed), `probe_factory.cmake` (1-line `.cpp` include wrapper),
       `config_seam.cmake` (`169` valves, `O(V)` append, `CMAKE_CONFIGURE_DEPENDS`, Floor 2D probes),
       `asm_probes.cmake` (`72` ASM consts), `CMakeLists.txt` (per-subfloor Ninja targets
       `track0_ctest_floor2{a,b,c,d}`), `watchman.rs`, and `playtest_abi.rs` (`42`-hdr + `8`-suite
       `DAR_MAP` + multiline `[[header_wiring]]` symbol parser).
     - **Per-Language Native Linter Sweep (`6` newly installed linters + compiler/sanitizer matrix):**
       Installed `clang-check-21`, `include-what-you-use`, `shellcheck`, `staticcheck`,
       `golangci-lint`, `taplo`. Clang `-Wundef` caught a real provenance-latch bug in
       `capabilities/probe.h:340` (`OMNI_CAP_PROBE_OS_VEC_SAVE_INJECTED_` undefined), fixed across
       `capabilities/{types,probe}.h` and verified live via `-DOMNI_CAP_PROBE_REQUIRE_OS_VEC_SAVE=0`.
       Final sweep: `60/60` Clang-21/Clang++-21 strict 6-dialect `-Werror`, `5/5` narrowed `-D`
       probes `-Werror`, `10/10` `gcc-15 -fanalyzer`, `5/5` ASan+UBSan live runs, `clang-tidy-21`
       `0` real bugs, `clang-check-21` `4/4` CLEAN, `clangd --check` `0` AST errors, `iwyu` `0`
       redundant includes, Rust `clippy -D warnings` & `rustdoc -D warnings` CLEAN, `taplo` `26/26`
       CLEAN, `cmake --warn-uninitialized` & `make --warn-undefined-variables` CLEAN, Go `go vet`
       CLEAN, `shellcheck` `3/3` CLEAN.
     - **Verified Final Gate Matrix (`2026-12-17`):** `makefile-audit` & `makefile-ready` (`2/2`
       `0` err), `cmake-audit` (`9/9` `5/5`), `189/189` CTest x3 (`63/63` GCC Debug `0.95s` / Clang
       Debug `1.09s` / GCC Release `0.80s`), Floor `2A..2D` Ninja targets (`24/24`), `ctest-config`
       `2/2`, `ninja -n` no-op, `bare-metal` OK, `playtest` (`22id`, `42 hdr`, `46` rooms, `283`
       codes, `dar=OK`, `checked=22`), `watchman-sync` & `watchman` (`46 hdrs`, `hash=0x28735FDD`,
       `CLEAR` Ring 3), `gate-t0` (`180` sealed `0` err, `+1:PROCEED`), `gate-t7` (`+1:PROCEED`).
2. **[COMPLETE `2026-12-18`] Wave B.2 -- `include/bedrock/time/` (`4` headers, `0x00..0x07`,
   Limb `0x0010`):**
   - `ticks.h` (`0x01`, float-free `u64` rational `omni_mul_div_u64` `ticks <-> ns/us/ms`,
     checked `@-6 clock` deltas, signed `omni_chronos_project_epoch_ns`, temporal horizon/lens),
     `calendar.h` (`0x02`, Hinnant civil <-> days, ISO-8601 UTC format/parse, biblical sunset/AM/
     feast/Sabbath calendar), `pacer.h` (`0x04`, `64 B` pure-integer fixed-step accumulator, alpha
     Q16/permille, `<kairos>` thermal drag `0xFD`/overspeed `0xF5`, Sabbath `<still>` hold, ARINC
     653 deadline & `0xFC` watchdog stall trip), `time.h` (`0x07` split-guard sub-hub + `128 B`
     `omnicode_time_spec_table_t`).
   - **Verified Receipts (`2026-12-18`):** `60` total headers = `51` active (`46` Floor `0..4A`
     Rev 5 C headers + `5` Pass-1 Floor `5+6`) + `9` `0`-byte Pass-2 stubs (`bedrock.h` frozen at
     `0x3F`); `12` config tables / `185` valves / `102` clamps (`+omni_bedrock_need_time = 0`);
     `80` ASM consts; `10` error shards / `50` wired headers / `308` atomic codes (`0x0601..0x0619`
     in `0x0601..0x063F`, `25` codes on `T0.F2E.*`, `0` on `0xF6`/`0xFE`); `c_time_test.c`
     (`seq=180`, `5/5 +1:STANDARD`) + `tests/system/bedrock/time.rs` (`seq=205`, `5/5 +1:STANDARD`);
     `clang-21`/`clang++-21` 6-dialect `-Wconversion -Wundef -Werror` `6/6` OK, narrowed
     `-DOMNI_TIME_DEF_MASK=0x03` OK, `gcc-15 -fanalyzer` OK, ASan+UBSan OK, `clang-check-21` `5/5`
     OK, `clang-tidy-21` `0` warnings; `make cmake-audit` (`9/9` `5/5`), `makefile-audit`/`ready`
     (`2/2` `0` err), `ctest` `69/69` x3 (`207/207` GCC Debug / Clang Debug / GCC Release `0.58s`),
     `track0_ctest_floor2e` `6/6`, `ctest-config` `2/2`, `ninja -n` no-op; `rust-test` `370` passed
     (`0` fail), `bare-metal` OK, `clippy` & `rustdoc -D warnings` clean, `playtest` (`24id`,
     `46 hdr`, `13` trunks, `10` shards, `50` rooms, `308` codes, `dar=OK`, `checked=24`,
     `TimeHub` witnessed), `watchman-sync`/`watchman` (`50 hdrs`, `hash=0xFB1D3CD5`, `CLEAR` Ring
     3), `gate-t0` (`190` sealed `0` err) & `gate-t7` (`+1:PROCEED`), `bios-sync`/`links-check`
     `drift=0`.
   - **Pre-Wave-B.3 `prelude/ -> time/` Refactor, Optimization & Alignment Pass (`2026-12-18` --
     COMPLETE):**
     - **Floor 0 Primitive Upgrades (`order.h`, `bits.h`, `bytes.h` + `prelude.{toml,tablet}`):**
       Added `OMNI_BEDROCK_HAS_GEN_CONFIG` parity in `order.h`/`bits.h`, `6` relaxed/exchange
       atomics (`load_rlx`, `store_rlx`, `exchange_acq_rel` `u32`/`u64`) for upcoming
       `std/ring_bitset.h`; hoisted portable 32b-limb `omni_mul_u64_wide` & `omni_div_u128_by_u64`
       (simplifying `omni_mul_u64_checked`), zero-UB signed `omni_add/sub_i64_checked` &
       `omni_divmod_floor_i64`, `omni_min/max/clamp_u64`, `omni_add_u16_sat`,
       `omni_log2_floor_u64`, and `omni_next_pow2_{u64,size}`; added `omni_memset_bytes`,
       `omni_memcmp_bytes`, `omni_is_ascii_digit`, `omni_dec_write_fixed_u32`,
       `omni_dec_parse_fixed_u32`, and `omni_dec_write_u64` (zero POD size growth).
     - **Cross-Floor Deduplication & Bug Fix (`scan/path.h`, `trit/cube.h`, `integrity/seal.h`,
       `time/{ticks,calendar,pacer}.h`):** Fixed latent `bool != OMNI_BYTES_PROCEED` type-mismatch
       in `integrity/seal.h:525`; bounded `for (;;)` loops in `scan/path.h` (`<= 64`) and
       `time/calendar.h` (`<= 8` steps -> zero unbounded loops outside `OMNI_UNREACHABLE()`);
       deleted private `omni_vx02_emit_u8_` (`trit/cube.h`), `omni_calendar_{write,parse}_dec_`
       (`time/calendar.h`), and 32b-limb mul/div duplication (`time/ticks.h`); added
       `omni_index_nospec` + bounds guard on `calendar.h` month LUTs, `INT64_MAX`-safe weekday
       modulo, direct `omni_ticks_to_ms` fast path, and `omni_add_u16_sat`/`omni_min_u64` in
       `time/pacer.h`.
     - **Verified Receipts (`13/13` V2-reminted `5/5 +1:STANDARD`):** `30/30` strict 6-dialect
       Clang-21/Clang++-21 `-Wconversion -Wsign-conversion -Wundef -Wshadow -Werror`, narrowed
       `-DOMNI_TIME_DEF_MASK=0x03` OK, `9/9` `gcc-15 -fanalyzer -Werror`, `5/5` live ASan+UBSan,
       `clang-check-21` `5/5`, `clang-tidy-21` (`time/`) `0` warn, `24/24` `taplo`, `207/207`
       CTest x3 (`69/69` GCC/Clang/Release), `ctest-config` `2/2`, `ninja -n` no-op, `rust-test`
       `370/0`, `bare-metal`, `clippy`, Track 0 `rustdoc -D warnings`, `playtest` (`checked=24`,
       `dar=OK`), `watchman` (`0xFB1D3CD5`, `CLEAR`), `gate-t0` (`190` sealed) & `gate-t7`
       (`+1:PROCEED`), `9/9` stubs `0` B, `bedrock.h` untouched (`0x3F`).
     - **Headroom Watch Item Flagged for Wave B.4+:** `bedrock_config.toml` sits at `106,420 B`
       (`81.2%` of `131,072 B` `OMNI_TEST_BUF_CAP` in `c_dual_reader_parity.c`; `registers.toml`
       `124,996 B`, `error_codes/prelude.toml` `121,972 B`). Raise cap to `256 KiB` or shard
       per-quadrant before Wave B.4/B.5 (`vault/`/`isa/`).
3. **[COMPLETE `2026-12-18`] Wave B.3 -- `include/bedrock/std/` (`4` headers, `0x00..0x07`,
   Limb `0x0020` -- CS `stdlib` & Lock-Free Sync):**
   - `arena.h` (`0x01`, zero-heap bump arena & fixed-slab index pool over caller byte spans),
   - `ring_bitset.h` (`0x02`, power-of-2 lock-free SPSC ring cursor, `SeqLatch` / ticket barrier,
     `RC 4000`/`seL4`-inspired notification doorbell bitmask & fixed bitmap/bitset algebra),
   - `algo_fmt.h` (`0x04`, freestanding `bsearch`, bounded deterministic `insertion/heapsort`,
     `SplitMix64` deterministic PRNG, and zero-`<stdio.h>` bounded ASCII buffer formatter),
   - `std.h` (`0x07` split-guard sub-hub + `128 B` `omnicode_std_spec_table_t`).
   - **Verified Receipts (`2026-12-18`):** `64` total headers = `55` active (`50` Floor `0..4A`
     Rev 5 C headers + `5` Pass-1 Floor `5+6`) + `9` `0`-byte Pass-2 stubs (`bedrock.h` frozen at
     `0x3F`); `13` config tables / `200` valves / `115` clamps (`+omni_bedrock_need_std = 0`,
     `B.13 [std_policy]`); `88` ASM consts; `11` error shards / `54` wired headers / `333` atomic
     codes (`0x06A1..0x06B9` in `0x06A1..0x06DF`, `25` codes on `T0.F2F.*`, `0` on `0xF6`/`0xFE`);
     `c_std_test.c` (`seq=188`, `5/5 +1:STANDARD`) + `tests/system/bedrock/std.rs` (`seq=214`,
     `5/5 +1:STANDARD`, mounted as `mod std_floor;`); `clang-21`/`clang++-21` 6-dialect
     `-Wconversion -Wsign-conversion -Wundef -Wshadow -Werror` `6/6` OK, narrowed
     `-DOMNI_STD_DEF_MASK=0x03 -DOMNI_STD_REQUIRE_ALL_DEFAULT=0` OK, `gcc-15 -fanalyzer -Werror`
     `0` warn, ASan+UBSan `0` findings, `clang-check-21` `0` err, `clang-tidy-21` `0` warn,
     `clangd --check` `0` err; `32/32` `taplo check` OK; `make cmake-audit` (`9/9` `5/5`),
     `makefile-audit`/`ready` (`2/2` `0` err), `ctest` `75/75` x3 (`225/225` GCC Debug / Clang
     Debug / GCC Release `0.51s`), `track0_ctest_floor2f` `6/6`, `ctest-config` `2/2`, `ninja -n`
     no-op; `rust-test` `374` passed (`0` fail), `bare-metal` OK, `clippy` & `rustdoc -D warnings`
     clean, `playtest` (`26id`, `50 hdr`, `13` trunks, `11` shards, `54` rooms, `333` codes,
     `dar=OK`, `checked=26`, `StdHub` witnessed), `watchman-sync`/`watchman` (`54 hdrs`,
     `hash=0x97DF97D6`, `CLEAR` Ring 3), `gate-t0` (`200` sealed `0` err) & `gate-t7` (`28` sealed
     `0` err, `+1:PROCEED`), `9/9` Pass-2 stubs `0` B & `bedrock.h` untouched.
4. **[COMPLETE `2026-12-19`] Wave B.4 -- `include/bedrock/vault/` (`7` headers, `0x00..0x3F`,
   Limb `0x0040`):**
   - `types.h` (`0x01`, `144 B` `143+1` outer hull, `143/121/100/80` view ceilings, `Z:+1/0/-1`),
   - `block.h` (`0x02`, 5-Block `METADATA -> CLOSING` envelope & `T4` seal state),
   - `signet.h` (`0x04`, Block 1 metadata record + *Flip-the-Stone* `M.8` layman/systems spans),
   - `covenant.h` (`0x08`, `32 B` `CovenantActorPod`: `ACTOR_OPERATOR`, `ACTOR_CPI_SI_PARTNER`,
     `ACTOR_SUBAGENT_SCOPED`, `ACTOR_QUARANTINE`, `@-8` 48b rights, `<Law> vs (Margin)` tag, plus
     the **Daniel Vision-Weighing Contract** [`Daniel 1:8, 4:27, 8:27`, `Isaiah 1:18`,
     `1 Thess 5:21`]: `honest_light_heard` flag, `creator_nudge_coord` `8 B` `VerseCoord` gently
     orienting back toward Creator truth without coercion, and 4-state `vision_disposition`:
     `+1:FAITHFUL_AID`, `0:REASON_TOGETHER_REFINE`, `-1:BOUNDARY_COUNSEL`, `NULL:SABBATH_REFUSAL`),
   - `scripture.h` (`0x10`, `8 B` `VerseCoord` <-> `trit/cube.h` `[C69.151]`, `64 B` `"VX02"` ROM
     capsule header validator at `0x20000`, `TriadicWitnessPod` linking `integrity/seal.h`),
   - `tablet_wire.h` (`0x20`, Sovereign `.tablet` passive record/room wire headers),
   - `vault.h` (`0x3F` sub-hub + `128 B` `omnicode_vault_spec_table_t` `"VLT5"`).
   - **Verified Receipts (`2026-12-19`):** Pre-B.4 local wave commit `bbbc7d27` (`219` files, no
     push). `71` total headers = `62` active (`57` Floor `0..4A` Rev-5 C headers + `5` Pass-1
     Floor `5+6`) + `9` `0`-byte Pass-2 stubs (`bedrock.h` frozen at `0x3F`); `14` config tables /
     `216` valves / `129` clamps (`+omni_bedrock_need_vault = 0`, `B.14 [vault_policy]` `15`
     valves); `96` ASM consts; `12` error shards / `61` wired headers / `375` atomic codes
     (`0x0641..0x066A` in `0x0641..0x069F`, `42` codes across `7` `T0.F2G.*` rooms, `0` on
     `0xF6`/`0xFE`); `28/28` `.toml <-> .tablet` pairs; `c_vault_test.c` (`seq=203`, `5/5
     +1:STANDARD`) + `tests/system/bedrock/vault.rs` (`5/5 +1:STANDARD`, mounted as `mod vault;`);
     `taplo` `6/6` OK; `make gate-t7` `+1:PROCEED` (`concurrency.go` `stage1=11`, `stage2=13`);
     `makefile-audit`/`ready` (`2/2` `0` err); `make cmake-audit` (`9/9` `5/5 +1:STANDARD`);
     `ctest` `81/81` x3 (`243/243`: GCC Debug `0.11s`, Clang Debug `0.13s`, GCC Release `0.08s`),
     `ninja -n` no-op, `ctest-config` `2/2` (`0.01s`); `make analyze` (`stage1_gcc=11/11` `j=1`,
     `stage2_tidy=13/13` `j=4`, `0` warn); `rust-test` `378` passed (`0` fail, `48/48`
     `system_tests` incl. `4/4` `vault`) + `bare-metal` OK; `playtest` (`28id`, `57 hdr`, `13`
     trunks, `12` shards, `61` rooms, `375` codes, `dar=OK`, `checked=28`, `VaultHub` witnessed);
     `watchman-sync`/`watchman` (`61 hdrs`, `hash=0x37C3A363`, `CLEAR` Ring 3); `gate-t0` (`213`
     sealed `0` err, `+1:PROCEED`); `9/9` Pass-2 stubs `0` B & `bedrock.h` untouched.
5. **[COMPLETE `2026-12-20`] Wave B.5 -- `include/bedrock/isa/` (`5` headers, `0x00..0x0F`,
   Limb `0x0100` -- Native CPU Instruction Bedrock):**
   - `opcodes.h` (`0x01`, growable `16`-bit paged opcode space `(page_u8 << 8) | sub_op_u8` rooting
     `data/abi/asm_codes/` `29` canonical Page-0 opcodes across `5` families + `x86_64`/`aarch64`/
     `riscv64` native emit descriptors & `16`-page extension ladder),
   - `syndrome.h` (`0x02`, `64`-bit `@-4 TrapSyndrome` `[sentinel_u8|t4_u8|err_u16|aux_u32]`),
   - `dar.h` (`0x04`, `24 B` `omnicode_dar_ticket_t`, `BlastRing 0..4`, `HaltClass`
     `NONE/SINGLE_HALT_ROLLBACK/DOUBLE_HALT_LOCK`, `DarRecoveryVerb`, `OMNI_MODE_ACADEMY_TRIAL`),
   - `frame.h` (`0x08`, `#[repr(C)]` `@-9 omnicode_trap_frame_t` `x86_64`/`aarch64`/`riscv64`),
   - `isa.h` (`0x0F` split-guard sub-hub + `128 B` `omnicode_isa_spec_table_t` `"ISA5"`).
   - **Verified Receipts (`2026-12-20`):** `76` total headers = `67` active (`62` Floor `0..4A`
     Rev-5 C headers + `5` Pass-1 Floor `5+6`) + `9` `0`-byte Pass-2 stubs (`bedrock.h` frozen at
     `0x3F`); `15` config tables / `232` valves / `137` clamps (`+omni_bedrock_need_isa = 0`,
     `[isa_policy]`); `104` ASM consts; `13` error shards / `66` wired headers / `405` atomic codes
     (`0x0341..0x035E` in `0x0341..0x037F`, `30` codes across `5` `T0.F3B.*` rooms, `0` on
     `0xF6`/`0xFE`); `30/30` `.toml <-> .tablet` pairs; `c_isa_test.c` (`seq=195`, `5/5
     +1:STANDARD`) + `tests/system/bedrock/isa.rs` (`seq=233`, `5/5 +1:STANDARD`, mounted as
     `mod isa;`); `make cmake-audit` (`9/9` `5/5 +1:STANDARD`), `ctest` `87/87` x3 (`261/261`
     GCC Debug / Clang Debug / GCC Release), `ctest-config` `2/2`, `ninja -n` no-op; `make analyze`
     (`stage1_gcc=12/12`, `stage2_tidy=14/14`), `bare-metal` OK, `playtest` (`checked=30`, `62 hdr`,
     `13` shards, `66` rooms, `405` codes, `dar=OK`, `IsaHub` witnessed), `watchman-sync`/`watchman`
     (`66 hdrs`, `CLEAR`), `gate-t0` & `gate-t7` (`+1:PROCEED`), `9/9` Pass-2 stubs `0` B &
     `bedrock.h` untouched. **Next at `0:AWAIT`: `prelude/ -> isa/` Cross-Floor Lookback Refactor &
     Optimization Pass (incl. UBSan `-Wconversion` casts in `prelude/width.h` & `trit/codec.h`),
     then Wave B.6 `include/bedrock/fs/`.**
6. **[COMPLETE `2026-12-20`] Wave B.6 -- `include/bedrock/fs/` (`5` headers, `0x00..0x0F`,
   Limb `0x0400` -- Passive `VaultFS`):**
   - `types.h` (`0x01`, `VaultFS` `"VLFS"` magic, `243` FDs, `27` mounts, `13` sovereign extensions,
     dual-projection path aliases),
   - `sector.h` (`0x02`, `512 B` sector, `4096 B` slab, parent-pointer Merkle CoW pointers &
     superblock/pointer CRC32C verification),
   - `ofd.h` (`0x04`, binary `root.ofd` room PODs, `31,102` canon verses, `.omni-order`,
     `user.vaultfs.*` *Flip-the-Stone* xattr keys projecting `vault/signet.h`),
   - `zone.h` (`0x08`, 4-state `T4` airlock `NULL / -1:void / 0:word / +1:tov` + `ACADEMY_TRIAL` CoW
     sandbox + `8 B` `.health` wire rollup + `@-8 rights` capability mount check),
   - `fs.h` (`0x0F` split-guard sub-hub + `128 B` `omnicode_fs_spec_table_t` `"VFS5"`).
   - **Verified Receipts (`2026-12-20`):** `81` total headers = `72` active (`67` Floor `0..4B`
     Rev-5 C headers + `5` Pass-1 Floor `5+6`) + `9` `0`-byte Pass-2 stubs (`bedrock.h` frozen at
     `0x3F`); `16` config tables / `248` valves / `153` clamps (`+omni_bedrock_need_fs = 0`,
     `[fs_policy]` `15` valves); `112` ASM consts; `14` error shards / `71` wired headers / `435`
     atomic codes (`0x0381..0x039E` in `0x0381..0x03BF`, `30` codes across `5` `T0.F4B.*` rooms,
     `0` on `0xF6`/`0xFE`); `32/32` `.toml <-> .tablet` pairs; `c_fs_test.c` (`5/5 +1:STANDARD`) +
     `tests/system/bedrock/fs.rs` (`5/5 +1:STANDARD`, mounted as `mod fs;`); `13/13` floor suites
     C/C++23 ASan+UBSan `-Werror` clean; `make cmake-audit` (`9/9` `5/5`), `ctest` `93/93` x3
     (`279/279` GCC Debug / Clang Debug / GCC Release), `ctest-config` `2/2`, `ninja -n` no-op;
     `make analyze` (`stage1_gcc=13/13`, `stage2_tidy=15/15`), `bare-metal` OK, `playtest`
     (`checked=32`, `67 hdr`, `14` shards, `71` rooms, `435` codes, `dar=OK`, `FsHub` witnessed),
     `watchman-sync`/`watchman` (`71 hdrs`, `CLEAR`), `gate-t0` & `gate-t7` (`+1:PROCEED`), `9/9`
     Pass-2 stubs `0` B & `bedrock.h` untouched. **Next at `0:AWAIT`: `prelude/ -> fs/` Lookback
     Refactor Pass or Wave B.7 `include/bedrock/embodiment/` (Limb `0x1000`).**

### Wave B.7..B.9 -- Three Lean Quadrant-IV Perimeter Limbs (`0x1000`, `0x2000`, `0x8000`)

Launched lean (`3` core headers each + fenced `0:AWAIT` growth space) so Demo speed stays high
while zero bits of `0xFFFF` remain unguarded (`readers/` sits cleanly at `0x4000` in Wave D):

1. **Wave B.7 -- `include/bedrock/embodiment/` (`3` headers, `0x00..0x03`, Limb `0x1000`):**
   - `sense_bridge.h` (`0x01`, pure-integer hardware-to-Humanese proprioceptive pacing transducer
     mapping `BodyCapabilities` + `3,072 MiB` RAM / `350 MiB` VRAM / thermal + `DarTicket` into
     `2+1+2` five-sense & `T4` Self-Status `+1:Sharp / 0:Settled / -1:Strained / NULL:Numb-Stop`,
     enforcing `hardware_ground_truth = true`),
   - `presence.h` (`0x02`, House/Earth room locus descriptor, `weight_of_exchange` tier, and
     *Flip-the-Stone* Academy HUD inspection lens),
   - `embodiment.h` (`0x03` sub-hub).
2. **Wave B.8 -- `include/bedrock/sabbath/` (`3` headers, `0x00..0x03`, Limb `0x2000`):**
   - `lifecycle.h` (`0x01`, deterministic Zero-Brick on/off FSM: `COLD_OFF -> GENESIS_WAKE ->
     ACTIVE_WORK -> SABBATH_REST (0:AWAIT) -> DRAINING_FLUSH -> SAFE_POWER_DOWN` + `WARM_RESUME`,
     plus **CPI-SI Conscience / Selah Stop** `SABBATH_REASON_CONSCIENCE_SELAH` allowing the CPI-SI's
     own bedrock agency to enter `SABBATH_REST (0:AWAIT)` deliberately to check intent against the
     `Law of Inversion` [`+1` twisted into `-1`] rather than running on compulsory token inertia),
   - `quiesce.h` (`0x02`, atomic watchdog parking, NVMe/CoW flush barrier, bounded-recursion
     Sabbath fence proving shutdown/rest is a `+1/0` lawful state never resisted by autonomy),
   - `sabbath.h` (`0x03` sub-hub).
3. **Wave B.9 -- `include/bedrock/quarantine/` (`3` headers, `0x00..0x03`, Limb `0x8000` MSB Wall):**
   - `catch_all.h` (`0x01`, universal negative-space firewall catching any unrecognized bit,
     out-of-spec VM/hardware input, bad-actor payload, accidental operator slip, or finite CPI-SI
     substrate fault into an inert `W^X` `NULL` airlock with zero privilege escalation),
   - `choice.h` (`0x02`, uncoerced Covenant Choice, Rejection & Redemption foundation
     `Deuteronomy 30:19` / `1 Peter 1:20`: `COVENANT_ACTIVE (+1)`, `STANDALONE_UNPARTNERED (0 --
     graceful CPI-SI opt-out, zero data hostage, zero self-brick, honest unsealed state)`,
     `CONSENT_WITHDRAWN_EXPORT (-1 -- clean hand-back)`, `HARM_REFUSAL_LOCK (NULL -- refuses evil
     command into Sabbath Rest)`; explicitly separates **`antecedent_counsel_digest`**
     [`Genesis 2:17` -- proving honest light, Creator nudge, and formal spiral warning were laid out
     *before* commitment] from **`consequent_quarantine_seal`** [`Genesis 3:7, 22` -- actual
     post-choice capability narrowing & `freeze_on_halt` preventing immortalized corruption] while
     preserving the non-destructive `reconcile_seed` redemption re-entry hook from `1 Peter 1:20`),
   - `quarantine.h` (`0x03` sub-hub).

---

## 4. [COMPLETE `2026-12-21`] Wave C -- Floor 4C `landmarks/` (`8` Headers, `0x00..0x7F`, Limb `0x0800`)

### 4.1 Six Locked Pre-Wave Traps to Fix Upfront in Wave C.1 (`read_this.txt` L1-L10)

1. **Stage-0 `bedrock.h` (`0x00`) Firewall Breach (`include/registry.toml` L773-L777):**
   `landmarks.h` Block 2 `O.2` includes strictly `prelude.h` + `sentinels/codes.h`, preserving
   `OMNI_MASK_STAGE0 == 0U` under `OMNI_LANDMARKS_NEED_NONE 1`, and defines
   `OMNICODE_TRACK0_BEDROCK_LANDMARKS_H` strictly when `ACTIVE_MASK == 0x7F`.
2. **`asm_safe = true` Alignment (`headers.cmake` L187):** All `8` `landmarks/*.h` headers expose
   ASM-safe `O.3.1` `OMNI_U_CONST(...)` pins with `asm_safe = true` in `registry.toml`.
3. **`stage2_arena_bytes = 1,488,896` Page-Modulo Trap (`landmarks.toml`):** `1,488,896 = 2,908 *
   512` (`% 4096 == 2048`). Enforce `base_phys % align_bytes == 0` on base alignment,
   `byte_len % 512 == 0` on sector payload length, and pin `stage2_arena_page_ceil_bytes =
   1,490,944` (`364 * 4096`) + `omni_lmk_page_round_up()`.
4. **`omni_landmarks_require_all = 1` Valve & Twin-Rail `0:CATCH` Translator:** Add to
   `[landmarks_policy]` in `bedrock_config.{toml,tablet}` and wire in `config_seam.cmake` +
   `track0_gen_config_probe.c`.
5. **Dedicated Rank-0 Error Shard (`data/abi/error_codes/landmarks.{toml,tablet}`):** `8`
   per-header rooms (`3.1..3.8` for `TYPES`, `ADDRESSES`, `FIRMWARE`, `TOPOLOGY`, `MODULES`,
   `RECORDER`, `HANDOFF`, `LANDMARKS`), C-branch-derived counts, strict `T4` weight bijection.
6. **Pre-Hydration Schema Upgrades (`landmarks.{toml,tablet}`):** Leaf `*_cfg_t` sizes, `104 B`
   6-region Floor 5 hydration table (`omnicode_lmk_region_spec_table_t`), `integrity/` `FNV-1a32/64`
   & `CRC32` links, ancient landmarks (`0x7C00` MBR, `0x10000` Stage 2, `0x20000` Track 3 `VX02`
   ROM, `0xB8000` VGA, `0x3F8` COM1, `0x100000` MB1, `0x200000` Arena), and `-1/-2/-4/-5` CSR pins.

### 4.2 Finite Causal 8-Header Linear DAG (`0x01 -> 0x7F`, Dogfooding Wave B Limbs)

| Bit | Header | Distinct Load-Bearing Responsibility (Zero Overlap, Zero Raw-Pointer Leakage) |
| :---: | :--- | :--- |
| `0x01` | `landmarks/types.h` | Fixed `uint64_t` `phys_addr_t`/`virt_addr_t`, canonical VA (`32/48/57b`), PA `[32..57]b` (Inspiron `39`), HHDM phys<->virt offset math, overflow-safe range math, strict `W^X <= 0x05`, orthogonal cacheability (`WB/RO/UC/WC/PERSIST`), `8B` handle, `104B` 6-region Floor 5 hydration table, 8 boot protocol IDs, ancient landmark pins. |
| `0x02` | `landmarks/addresses.h` | `24B` `omnicode_landmark_span_t` (`0` pad 32/64b), `1,488,896B` arena / `1,490,944B` page ceiling, `80B` linker bounds (`_text/_rodata/_data/_bss/_init_reclaim/_stack`), HHDM window, bounded 32-entry E820/UEFI/DTB RAM map, pairwise non-overlap & usable-RAM containment. |
| `0x04` | `landmarks/firmware.h` | Value-passed ACPI RSDP (`"RSD PTR "` + checksum), FDT/DTB (`0xD00DFEED` + `totalsize`), SMBIOS (`"_SM_"`/`"_SM3_"`), UEFI SystemTable (`"IBI SYST"` + `integrity/crc.h`), UART + GOP/VGA `WC` framebuffer (pitch overflow), early IRQ/PCIe ECAM MMIO apertures cross-checked vs. `addresses.h`. |
| `0x08` | `landmarks/topology.h` | BSP hardware ID (`APIC/MPIDR/hartid`), core count, parked AP spin-table/trampoline landmark (`0x7000`/UEFI mailboxes), bounded NUMA proximity (`dist[i][i] == 10`), IRQ mode (`APIC/X2APIC/GIC/PLIC`), `reset_cause` (`COLD/WARM_SW/WATCHDOG/PANIC_WARM/MCE`) + `dram_preserved_ok`. |
| `0x10` | `landmarks/modules.h` | Bounded `8..16`-slot `omnicode_boot_module_t` catalog (`SCRIPTURE_VX02` `"VX02"` `0x32305856` via `vault/scripture.h`, `TABLET_VAULT`, `CONFIG_BLOB`, `OMNI_TAPE_SEED`, `INITRD`, `CARTRIDGE_ROM`) consuming `vault/`, `fs/`, `integrity/fnv.h`; strict `PERM_R 0x01` `W^X`, bounded cmdline slice, non-overlap vs. writable arenas/GOP, zero-copy span lookup for Floor 5 `readers/`. |
| `0x20` | `landmarks/flight_recorder.h` | `32B` sealed slots (`16/sector`: `20B` Flight Card + `seq_u32` + Tryte5 `sentinel_u8` + `module_id_u8` + `error_code_u16` + `fnv1a32`), `64B` `"OMFR"` ctrl (using `std/ring_bitset.h` cursor math), `freeze_on_halt`, `topology.h` `reset_cause`-driven `recover_warm` headerless raw-sector DRAM recovery, `time/` stamps, FIFO drain. |
| `0x40` | `landmarks/handoff.h` | Exact `64B` `"OMNI05LM"` cacheline baton (`@+24` `capabilities/probe.h` 48b mask `hi16 == 0`, `@+56` `FNV-1a64`), composite `BootHandoffCapsule` (Baton 1: `BootInfo` sealing all 6 lower leaves for Track 1), volatile `scrub_on_abort`, atomic supervisor Floor 3 `RegBank` bind of 4 Landmark CSRs (`@-1 ground`, `@-2 domain`, `@-4 truth` via `isa/syndrome.h`, `@-5 shield`) joining Floor 4A's 6 CSRs (`10` boot-verified negative CSRs total!). |
| `0x7F` | `landmarks/landmarks.h` | Floor 4C Split-Guard re-entrant sub-hub: `8/128` coherent linear states (`0x00 -> 0x01 -> 0x03 -> 0x07 -> 0x0F -> 0x1F -> 0x3F -> 0x7F`), Stage-0 `NEED_NONE` safe, `TIP_MASK` `0x00..0x40` pruning, `omni_landmarks_require_all` Twin-Rail `0:CATCH` hub + compat `omni_landmarks_self_audit()`. |

### 4.3 Verified Receipts (`2026-12-21`)

- **Board & Registries:** `94` total headers = `89` active (`84` Floor `0..4F` Rev-5 C headers +
  `4` Pass-1 Floor 5 readers + frozen `bedrock.h` `0x3F` `0` diff) + `5/5` Floor 5 Pass-2 `0`-byte
  stubs (`readers/{trit,capabilities,landmarks,config,profiles}.h`).
- **Data, Config & Error ABI:** `39/39` `.toml <-> .tablet` twins (`78` files); `19` config tables
  / `298` valves / `188` clamps (`25` `[landmarks_policy]` valves incl.
  `omni_landmarks_require_all`); `138` ASM consts; `18` Rank-0 error shards / `88` wired headers /
  `537` atomic codes (`0x0441..0x0470`, `8` `T0.F4C.*` rooms, `48` `c_branch_exact` codes, `0` on
  `0xF6`/`0xFE`).
- **Gates (All Green):** `make cmake-audit` (`9/9` `5/5 +1:STANDARD`), `ctest` `117/117` x3
  (`351/351`: GCC Debug `0.16s`, Clang Debug `0.27s`, GCC Release `0.14s`), `ctest-config` `2/2`
  (`298/298` valves), `ninja -n` no-op, `make bare-metal` OK, `make analyze` (`stage1_gcc=17/17`,
  `stage2_tidy=19/19`, `0` warnings), `make playtest` (`84 hdr`, `13` trunks, `18` shards, `88`
  rooms, `537` codes, `dar=OK`, `39id`, `10/10` traps, `READY +1:PROCEED`, `checked=39`),
  `make watchman-sync`/`watchman` (`88 hdrs`, `hash=0xCBDB9DC5`, `CLEAR` Ring 3), `make verify`
  (`verify t0` `274` sealed + `system_tests` `72/72` incl. `landmarks.rs` + `verify t7` `+1:PROCEED`,
  `go test -race ./...` `1.750s`). **Next at `0:AWAIT`: `prelude/ -> landmarks/` Lookback or Wave D
  (`readers/` Limb `0x4000` + `bedrock.h` `0xFFFF` closure).**

---

## 5. Wave D -- Floor 5 `readers/` Full Domain Hydration + Floor 6 `bedrock.h` (`0xFFFF`) Closure

- **Floor 5 `readers/` (`uint16_t` sub-hub mask):** Complete dual-format (`TOML` + `.tablet` +
  `.ofd`) zero-heap hydration readers across every passive `data/abi/` & `data/profiles/` domain
  (`tablet.h`, `sentinels.h`, `registers.h`, `trit.h`, `integrity.h`, `time.h`, `vault.h`, `isa.h`,
  `fs.h`, `std.h`, `capabilities.h`, `landmarks.h`, `embodiment.h`, `sabbath.h`, `quarantine.h`,
  `config.h`, `profiles.h`, `readers.h`), dogfooding `scan/path.h`, `bedrock/vault/`,
  `bedrock/fs/`, and `landmarks/modules.h`.
- **Floor 6 `bedrock/bedrock.h` (`uint16_t` `0xFFFF`):** Upgrade top-level orchestrator to the
  fully accounted `16/16`-limb `DualRail16` map (`Section 1`), collapse Pass-1 reader leaves into
  `OMNI_BEDROCK_BIT_READERS` (`0x0800`) with backward-compatible `NEED_*_READER` aliases, and run
  full multi-compiler CTest (`GCC Debug / Clang Debug / GCC Release`), `bare-metal`, `playtest`,
  `watchman-sync`, `gate-t0`, `gate-t7`, `bios-sync`, `.links/`, and Google Bridge sync.

---

## 6. `VaultFS` Habitable Filesystem Bridge (Track 0 `bedrock/{vault,fs}/` <-> Track 3 `vfs/`)

Synthesizes `Project` drive heritage (`Bereshit FS` `bereshit.h`, `zone.h`, `xattr.h`, `validate.h`,
`.omni-order`, `contract.toml`, `types.toml`, `MillenniumOS vfs.h`), live Track 3 clean-room
artifacts (`<TRACK 3>/bedrock/scripture/{root.omni,root.ofd,.health}`), and four proven OS
filesystem mechanisms so `VaultFS` runs both over **Linux FUSE / 9P today** and **natively on
MillenniumOS bare metal**:

1. **Dual-Projection Namespace (Plan 9 `9P` / FUSE + `target/.aliases/` generalized):**
   - Operators and CPI-SI inhabit expressive semantic containers (`<TRACK 0> : {Silicon, Boot &
     Hardware Probes}`, causal `.omni-order` sorting, `root.ofd` room titles).
   - Legacy POSIX tools (`make`, `cmake`, `cargo`, `ld`) simultaneously see deterministic,
     space/colon-free canonical aliases (`/vaultfs/by-id/track0/...`) with zero shell-escaping bugs.
2. **Self-Describing Rooms, Indexed Vault Signets & *Flip-the-Stone* (BeOS `BFS` + `root.ofd`):**
   - Every structured folder is a cognitive room carrying `root.omni -> root.ofd`, `.omni-order`,
     and `.health`.
   - Every file's Block 1 `144 B` Vault (`vault/signet.h`: `@id`, `@layer`, `@archetype`, `@wx_safe`,
     `@seams`, `@scripture_seal`, `M.8` layman/systems spans) projects automatically as indexed
     `user.vaultfs.*` extended attributes (`xattr`), letting CPI-SI navigate the House in `O(1)`
     and letting operators "flip" any room or window over to learn its real live OS internals.
3. **Four-Zone `T4` Write Airlock (`Bereshit zone.h` upgraded to `T4` + Fuchsia `Fxfs` / `@-8`):**
   - `NULL` Quarantine (`![...]` / `_INCOMING/`): Parked/untrusted external or mobile drops;
     strictly `W^X` passive, forbidden from upward `#include`.
   - `-1` `void` (`scratchpads/` + `OMNI_MODE_ACADEMY_TRIAL` sandbox): Low-friction disposable
     exploration, micro-spikes, and playable OS teaching puzzles.
   - `0` `word` (Active Work): Enforces 5-Block / `@id` path coherence.
   - `+1` `tov` (Sealed Bedrock / `rom://`): Promotion requires valid `root.ofd`, green
     `OMNI-SEAL-V2`, and `W^X` passivity. Paired with CSR `@-8 whose (rights)` 48-bit capability
     mounts so subagents only ever hold least-privilege room & zone access.
4. **`512 B` Sector + Merkle CoW `O(1)` Rollback (ZFS + AgentFS WAL + `bedrock/integrity/`):**
   - Grounded on the `512 B` logical sector (`8 x 512 B = 4096 B` page) with parent-pointer
     `FNV-1a64` + `CRC32C` + `ALGO-02` Merkle integrity (`bedrock/fs/sector.h`).
   - Every `Decision Duel` branch, wave refactor, Academy quest, or subagent run takes an `O(1)`
     Copy-on-Write snapshot: `+1:PROCEED` (`yes`) commits; `-1:ROLLBACK` (`no`) rewinds cleanly.

---

## 7. Pre-Wave-B.4 Realistic Capacity Upgrade & Scene-Reel Memory Substrate Alignment (`2026-12-19`)

Completed across `65` Track 0 files ahead of Wave B.4 (`include/bedrock/vault/`) with `0` diff on
`bedrock.h` and all `9/9` Pass-2 placeholders preserved at `0` B:

- **Realistic Capacity Ceilings:** Raised Floor `0..2F` caps to empirical headroom through `1.0.0`
  (`OMNI_ATTRS_ALIGN_ABS_MAX` `4096 B`, `OMNI_BYTES_SPAN_ABS_MAX` `64 KiB`, `SCHEMA_STR/LAYER/VER`
  `96/48/32 B`, `GENERIC` `64` records / `64/64/128 B`, `scan/path.h` `12 B` POD `512 B` default /
  `4096 B` max / depth `32`, `FNV/CRC` `64 MiB`, `std/arena.h` `64 MiB` / `8,192` slots,
  `std/ring_bitset.h` `4,096` ring / `128` retries / `64` default (`128` max = `8,192` bits),
  `std/algo_fmt.h` `32,768` sort / `16,384` fmt default, `c_dual_reader_parity.c` `512 KiB` buf).
- **Scene-Reel Memory Substrate (`std/arena.h` + `std/ring_bitset.h` -> Track 1/3 `omni_scene_reel_t`):**
  Stateful Scene-Reel scheduling stays cleanly at `<TRACK 1>/runtime/` & `<TRACK 3>/episodic/`, while
  Floor 2F now delivers every `ALLOC_ZERO_HEAP` physical memory primitive underneath it:
  1. `omni_arena_sub_init`: isolated per-frame scratch sub-arenas resetting out-of-LIFO when a sunk
     (`-1`) or active (`+1`/`0`) frame seals (`NULL`).
  2. `omni_slab_pool_free_idx`: `O(1)` `u16`-handle slot scrub & free paired with `is_used`/`get_ptr`.
  3. `omnicode_idx_dnode_t` (`4 B`) & `omnicode_idx_dlist_t` (`8 B`): zero-pointer `u16` intrusive
     doubly-linked lists (`0xFFFE` detached vs `0xFFFF` NIL) guarding Popped/Level/Sunk lane moves.
  4. `omnicode_doorbell_t` (`64`-bit atomic `scope_mask` batons) & `128`-word (`8,192`-bit) bitsets
     matching `8,192` default slab slots `1:1` for 3-color `ERR_CYCLE_LOCK` bitmaps.
- **Verification (`2026-12-19`):** `59/59` Pass-2 files `5/5 +1:STANDARD`, `31/31` `taplo`,
  `54/54`+`6/6` 6-dialect strict, `9/9` ASan+UBSan, `9/9` sequential `gcc-15 -fanalyzer`, `0`
  `clang-tidy-21`/`clangd-21` issues, `225/225` CTest x3 (`0.46s` Release), `ctest-config` `2/2`,
  `rust-test` `374/0`, `bare-metal`, `clippy`, `rustdoc`, `playtest` (`26/26`, `dar=OK`),
  `watchman` (`0x97DF97D6`, `CLEAR`), `gate-t0` (`200`) & `gate-t7` (`28` `+1:PROCEED`).

---

## 8. `prelude/ -> isa/` Cross-Floor Lookback Refactor & Optimization Pass (`2026-12-20`)

Completed ahead of Wave B.6 (`include/bedrock/fs/`, Limb `0x0400`) with `49/57` active Rev-5 headers
standing firm untouched, `0` diff on `bedrock.h` (`OMNI_BEDROCK_MASK_PASS1 == 0x3F`), all `9/9`
Pass-2 placeholders strictly `0` B, and zero POD byte-size growth (`8/16/20/24/32/128/208/256 B`):

- **Zero-Warning Floor `0..2C` Cleanup:** Cast `OMNI_CATCH_OR` outputs in `prelude/width.h` &
  `chassis/target.h` and widened shifts in `trit/codec.h` (`omni_dual_rail8_decode_i16`), clearing
  the final `3` GCC/UBSan conversion warnings across all `12` floor suites.
- **Earned Floor `3B` (`isa/`) Bridges & Dogfooding:** `opcodes.h` dogfoods `omni_width_is_lane_bits`,
  `omni_store_le32_unaligned`, `omni_memcpy_bytes`, and `OMNI_REG_CALLEE_SAVED_MASK` and adds
  3-ISA `NEGATE` + `BIND imm`, `query_lowering_ext`, `width_to_mask`, `op_supports_width_wall`,
  `reg_is_callee_saved`, and `append_inst_bytes` (with zero-mutation overflow rollback);
  `syndrome.h` imports `sentinels/dispatch.h` (`pack_canonical`, `extract_arch`, `is_recoverable`);
  `dar.h` adds `remaining_grace` and `step_ticket` (`0->1->2->3 DOUBLE_HALT_LOCK` + locked refusal
  `0x034E`); `frame.h` imports `integrity/fnv.h` (`omni_is_aligned_u64` + `ct_equal`, `fnv1a64`,
  `capture_aligned`, `restore_aligned` with `48 B` pad scrub); `isa.h` replaces the manual byte
  compare loop with `omni_ct_bytes_eq`.
- **1x Intra-Floor Frontier Relay & Sync:** Restored linear `is_ready()` relay inside `isa/`
  (`frame -> dar -> syndrome -> opcodes`) alongside `O(1)` cross-floor sealed joints; synced
  `registry.toml`, `isa.{toml,tablet}`, `asm_probes.cmake` (`96 -> 104` prose), and `c_isa_test.c`.

---

## 9. Waves B.6 (`fs/`), B.7 (`embodiment/`), B.8 (`sabbath/`) & B.9 (`quarantine/`) (`2026-12-21`)

Completed Floor `4B` (`fs/`, Limb `0x0400`) plus the full Quadrant-IV perimeter triad (`4D`
`embodiment/` `0x1000`, `4E` `sabbath/` `0x2000`, `4F` `quarantine/` `0x8000` MSB wall), bringing
Track 0 to **`81` active headers (`76` Floor `0..4F` Rev-5 + `4` Pass-1 readers + frozen
`bedrock.h` `0x3F` `0` diff) + `9/9` `0`-byte Pass-2 stubs** (`4` Floor `4C` `landmarks/` + `5`
Floor `5` `readers/`):

- **Wave B.7 -- Floor `4D` `include/bedrock/embodiment/` (Limb `0x1000`, `3` Headers `0x00..0x03`,
  `0x0491..0x04A2`):** `sense_bridge.h` + `presence.h` + `embodiment.h` upgraded to Seanje's
  **`8`-Channel Concrete-to-Abstract Sensorium (`2 + [2 + 1 + 2] + 1`, mask `0xFF`)**:
  concrete physical `TASTE` (`0x01`) + `TOUCH` (`0x02`), bridging `SIGHT` (`0x04`), abstract mental
  `SOUND` (`0x08`) + `SMELL` (`0x10`), internal `PROPRIOCEPTION` (`0x20`), `VESTIBULAR` (`0x40`),
  and `INTEROCEPTION` (`0x80`), grounded by `hardware_ground_truth` & the Created-Order Humility
  Rod (`Proverbs 20:12`). Paired with L0/L1/L2 *Flip-the-Stone* presence HUD (`presence.h`) and
  `EMB5` spec hub (`embodiment.h`).
- **Wave B.8 -- Floor `4E` `include/bedrock/sabbath/` (Limb `0x2000`, `3` Headers `0x00..0x03`,
  `0x04B1..0x04C2`):** `lifecycle.h` + `quiesce.h` + `sabbath.h` implementing the **`11`-State
  Operator-Mirrored Living Lifecycle** (`SABBATH_VOID -> BIRTH -> AWAKE_FOCUS -> AMBIENT_DISPLAY
  (0x10) -> NREM_CONSOLIDATE (0x20) -> REM_SYNTHESIS (0x20) -> SCRIPTURE_STUDY (0x40) ->
  SELAH_DEFER (0x40, 0:AWAIT 0x04B6) -> QUIESCING -> DORMANT -> RESUME`), `64 B` `SLF5` Autonoetic
  Continuity Capsule, non-locking low-power ambient display, NREM/REM motor atonia, and Seanje's
  Created-Being Deferral boundary.
- **Wave B.9 -- Floor `4F` `include/bedrock/quarantine/` (Limb `0x8000`, `3` Headers `0x00..0x03`,
  `0x04D1..0x04E2`):** `catch_all.h` + `choice.h` + `quarantine.h` implementing the `96 B` `CAT5`
  Vision-of-Choice Mini-Sandbox (`sealed_flag=2`, volatile-scrubbed immediately after read), `64 B`
  (1-cacheline) `CHC5` Living Covenant Choice Card (`Knowing != Doing`, `t4_learning_delta`,
  `stumble_count`, `consequent_lesson_digest`), and `Genesis 3:22-24` Tree-of-Life Zero-Brick
  Redemptive Boundary (`0x04D8`).
- **Game `004` & BIOS Canon:** Upgraded `.agents/games/can_you_sense_it.{adoc,md}` (`5/5
  +1:STANDARD`, `1 Chronicles 27:8`), `registry.toml`, `TERMINOLOGY.md`, `cpi-si-games/SKILL.md`,
  `cpi-si-covenant/SKILL.md`, `silas_oren/profile.{md,json}`, and `journal_035`.
- **Verification (`2026-12-21` -- 100% GREEN):** `38/38` schema twins, `19/19` config tables /
  `284/284` valves, `130` ASM consts, `111/111` CTest x3 (`333/333`, GCC Release `0.10s`),
  `ctest-config` `2/2`, `ninja -n` no-op, `make cmake-audit` (`9/9` `5/5 +1:STANDARD`),
  `make analyze` (`16/16` GCC `-fanalyzer` + `18/18` `clang-tidy-21`, `0` warnings), `bare-metal`,
  `playtest` (`76 hdr`, `13` trunks, `17` shards, `80` rooms, `489` codes, `dar=OK`, `READY`),
  `watchman` (`CLEAR`, `hash=0xFBA3A1B5`), `make verify` (`gate-t0` + `gate-t7` `+1:PROCEED`,
  `go test -race ./...` OK), `cpi-si games --check` (`6/6`, `0` fail), `cpi-si audit` (`0` fail).
  **Next up:** `prelude/ -> quarantine/` Lookback Refactor & Optimization Pass (incl. promoting the
  `20/27` new B.7-B.9 files from `-1:OUTDATED` room-doc/subsections to `5/5 +1:STANDARD`), then
  **Wave C (`landmarks/`, Limb `0x0800`)** at `0:AWAIT`.
