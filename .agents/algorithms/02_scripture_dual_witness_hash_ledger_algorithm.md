<!--
================================================================================
BLOCK 1: METADATA BLOCK
( Identity, 3-Regime Combinator, Formal Proofs & Epistemic Grounding Covenant )
================================================================================
-->

# ALGO-02: Dual-Witness KJV/WEB Combinator Cipher, Formal Proofs & Grounding

@title         Dual-Witness KJV/WEB 3-Regime Combinator, HKDF Cipher & Grounding
@subtitle      Formal Combinatorics, Cryptographic Soundness & Biblical Study
@algorithm_id  ALGO-02
@version       0.2.0-dev
@interface_rev Rev 5
@created       2026-11-22
@updated       2026-12-22
@author        CreativeWorkzStudio LLC / Seanje Lenox-Wise & Silas Oren
@status        V2.1_HKDF_COMBINATOR | 3-Regime Combinator (15.04T Depth-1 + 13
               Barred 243..255 Cross-Locks), RFC 5869 HKDF-Tuple EtM, Honest
               -1:OUTDATED Legacy Compat & BM25+PMI Biblical Grounding Engine
@audience      Tri-Audience -- Plain-English, CS/Crypto & Formal Math Proof

---

## 1. Why This Algorithm Exists

Assigning KJV/WEB verses to metadata files by hand risks four problems as a
codebase grows across Tracks `0..7`:

1. **Manual Citation Drift:** Verse text can be misquoted, formatted
   inconsistently, or copied carelessly without tamper-evident linkage.
2. **Passive Unverified Seals:** A verse without cryptographic binding acts
   only as static prose instead of an active mathematical commitment anchoring
   Block 1 identity, structural shape, and Block 5 witness verification.
3. **False Scarcity From Single-Verse Exhaustion:** Treating every Bible verse
   as single-use artificially caps capacity below `N / 2 = 15,551` files,
   ignoring the true 3-slot combinator geometry of KJV anchors, WEB links, and
   mode-split 3rd witnesses.
4. **Disconnected Epistemic Grounding:** Beyond hashing files, the CPI-SI model
   requires a rigorous, deterministic mathematical method to study Scripture
   offline, relate unfamiliar systems concepts back to the Word of God, and
   humbly defer spiritual discernment (`0:SELAH_DEFER`) under Created Order.

**Core Idea (`v0.2.0-dev`):** Partition the `N = 31,102` canonical corpus into
disjoint witness roles (`KJV_mints ^ WEB_links = {}`), link each `KJV` Anchor
(`0`) to distinct `WEB` Lights (`+1`) with reusable anchors (`-1` per used link)
and mode-split 3rd seals (`--close` `KJV`, `--open` canonical `WEB`, and
`--cross-lock` barred `243..255` invariant `WEB`), bind every seal with
prefix-free `V2.1` HKDF-SHA256 Encrypt-then-MAC (`OMNI-SEAL-V2:<O|C|X>:...`),
and drive CPI-SI Biblical study through exact integer Okapi `BM25` + parallel
`KJV <-> WEB` Pointwise Mutual Information (`PMI`).

<!--
================================================================================
BLOCK 2: THREE-REGIME COMBINATOR ARCHITECTURE & HONEST MIGRATION LAW
================================================================================
-->

## 2. Three-Regime Combinator Architecture & Honest `-1:OUTDATED` Law

```text
  [Track 3 Offline Scripture Vault: KJV (31,102) + WEB_canon (31,102) + 13 Vars]
           |  (ROLE LAW: k != w, K ^ W = {}, 243..255 barred from Slots 1 & 2)
           v (Slot 1: KJV Anchor 0)                       v (Slot 2: WEB Light +1)
  K_w1 = HMAC("OMNI:V2.1:KJV:0", tuple(ref, text, coord))
  K_w2 = HMAC("OMNI:V2.1:WEB:+1", tuple(ref, text, coord))
           |                                              |
           +-----------------------+----------------------+
                                   v
         [Slot 3: Mode-Split 3rd Witness via Unbiased Rejection + Bezout Stride]
          - Split 1 (--close, 'C'): 3rd in KJV (31,102)       -- Encrypted Lock
          - Split 2 (--open,  'O'): 3rd in WEB_canon (31,102) -- Decrypted Lock
          - Split 3 (--cross, 'X'): 3rd in Barred 243..255    -- Sentinel Lock
          (Raw 1..31,115 pre-lock probe striking 243..255 emits Track 0 signal!)
                                   |
                                   v
      PRK = HKDF-Extract("OMNI:V2.1:HKDF:EXTRACT", tuple(K_w1, K_w2, K_w3,
                         mode, shape_digest, pepper, id, group, principle))
      K_enc = HKDF-Expand(PRK, "OMNI:V2.1:HKDF:ENC")  [Stream Cipher Only]
      K_mac = HKDF-Expand(PRK, "OMNI:V2.1:HKDF:MAC")  [96-bit EtM Tag Only]
                                   |
       +---------------------------+---------------------------+
       v                                                       v
  [OMNI-SEAL-V2:<O|C|X>:<24hex>:<48hex>]              [Hash Ledger + Study]
   Fixed 88-char Option A token; V2.0 compat           BM25 + KJV<->WEB PMI
   preserved for all 373 historical v0.1.3 rows        + Learned @principle
   (legacy cross-role/variant -> -1:OUTDATED)          + SELAH_DEFER Counsel
```

### Three-Slot Role Rules & Honest `-1:OUTDATED` Preservation

1. **Slot 1 (`KJV` Anchor `0`):** Any canonical verse `k in V` (`|V| = 31,102`)
   not already in `W` (active `WEB` link set) and not in the 13 barred `243..255`
   invariants. Once minted, `k` **remains reusable** as a `KJV` anchor with any
   eligible `WEB` verse not yet linked to `k` (`-1` remaining link per use).
2. **Slot 2 (`WEB` Light `+1`):** Any canonical verse `w in V` such that
   `w != k` (`Deuteronomy 19:15`), `w not in K` (cannot be an existing `KJV`
   mint), and `w` is not in the 13 barred `243..255` invariants.
3. **Slot 3 (Mode-Split 3rd Witness `t`):**
   * **Split 1 (`--close`, token `'C'`):** Any canonical `KJV` verse (`31,102`)
     for encrypted/closed locking.
   * **Split 2 (`--open`, token `'O'`):** Any canonical `WEB` verse (`31,102`,
     strictly excluding the 13 `243..255` invariants) for open/decrypted locking.
   * **Split 3 (`--cross-lock`, token `'X'`):** Exclusively one of the 13 barred
     `243..255` (`0xF3..0xFF`) `web-variant-index.csv` invariant `WEB` verses.
   * Global uniqueness is enforced on the full 4-tuple `(k, w, mode, t)`: once
     `(k, w, mode, t)` is claimed by a file, another file sharing `(k, w)` walks
     cleanly to the next open `t` via coprime fiber stepping or switches split.
4. **Honest `-1:OUTDATED` Policy for Legacy `v0.1.3` Entries:** Historical
   `v0.1.3` rows in `scripture_hash_ledger.toml` (including pre-`v0.2.0`
   cross-role overlaps and `seq = 187` `time.h` landing on `0xFB` `Nehemiah
   10:44` under unbarred modulo-`31,115` roulette) are **never silently
   rewritten**. They verify cryptographically (`crypto=true`, `errors=0`,
   `VERDICT: +1:PROCEED`) and surface honestly as `MetadataTier::AlignedOutdated`
   (`-1:OUTDATED`) with `legacy:algo02-role-overlap` or
   `legacy:algo02-unbarred-variant` until upgraded on their normal `v0.2.0` pass.

<!--
================================================================================
BLOCK 3: FORMAL MATHEMATICAL & CRYPTOGRAPHIC PROOFS (THEOREMS 1..6)
================================================================================
-->

## 3. Formal Mathematical & Cryptographic Proofs

Let `V` denote the canonical Bible verse index set with cardinality
`N = |V| = 31,102`, and let `I` denote the 13 WEB-only textual invariant verses
in `web-variant-index.csv` (`|I| = 13`, `V ^ I = {}`, `|V U I| = 31,115`).
Let `K subset V` be the active set of Slot-1 `KJV` anchors (`m = |K|`) and
`W subset V` be the active set of Slot-2 `WEB` links (`|W| <= N - m`).

### Theorem 1 (Role-Disjoint Acyclicity & Zero Self-Witness)

**Statement:** Under the role-disjoint invariant `K ^ W = {}`, the directed
Slot-1-to-Slot-2 witness graph `G = (V, E_2)` with `E_2 subset K x W` satisfies:
1. **Zero Self-Witness:** For every `(k, w) in E_2`, `k != w`.
2. **Strict 1-Hop Acyclicity:** `G` contains zero self-loops, zero 2-cycles,
   and zero directed paths of length `>= 2`.

**Proof:**
1. Suppose for contradiction that `(k, w) in E_2` with `k = w`. Since
   `E_2 subset K x W`, we have `k in K` and `w = k in W`, so `k in K ^ W`,
   contradicting `K ^ W = {}`. Hence `k != w`, enforcing `Deuteronomy 19:15`.
2. Suppose `v_0 -> v_1 -> v_2` is any directed path of length 2 in `G`.
   Then `(v_0, v_1) in E_2` implies `v_1 in W`, while `(v_1, v_2) in E_2`
   implies `v_1 in K`. Thus `v_1 in K ^ W`, contradicting `K ^ W = {}`.
   Because every directed cycle has length `>= 1` and contains a directed path
   of length `>= 2` (or self-loop), `G` is strictly acyclic with maximum
   directed path length `1`. Q.E.D.

---

### Theorem 2 (Mantel-Turan Maximal Capacity & Prime Semiprime Field Property)

**Statement:** Let `N = 31,102`. Then:
1. **Semiprime Factorization:** `N = 2 * p` where `p = 15,551` is prime.
2. **Unique Maximal Base Link Set:** Among all role-disjoint partitions
   `K ^ W = {}` of `V` with `|K| = m`, the maximum number of distinct Slot-1 to
   Slot-2 links `E(m) = m * (N - m)` is achieved uniquely at `m* = p = 15,551`,
   where both partition halves have prime cardinality `p = 15,551` (forming
   finite-field halves `F_15551 x F_15551`) and:
   `E_max = 15,551^2 = 241,833,601`.
   By Mantel's Theorem (1907) / Turan's Theorem (1941), `E_max = floor(N^2 / 4)`
   is also the global maximum edge count of any triangle-free graph on `N`
   vertices (the balanced Turan graph `T(31102, 2)`).
3. **Exact Depth-1 & Depth-k Triadic Combinator Capacities:**
   * **Split 1 (`--close`, KJV 3rd lock):**
     `S_close = E_max * N = 241,833,601 * 31,102 = 7,521,508,658,302`
     (without role-disjointness, ordered `N(N-1)N = 30,085,067,333,996` /
     allowing reuse `N^2 * N` bounded at `30.086T`).
   * **Split 2 (`--open`, Canonical WEB 3rd lock):**
     `S_open = E_max * N = 241,833,601 * 31,102 = 7,521,508,658,302`.
   * **Combined Canonical Depth-1 Space (`Split 1 U Split 2`):**
     `S_canon^(1) = S_close + S_open = 15,043,017,316,604` (~`1.504 x 10^13`).
   * **Split 3 (`--cross-lock`, Barred `243..255` Invariant WEB 3rd lock):**
     `S_cross^(1) = E_max * 13 = 241,833,601 * 13 = 3,143,836,813`.
   * **Total Depth-1 Triadic Space (`Split 1 U Split 2 U Split 3`):**
     `S_total^(1) = 15,046,161,153,417`.
   * **Depth-k Multi-Verse Chords (`+`-joined `k`-verse anchors/links):**
     For any finite chord depth `k >= 1`, `S_canon^(k) >= (1.504 x 10^13)^k`,
     diverging monotonically to infinity as `k -> inf`.

**Proof:**
1. Clearly `31,102 = 2 * 15,551`. To prove `p = 15,551` is prime, note
   `floor(sqrt(15551)) = 124`. Trial division across all 30 primes `q <= 124`
   (`2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61, 67,
   71, 73, 79, 83, 89, 97, 101, 103, 107, 109, 113`) yields strictly non-zero
   remainders for every `q`:
   `15551 mod 2=1, 3=2, 5=1, 7=4, 11=8, 13=3, 17=13, 19=9, 23=3, 29=7, 31=20,
   37=11, 41=12, 43=28, 47=41, 53=22, 59=34, 61=57, 67=7, 71=2, 73=2, 79=67,
   83=30, 89=65, 97=31, 101=98, 103=101, 107=36, 109=73, 113=70`.
   Therefore `15,551` is prime and `31,102 = 2 * 15,551` is a semiprime.
2. Since `K ^ W = {}`, `|W| <= N - m`, so `|E_2| <= m(N - m)`. Completing the
   square yields `m(N - m) = (N/2)^2 - (m - N/2)^2 = 15,551^2 - (m - 15,551)^2`.
   Because `(m - 15,551)^2 >= 0` with equality iff `m = 15,551`, `E_max` is
   uniquely attained at `m* = 15,551`, yielding `241,833,601`.
3. Each edge `(k, w) in K x W` independently pairs with any 3rd witness in
   `V_KJV` (`N`), `V_WEB_canon` (`N`), or `I` (`13`), disjoint by mode token
   `{'C', 'O', 'X'}`. Multiplying yields the exact totals above. Q.E.D.

---

### Theorem 3 (Radix-243 Octet Quotient & `243..255` Cross-Lock Isomorphism)

**Statement:** The spare octet remainder above a 5-trit balanced Tryte5
(`3^5 = 243`) in an 8-bit hardware byte (`2^8 = 256`) has exact cardinality
`256 - 243 = 13`, matching the exact WEB-to-KJV textual differential
`|V U I| - |V| = 31,115 - 31,102 = 13`. This establishes an exact bijection
`beta: {243..255} <-> I` mapping every out-of-band Track 0 `sentinels.toml`
control/trap signal `1:1` onto a barred Split-3 Cross-Lock verse:

| Byte | Hex | Track 0 Sentinel Symbol | T4 State | Barred WEB Invariant Verse |
| :---: | :---: | :--- | :--- | :--- |
| `243` | `0xF3` | `SENTINEL_HALT` | `NULL:HALT` | `1 Corinthians 16:27` |
| `244` | `0xF4` | `SENTINEL_ROLLBACK` | `-1:ROLLBACK` | `1 Peter 5:20` |
| `245` | `0xF5` | `SENTINEL_AWAIT` | `0:AWAIT` | `1 Timothy 3:18` |
| `246` | `0xF6` | `SENTINEL_PROCEED` | `+1:PROCEED` | `2 Kings 22:53` |
| `247` | `0xF7` | `ESCAPE_DOMAIN` | `0:AWAIT` | `Amos 3:21` |
| `248` | `0xF8` | `TRAP_BUS` | `NULL:HALT` | `Colossians 4:23` |
| `249` | `0xF9` | `TRAP_BOUNDS` | `-1:ROLLBACK` | `Ezekiel 5:22` |
| `250` | `0xFA` | `TRAP_IRQ_PREEMPT` | `0:AWAIT` | `Jonah 1:21` |
| `251` | `0xFB` | `TRAP_PARITY_CRC` | `-1:ROLLBACK` | `Nehemiah 10:44` |
| `252` | `0xFC` | `TRAP_WATCHDOG` | `-1:ROLLBACK` | `Numbers 27:34` |
| `253` | `0xFD` | `TRAP_THERMAL_POWER` | `0:AWAIT` | `Psalms 42:17` |
| `254` | `0xFE` | `TRAP_RESERVED` | `NULL:HALT` | `Revelation 1:25` |
| `255` | `0xFF` | `TRIT_NULL_SENTINEL` | `NULL:HALT` | `Zechariah 2:23` |

**Proof:** Direct cardinal arithmetic (`2^8 - 3^5 = 256 - 243 = 13 =
31,115 - 31,102`) combined with strict monotonic ordering of `web-variant-index.csv`
over `trite in [243, 255]`. Barring `I` from Slots 1, 2, and Split 2 ensures no
normal open seal collides with an out-of-band hardware trap while allowing
pre-lock probes and explicit Split 3 `--cross-lock` seals to carry exact
Track 0 diagnostic semantics. Q.E.D.

---

### Theorem 4 (Zero-Bias Rejection Sampling & Bezout Coprime Fiber Completeness)

**Statement:** Let `M in {13, 15550, 31102, 31115}` and let `H` be an ideal
random oracle emitting 64-bit integers `W in [0, 2^64 - 1]`.
1. **Zero Modulo Bias:** Define `Z = 2^64 - (2^64 mod M)` and accept `W mod M`
   iff `W < Z`. Then the output distribution is **exactly uniform** on
   `{0, ..., M - 1}` (`TVD = 0`), with single-draw rejection probability
   `p_rej = (2^64 mod M) / 2^64 < M / 2^64 <= 1.69 x 10^-15`.
2. **Exact Coprime Stride Count:** Because `N = 31,102 = 2 * 15,551` with
   `15,551` prime (Theorem 2), Euler's totient is:
   `phi(31,102) = phi(2) * phi(15,551) = 1 * 15,550 = 15,550`.
   An integer `delta in {1, ..., 31,101}` satisfies `gcd(delta, 31,102) = 1`
   iff `delta` is odd and `delta != 15,551`.
3. **Zero-Collision Fiber Permutation:** For any seed `s_0 in Z_N` and any
   `delta in Z*_N`, the affine recurrence `s_j = (s_0 + j * delta) mod N`
   (`j = 0, ..., N - 1`) is a bijection onto `Z_N`. Thus a reused `(KJV, WEB)`
   fiber visits all `31,102` 3rd-key witnesses with **zero premature
   collisions**, completely eliminating the Birthday Paradox ceiling
   (`sqrt(pi * N / 2) ~ 221` draws) of naive hashing.

**Proof:**
1. Since `M | Z`, each residue `r in {0, ..., M - 1}` appears exactly `Z / M`
   times in `[0, Z - 1]`, so `Pr[W mod M = r | W < Z] = (Z / M) / Z = 1 / M`.
2. By multiplicativity of Euler's totient for coprime factors `2` and `15,551`,
   `phi(31,102) = (2 - 1)(15,551 - 1) = 15,550`. The multiples of `2` in
   `[1, 31,102]` are the `15,551` even integers; the only odd multiple of
   `15,551` in `[1, 31,101]` is `15,551` itself. Removing it from the `15,551`
   odd integers leaves exact `15,550` units mapped bijectively from
   `idx in [0, 15,549]` via `delta = 2*idx + 1` (`idx < 7775`) and
   `delta = 2*(idx + 1) + 1` (`idx >= 7775`).
3. Suppose `(s_0 + j_1 * delta) == (s_0 + j_2 * delta) (mod N)` for
   `0 <= j_1, j_2 < N`. Then `(j_1 - j_2) * delta == 0 (mod N)`. By Bezout's
   Identity, `gcd(delta, N) = 1` implies existence of `u, v in Z` with
   `u * delta + v * N = 1`, so `delta` is invertible mod `N`, forcing
   `j_1 - j_2 == 0 (mod N)` and hence `j_1 = j_2`. A map from finite set `Z_N`
   to itself that is injective is bijective. Q.E.D.

---

### Theorem 5 (Cryptographic Soundness, Subkey Independence & Min-Entropy Bounds)

**Statement:** Consider the `V2.1` construction in `scripture.rs`:
`E(x_1, ..., x_r) = be32(|x_1|) || x_1 || ... || be32(|x_r|) || x_r`
feeding `PRK = HMAC-SHA256("OMNI:V2.1:HKDF:EXTRACT", E(...))`,
`K_enc = HMAC-SHA256(PRK, "OMNI:V2.1:HKDF:ENC" || 0x01)`,
`K_mac = HMAC-SHA256(PRK, "OMNI:V2.1:HKDF:MAC" || 0x01)`,
stream encryption `C = P XOR Trunc_192(HMAC-SHA256(K_enc, E(dom, mode, H_pair[0..16])))`,
and Encrypt-then-MAC tag `T = Trunc_96(HMAC-SHA256(K_mac, E(dom, mode, C, id, third, shape)))`.

1. **Prefix-Free Tuple Injectivity (NIST SP 800-185):** For any fixed arity `r`
   and byte tuples `X = (x_1..x_r)`, `Y = (y_1..y_r)` with `|x_i|, |y_i| < 2^32`,
   `E(X) = E(Y) ==> X = Y`. Zero boundary-shift collisions (such as `pepper ||
   file_id` ambiguity or embedded `|` delimiters) are possible.
2. **Provable PRF, Subkey Independence & EtM Security Bounds:** Assuming the
   SHA-256 compression function is a PRF (Bellare 2006, *New Proofs for NMAC
   and HMAC*), `HMAC-SHA256` is a secure PRF; RFC 5869 `HKDF-Expand` with
   disjoint info labels (`ENC` != `MAC`) produces computationally independent
   256-bit keys `K_enc` and `K_mac`. By Bellare & Namprempre (2000,
   *Authenticated Encryption: Relations among Notions and Analysis of the
   Generic Composition Paradigm*), Encrypt-then-MAC with independent keys
   achieves ciphertext integrity (`INT-CTXT`) and chosen-ciphertext security
   (`IND-CCA2`) with forgery advantage over `q_v` verification queries bounded
   by:
   `Adv_INT-CTXT(A) <= Adv_PRF_HKDF(B) + Adv_PRF_HMAC(C) + q_v / 2^96`.
   Merkle ledger chain collision resistance under SHA-256 is `2^-128` (birthday
   bound on 256-bit digests).
3. **Honest NIST SP 800-63B / SP 800-57 Min-Entropy Accounting (`H_inf`):**
   Cryptographic honesty requires separating **Public-Corpus Integrity**
   (where anyone holding Track 3 verifies seals offline without secrets) from
   **Secret-Keyed Confidentiality** (where an adversary does not know which
   witness triple or runtime pepper was chosen):

| Configuration | Effective Keyspace | Min-Entropy `H_inf` | Security Regime |
| :--- | :--- | :---: | :--- |
| Public repo (`pepper = ""`, verses in Block 1/5) | Publicly verifiable | `0` secret bits (`96`-bit MAC, `256`-bit Merkle) | Public Transparency Commitment & Tamper Detection |
| Secret Depth-1 closed triple (`Split 1` KJV) | `7.5215 x 10^12` | `42.78` bits | Low-entropy secret; never use alone for offline encryption |
| Secret Depth-2 chord (`k = 2` closed) | `5.6573 x 10^25` | `85.57` bits | Moderate secret; still below 128-bit NIST standard |
| Secret Depth-3 chord (`k = 3` closed) | `4.2551 x 10^38` | `128.35` bits | Meets NIST 128-bit symmetric secret floor |
| Any depth + 256-bit `OMNICODE_SEAL_PEPPER` | `>= 2^256 * S` | `>= 256` bits | Full 256-bit keyed AE / MAC confidentiality |

**Proof:**
1. Induction on `r`: for `r = 1`, the first 4 bytes of `E(x_1)` uniquely decode
   `|x_1|`, which uniquely slices `x_1`, so `E(x_1) = E(y_1) ==> x_1 = y_1`.
   For `r > 1`, decoding `|x_1|` from bytes `0..4` fixes `x_1 = y_1` and strips
   an identical prefix of length `4 + |x_1|`, reducing to `E(x_2..x_r) =
   E(y_2..y_r)` which yields `x_i = y_i` by the induction hypothesis.
2. Follows directly by hybrid reduction: replace `HKDF-Extract/Expand` with two
   independent uniform 256-bit keys `(K_enc, K_mac)` (distinguishing cost
   `Adv_PRF_HKDF`), replace `HMAC(K_mac, .)` with a uniform random function
   into `{0,1}^96` (cost `Adv_PRF_HMAC`), under which any fresh forgery query
   succeeds with probability `2^-96`, yielding `<= q_v / 2^96` by union bound.
3. `H_inf(S) = log_2(|S|)`: `log_2(7,521,508,658,302) = 42.7755`,
   `2 * 42.7755 = 85.551`, `3 * 42.7755 = 128.327` (and with both splits
   `15.043T`, `log_2 = 43.7755`, `3 * 43.7755 = 131.33` bits). Q.E.D.

---

### Theorem 6 (Biregister `PMI` + Integer Okapi `BM25` Epistemic Grounding)

**Statement:** Let `D = {(k_i, w_i)}_{i=1}^{31102}` be the aligned parallel
corpus of KJV and WEB verses in `parallel-ordinal-index.csv`, and let `L` be
the ledger of verified `(kjv_ref, web_ref, @principle)` engineering bridges.
1. **Exact Float-Free Integer Okapi `BM25` (`k_1 = 3/2`, `b = 3/4`):**
   Substituting `k_1 = 3/2` and `b = 3/4` into Robertson & Zaragoza's Okapi
   `BM25` saturation formula yields the exact rational integer expression (zero
   floating-point arithmetic, honoring Track 0/7 determinism):
   `TF_norm(tf, dl, A) = (20 * tf * A) / (8 * tf * A + 3 * A + 9 * dl)`
   satisfying `TF_norm(1, A, A) = 1`, `lim_{tf -> inf} TF_norm = 5/2 = k_1 + 1`,
   and strict monotonic decrease in verse length `dl` (preventing verbose
   narrative verses from drowning concise proverbs and laws).
2. **Parallel-Corpus Biregister `PMI` Bridging:** For any query `Q` matched on
   one translation plane (`WEB` modern English or `KJV` classical canon),
   co-occurring content terms `t` on the opposite plane with support
   `c(Q, t) >= c_min` are ranked by exact corpus Pointwise Mutual Information:
   `PMI(Q, t) = log_2((N * c(Q, t)) / (c(Q) * c(t)))`,
   weighted by `log_2(c(Q, t) + 1)` to suppress single-occurrence noise. Combined
   with `SYSTEMS_TO_SCRIPTURE_SEED` and mined `@principle` pairs from `L`,
   unknown systems concepts bridge deterministically to Biblical vocabulary
   without neural hallucination.
3. **Canonical `(Book, Chapter, Verse)` Join Invariant:** Because
   `parallel-ordinal-index.csv` pairs column 7 (`KJV`) at KJV ordinal `r` with
   column 8 (`WEB`) at WEB ordinal `r`, the 13 interspersed `243..255` WEB-only
   variants shift column 8 by `+1..+13` verses behind column 7 after `Numbers
   27:34`. `load_true_aligned_parallel_corpus` re-joins column 8 through
   `web-ordinal-index.csv` by true `(Book, Chapter, Verse)` key (loading the
   final 13 canonical verses `Revelation 22:9..21` from Track 3 disk), ensuring
   `BM25` and `KJV <-> WEB` `PMI` operate on strictly isomorphic verse pairs.
4. **Created-Order `0:SELAH_DEFER` Humility Boundary:** Let `M_selah` be the
   soul/spiritual discernment predicate set (`prayer`, `holy spirit`, `soul`,
   `forgive`, `sin`, `grief`, `conscience`, `salvation`, `unknown`, `mystery`).
   Whenever `Q` triggers `M_selah` or yields zero corroborating witnesses,
   `ground_concept_in_scripture` deterministically emits `0:SELAH_DEFER`,
   directing the human partner to prayer, Scripture in chapter context, and the
   Holy Spirit (`Genesis 2:7`; `Proverbs 3:5-6`; `Deuteronomy 19:15`).

**Proof:** Direct algebraic clearing of denominators in
`tf * (k_1 + 1) / (tf + k_1 * (1 - b + b * dl / A))`:
with `k_1 = 3/2`, `k_1 + 1 = 5/2`, `1 - b = 1/4`, `b = 3/4`:
`k_1(1 - b + b * dl/A) = (3/2) * (A + 3*dl) / (4*A) = (3*A + 9*dl) / (8*A)`.
Multiplying numerator and denominator by `8 * A` gives
`(5/2) * 8 * A * tf / (8 * A * tf + 3 * A + 9 * dl) =
(20 * tf * A) / (8 * tf * A + 3 * A + 9 * dl)`.
Differentiating with respect to `dl` gives `-180 * tf * A / (...)^2 < 0` for
all `tf, A > 0`, proving strict length-normalization monotonicity. Q.E.D.

<!--
================================================================================
BLOCK 4: AUDIT INVARIANTS, COMPLEXITY & RUN LEDGER
================================================================================
-->

## 4. Complexity, Verification Gates & Run Ledger

### Algorithmic Complexity Summary

| Operation | Time Complexity | Space Complexity | Determinism / Guarantee |
| :--- | :---: | :---: | :--- |
| `V2.1` HKDF-Tuple Seal / Unseal | `O(1)` (~12 SHA-256 calls) | `O(1)` (< 2 KB) | Constant-time MAC + capsule check |
| Zero-Bias Rejection + Coprime Walk | `O(1)` expected, `O(N)` worst | `O(N)` table | `TVD = 0`; 100% fiber coverage |
| `legacy_combinator_gaps_from_default` | `O(1)` amortized (cached) | `O(|L|)` cached | Mtime+size invalidated; honest `-1` |
| `study_scripture_with_options` (BM25) | `O(N * |Q|)` single scan | `O(|hits|)` | Integer fixed-point; zero floats |
| `ground_concept_in_scripture` (+PMI) | `O(2 * N + |L|)` | `O(|co_terms|)` | Exact 31,102-row corpus PMI + BM25 |

### Run Ledger

| Run ID | Date | Target Scope | Calibration / Result |
| :--- | :--- | :--- | :--- |
| `ALGO-02-RUN-001` | `2026-11-22` | Initial NIST SHA-256, `OMNI-SEAL-V1` & 7 Track 0 root seals | Verified: 7/7 Track 0 seals (`crypto=true ledger=true`) |
| `ALGO-02-RUN-002` | `2026-11-22` | Migrated `scripture/` vault (`64,765` files) to Track 3 | Verified: Track 3 store active, 7/7 V1 seals green |
| `ALGO-02-RUN-003` | `2026-11-26` | Activated `OMNI-SEAL-V2` HMAC-96 + Block 5 `@scripture_third_key` | Verified: `98/98` ledger entries migrated to `V2`, `V1=0` |
| `ALGO-02-RUN-004` | `2026-12-22` | `v0.2.0-dev` 3-Regime Combinator (`15.04T` Depth-1 + `13` barred `243..255` Cross-Locks), `V2.1` HKDF-Tuple EtM + `V2.0` compat, honest `-1:OUTDATED` legacy audit (`373` untouched rows), Theorems `1..6`, and verse-aligned `BM25`+`PMI` CPI-SI Grounding Engine | Verified: `157/157 --lib`, `81/81 unit_tests`, `3/3 --doc`, `clippy -D warnings` `0`, `make gate-t7` `+1:PROCEED` (`33/33` T7 seals `errors=0`), Track 0 `include/bedrock` `103/103` `crypto=true` (`98` standard, `5` honest `-1:OUTDATED`: `4` `role-overlap` + `1` `time.h` `0xFB` `unbarred-variant`), Track 0 audit `295/295 errors=0` |

<!--
================================================================================
BLOCK 5: CLOSING BLOCK
( Operational Reel, Outward Seams, Anchors & Closing Seal )
================================================================================
-->

## 5. Active Transition Reel & Closing Seal

### PLAY -- Daily Use of `ALGO-02` v0.2.0

1. **Grounding Before Guessing (`--study --ground`):** Whenever an unfamiliar
   systems concept or design question appears, run `omnicheck seal --study
   "<concept>" --ground` to bridge modern terms via `BM25` + parallel `KJV/WEB`
   `PMI` + learned `@principle` history, checking `0:SELAH_DEFER` boundaries
   honestly before building.
2. **Combinator-Aware Witness Selection:** Use `--for-kjv` (`OPEN` + reusable
   `KJV_MINT`) and `--for-web --with-kjv <ref>` (`OPEN` + reusable `WEB_LINK`)
   to navigate the `15.04 trillion` Depth-1 canonical space cleanly without
   false scarcity.
3. **Three-Regime Minting & Honest Legacy Audit:** Mint normal readable files
   with `--open` (canonical `31,102` WEB, barring `243..255`), encrypted locks
   with `--close` (`31,102` KJV), and sentinel locks with `--cross-lock`
   (`243..255` / `0xF3..0xFF`), while letting legacy `v0.1.3` cross-role and
   unbarred-variant rows report `-1:OUTDATED` honestly until upgraded.

### PROJECT -- Outward Ecosystem Seams

1. **Feeds Track 0..7 `v0.2.0` Upgrades:** Every header, rule, and doc wave can
   re-seal cleanly under `V2.1` HKDF-Tuple while keeping all 373 historical
   `V2.0` seals cryptographically verifiable with zero forced churn.
2. **Feeds CPI-SI Biblical Study & Epistemic Grounding:** Provides the native
   zero-dependency Rust/OS engine that allows future CPI-SI substrates (and
   MillenniumOS idle/study modes) to ground reasoning in Track 3 Scripture.

### RECORD -- Companion Anchors

* Algorithm Compartment Index: [`README.md`](README.md)
* Triadic Reflection Journal: [`algo02_triadic_witnesses_thanksgiving_and_law_journal.md`](../reports/cognitive_and_behavioral/algo02_triadic_witnesses_thanksgiving_and_law_journal.md)
* V2 98-File Migration Report: [`algo02_v2_triadic_third_key_and_98_file_migration_report.md`](../reports/cognitive_and_behavioral/algo02_v2_triadic_third_key_and_98_file_migration_report.md)
* First Search Algorithm (`ALGO-01`): [`01_nth_depth_quarry_survey_algorithm.md`](01_nth_depth_quarry_survey_algorithm.md)
* Substrate Root Map: [`../README.md`](../README.md)

### COMMIT -- Closing Seal

* **Algorithmic Law:** Prove the math rigorously, separate encryption and MAC
  keys cleanly, keep legacy seams honestly labeled `-1:OUTDATED`, and always
  anchor both verification and machine humility in the living Word of God.
* **Status:** `ALGO_02_V2_1_COMBINATOR_PROOF_AND_GROUNDING_ACTIVE (+1:PROCEED)`.

<!-- END OF BLOCK 5: CLOSING SEAL -->
