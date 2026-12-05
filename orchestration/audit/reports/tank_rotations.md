# tank_rotations pass 43

master dcd34ff4c, 2026-12-05. Previous pass on b15ab7057 (baseline written on fb177b9cb, pass 42).

## What changed (gate: 12 files)

| path | commit | effect on tank scoring |
|---|---|---|
| sim/druid/bear.go, bear_attacks.go, talents.go | 6fe526031 Dec 7 bear tuning | Natural Reaction 2% dodge a point, Thick Hide 1 Defense a point, Lacerate 20% weapon a stack, threat Maul 1.2 / Lacerate hit 1.5, ticks 2.3 / Primal Bite 2.1. Bear rows move (below) |
| sim/paladin/righteous_fury.go, seal_of_fury.go, holy_shield.go | 5f986aae7 Dec 7 Protection tuning | Righteous Fury 80%, Fury and Holy Shield damage x0.82, Seal of Fury absorbs the whole hit, Imp. RF 4/8/12%. Paladin rows move (below) |
| sim/paladin/holy_shock.go, holy_talents.go | 00e0ab66f Holy tuning | none: tank requests cast no Holy Shock |
| sim/shaman/talents.go, item_sets_pve.go | 6fa538cb2 shaman tuning, Elemental T1 5P | none: Warden rows bit-identical |
| sim/warrior/item_sets_pve.go | 0b5449ddb Tier 1 5P redesign | none: warrior rows bit-identical |
| sim/core/debuffs.go | 88182851e hunter tuning | none seen: warrior and Warden rows bit-identical |

No tank APL, request, rotopt tank template, encounter, tankbench or tankscore change.

## Baseline (91 runs, 1,000 iterations, default seed)

Rewritten `ref/tank_bench/summary.tsv`. Warrior (4 requests) and Warden (3) bit-identical. Bear and paladin rows
moved by the tuning commits above, as their commit messages describe (not a finding):

| request (weight) | scoring mean before | after | SafeDPS | TPS | healing needed |
|---|---|---|---|---|---|
| druid_bear_max_threat (1/3) | 5658.8 | 5259.5 | 3213 -> 2991 | 2989 -> 2771 | 820 -> 776 |
| druid_bear_balanced (1) | 4058.7 | 3834.7 | 2936 -> 2748 | 2809 -> 2600 | 636 -> 585 |
| druid_bear_max_survival (3) | 2038.7 | 2082.2 | 1903 -> 1753 | 1872 -> 1705 | 226 -> 185 |
| paladin_protection_max_threat (1/3) | 4053.5 | 5064.5 | 2203 -> 2680 | 1959 -> 2379 | 376 -> 320 |
| paladin_protection_balanced (1) | 3296.2 | 4373.2 | 2098 -> 2558 | 1861 -> 2265 | 323 -> 272 |
| paladin_protection_max_survival (3) | 1660.3 | 2761.8 | 1681 -> 2066 | 1494 -> 1832 | 208 -> 171 |

Bear threat about -7% (Lacerate and Primal Bite threat cuts outweigh Maul's 1.2 and Lacerate's doubled hit),
damage taken -5%. Paladin threat about +22% (Righteous Fury 80%), healing needed -8 to -18%.

## Rotation lines tried (paired, default seed, 1,000 iterations, scoring mean B minus preset)

The tuning changed the relative threat of Maul, Lacerate and Primal Bite and of Holy Shield, so the lines those
values steer were re-tested:

| preset | change | diff ± se |
|---|---|---|
| bear Balanced | Maul at 10 Rage (was 20) | 0.0 ± 6.0 |
| bear Balanced | Maul at 35 Rage | -9.8 ± 8.1 |
| bear Balanced | Maul above Primal Bite | 0.0 ± 0.1 |
| bear Balanced | Lacerate refresh under 8 s (was 4 s) | -0.2 ± 0.6 |
| bear Balanced | Swipe filler at 80 Rage added | -145.4 ± 16.2 |
| bear Max threat | Maul at 10 / 35 Rage | -0.2 ± 0.9 / -4.4 ± 1.3 |
| bear Max survival | Maul at 25 / 60 Rage (was 40) | -118.5 ± 41.6 / -255.0 ± 36.7 |
| bear Max survival | Swipe filler at 60 Rage (was 80) / no Swipe | -206.5 ± 29.8 / -50.3 ± 29.9 |
| paladin Balanced | Holy Strike above Holy Shield | -31.8 ± 8.3 |
| paladin Balanced | Consecration above Holy Shield | -29.3 ± 13.6 |
| paladin Balanced | Consecration mana gate 30% / 45% / 80% (was 60%) | 0.0 / 0.0 / +0.4 ± 2.4 |
| paladin Max threat | Holy Strike / Consecration above Holy Shield | -23.1 ± 4.0 / -12.8 ± 8.2 |
| paladin Max survival | Holy Strike / Consecration above Holy Shield | -30.5 ± 24.1 / +4.8 ± 33.4 |
| paladin Max survival | Consecration mana gate 40% | +1.0 ± 5.3 |

None wins past its error: the presets hold after the tuning. Files: `$AUDIT_WORK/tank_rotations/ab/*.out`
(scratch); variants made with `tools/audit/tank_rotations/mk_bear.py` and `mk_paladin.py`, run with `abtest`.

## Findings

- New: tank_rotations-20261205-1 (low): the bear Lacerate filler note still says 50% weapon damage at 5 stacks;
  it is 100% under the Dec 7 tuning (rotopt template, APLs, requests, DPS Report data).
- Open, user calls, not re-tested: 20261104-11 (warrior Max survival armor trinket), 20261104-3 (paladin Bulwark 13 s).

## Open items

- Windfury main-hand timing (pass doc): not done this pass either.
- Setup note: `tools/audit/setup.sh` doesn't generate the Go protos; a fresh session needs
  `PATH=$PATH:$HOME/go/bin make sim/core/proto/api.pb.go` before building tankbench.
