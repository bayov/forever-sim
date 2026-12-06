# Rotations and resources: pass 99

- Master: ba4bd132d (last audited 6069ef8be). Client 1.60.1.71309. Result: quiet (no new finding; open findings re-checked, unchanged).
- Gate: 34 watched files: rogue/hunter/paladin/priest/shaman sim tuning, core buffs/debuffs, Forever dungeon set procs, rotopt, three Enhancement APLs.

## What changed (6069ef8be..ba4bd132d)

| Change | Commit | Rotation effect |
|---|---|---|
| Rogue Dec 7 exact client values (Eviscerate, Rupture, Garrote, poisons, Shank), Dual Wield Specialization 50/100% | 8240672ce, c2e84a42a | Combat/Seal Fate +26 to +41, Mutilate -18.5, Subtlety -20 (regress.py, same reqs). Finisher choices re-checked below: current rotations hold. |
| Improved Mind Flay 18/35% | 8db33fb83 | Shadow +31.7, Shadow-Holy +29.8. Mind Flay is already the filler; no rotation question. |
| Hunter exact values (Arcane Shot r6 122, Hunter's Mark, Trueshot, Hawk 4% RAP) | 61e81e82d | BM -2.3. |
| Paladin exact values (Seal of Fury, Judgement of Fury, Holy Shield, Holy Shock) | 158e24386 | Under 1 DPS on every paladin preset. |
| Forever set procs: one cast trigger when two bonuses share it | f6f5b6e26 | Enhancement -5.8 to -18.6 with the same reqs (imp-gw most). A mechanics fix, not a rotation issue. |
| Enhancement: Maelstrom Lightning Bolt (5 stacks) moved above unconditional Earth Shock | a14cfea59 | Reqs carry it. Confirmed below. |
| Warrior and Enhancement Phase 0 re-ranks, Warrior Alliance copies | many | Gear only. |

- `apl_logic_diff.py 6069ef8be ba4bd132d`: 3 files (the Enhancement reorder). Req vs APL drift: only the six reqs of rotations-20261206-1.

## A/B (ab.py, 20k as 8x2500, B-A at 120 / 180 / 300 s, S0 1e6 | 2e8)

| Build | Variant B | S0 1e6 | S0 2e8 | Verdict |
|---|---|---|---|---|
| rogue__subtlety (A 1003.5) | Rupture at 5 CP, not 3 | -18.2 / -17.8 / -18.8 | -17.2 / -16.6 / -17.9 | loses |
| rogue__subtlety | no Rupture | -65.9 / -71.2 / -71.7 | -64.8 / -70.2 / -71.0 | loses |
| rogue__combat-swords (A 986.4) | Rupture at 5 CP with SnD up, before Eviscerate | -36.0 / -32.1 / -30.4 | -36.4 / -32.2 / -30.6 | loses |
| rogue__mutilate (A 938.7) | same Rupture line | -6.1 / -5.0 / -4.8 | -6.1 / -4.9 / -4.7 | loses |
| rogue__mutilate | Eviscerate at 5 CP, not 4 | -8.7 / -8.0 / -7.9 | -9.0 / -8.2 / -8.1 | loses |
| shaman__enhancement-level60 (A 1044.0) | old order (Earth Shock above Maelstrom LB) | -1.2 / -0.65 / -0.9 | -1.05 / -0.9 / -0.2 | master's new order is right (+0.8 pooled at 180) |

## Open findings

- rotations-20261206-1 (six reqs with Shadowmeld lines): unchanged, still drifted.
- rotations-20261205-1 (stale 10455): unchanged; trinkets of the named builds unchanged (Enhancement 13965 + 22321, feral and Combat 13965 + 19289, Frostfire 13968 + 272438, Sub Holy Undead 13965 + 19812).
- rotations-20261204-1 (Robe of the Archmage press rule): sim/common/forever_armor_uses.go untouched. Still open.

## Baseline

- New `ref/rotations/baseline_ba4bd13_3000it_seed424242.tsv` (68 rows) replaces baseline_d7ac19d.

## Optional / open items

- Mutilate and Subtlety lost 18-20 under the exact rogue values while the Combat builds gained 26-41 from Dual Wield Specialization 50/100; Mutilate/Subtlety talent builds may now want DW Spec points. That is a talent choice, outside this pass; flag for the next rogue talent search.
- `tools/audit/rotations/req_apl_drift.py` is still missing; this pass used an ad-hoc check.
