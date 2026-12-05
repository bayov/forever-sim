# Rotations and resources: pass 95

- Master: 001cdfc3c (last audited dcd34ff4c). Client 1.60.1.71309. Result: findings (1 new, 1 resolved, 1 corrected).
- Forced pass after the Dec 4/7 class tuning round's step 2 (rotation re-tunes) merged.

## What changed

| File | Change | Reaches presets |
|---|---|---|
| sim/**/*.go (non-test) | none (only goldens, test files, report hashes) | - |
| rogue APLs (`apl_logic_diff.py dcd34ff4c 001cdfc3c`) | Subtlety: Garrote from Vanish/Shadowmeld, Rupture 3+, SnD 4+, Hemo/Evisc timed to the MH swing; SFD: Vanish dropped, Eviscerate 3+, Thistle Tea 20; Mutilate: Vanish dropped; 10455 cast line -> 13965 on the 4 non-Combat builds | 4 rogue builds |
| ui/rogue/presets.ts | `InstantMainHandOptions` on SFD, SFS, Subtlety; Combat Daggers talents | rogues |
| ui/hunter/apls/bm.apl.json, BM talents | Summon Hawk for Spirit Bond; weave slack 0 -> 0.5 s | 3 BM builds |
| Elemental APLs, talents | downranked bolt line dropped; Mindfulness -> Improved Lightning Shield | 2 Elemental builds |
| Enhancement Imp GW talents | talent string only (Enhancement APL unchanged: bolt at 5 Maelstrom stacks) | Imp GW |
| tank/healer APLs (prot paladin, bear, Holy tank healer) | not DPS presets | - |

Shared run (20k, seed 1): all 68 DPS presets within 1.1 of published. Baseline not refreshed (no sim change).

## Spot checks of the re-tunes (ab.py screen: 8k it, 180 s, S0 1e6, B-A)

| build (A at 180) | variant | B-A |
|---|---|---|
| Subtlety (1026.6) | drop Garrote-from-Vanish and Shadowmeld Garrote | -20.0 |
| | Rupture 2+ / 4+ | -3.5 / -9.2 |
| | SnD 3+ / 5+ | -4.0 / -10.0 |
| | Thistle Tea at 0 / 15 / 20 / 25 / 30 (now 10) | -5.6 / +2.3 / **+2.4** / +2.2 / -4.3 |
| SFD (950.7) | Eviscerate 4+ (now 3+) | -5.6 |
| | Thistle Tea 0 / 10 / 30 (now 20) | -0.1 / +0.5 / -3.4 |
| | Vanish -> Ambush back / Vanish -> Garrote | -3.2 / -1.7 |
| Mutilate (957.0) | Eviscerate 3+ (now 4+) | -15.5 |
| | Thistle Tea 0 / 20 / 30 (now 10) | -0.6 / -2.8 / -3.8 |
| | Vanish -> Ambush back / Vanish -> Garrote | -2.2 / -1.7 |
| BM (1025.0) | Summon Hawk only with no hawk out (now <2) | -20.2 |
| Enhancement L60 (1037.9) | bolt at 4 Maelstrom stacks (now 5) | -18.8 |

The round's re-tunes hold; the one gain is Subtlety's Thistle Tea threshold, confirmed at 20k on two seed sets
(pooled +1.66 / +2.06 / +2.15 at 120/180/300 s): **rotations-20261205-2** (low).

## Optional (under the bar)

- SFD Thistle Tea 10 instead of 20: +0.5 at 180 s (screen only).

## Open findings checked

- rotations-20261112-1 (poison swap): landed as proposed in 6ee82343b; resolved.
- rotations-20261205-1 (10455 lines): corrected. Blackhand's Breadth (13965) has a Use under Forever (crit mark,
  item_effects.go:3495), so the rogue re-tune's 13965 cast line is right. Still naming 10455: Combat Daggers/Swords,
  feral (2), Enhancement (4), Sub Holy Undead. Swapping 10455 -> 13965 measured: Combat Daggers -0.11, feral 0.00,
  Enhancement 0.00 (screen). Inert; kept low as a cleanup. Note: many other builds (hunter, mage, paladin, priest,
  warlock) still wear 10455 and name it legitimately.
- rotations-20261204-1 (Robe of the Archmage press rule): sim unchanged; still open.

## Not done this pass

- Baseline TSV not refreshed (no sim change; reqs moved for rogue/hunter/shaman, the shared run covers them).
- Open items in passes/rotations.md (Windfury main-hand timing, Phase 0 trinket lines for all classes, Enhancement
  imbue, paladin hasted GCD) untouched: the machine was loaded (load ~9 on 4 CPUs).
