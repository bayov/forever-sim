# Fairness pass 89 (2026-12-27, master 092384d94)

Previous: pass 88 at bdc5bc098 (sweep baseline bdc5bc098, 180 s, Phase 0 sets). Client 1.60.1.71619. Due: 616 watched files changed: the Phase 1 move (standards 43, 2026-12-10), 170 s fights (standards 46, 2026-12-21), client 71619 and the Dec 16-24 hotfixes, the Warcraft Logs batches 4-11, the Enhancement Stormstrike hold (1e3c0144a), the aura-65 casting-speed no-stack rule (43f2904bd, 870d6bafb), and the full report re-sim (simmed at bcb7af55a, published 092384d94).

No race sweep this pass (instructed: read the re-sim's outputs; the sweep baseline is 180 s on Phase 0 sets, so it no longer compares). Sources: ui/dps_report/data/builds.json at 092384d94 against fa9a1d54a (the last publish, already 170 s and Phase 1), the re-sim's requests and out/*.json (race tables at 10k with paired SE), and four paired A/B sims on the 092384d94 CLI.

## Shared changes, applied evenly?
| Check | Result |
|---|---|
| Re-sim coverage | All 68 DPS builds at 20,000 iterations, 170 ± 20 s, from one run (parallel/20261227-bcb7af5). |
| Request settings since bdc5bc098 | Only two differences across the 68 requests: fight length 180 -> 170 (all 68) and channelClipDelayMs 50 -> 115 (the three priest requests). Encounter, target, raid hits, reaction time, natural flask zone the same everywhere. |
| Raid buffs / debuffs / consumables | Unchanged since pass 88; per-group buffs as standards 12 / 25 (melee groups GoA + WF, casters Moonkin, warlocks no melee buffs). |
| Casting-speed no-stack (aura 65) | Routed through Unit.AddCastSpeedNotStack under Forever: haste enchants (character.go:375, item_swaps.go), the five tier 2-pieces (druid, hunter, paladin, shaman, warrior), Berserking, Wind Blessed, Flask of Natural Swiftness, Mind Quickening Gem, Spellstone, Nature's Grace, Warchief's Blessing. The other MultiplyCastSpeed callers are an item's own haste on a swap and an instant-cast item trick. Forever items' haste is a rating (stat 36), not aura 65, so stacking it is right. |
| Builds that stack haste enchants | Ret (10 builds) and Survival wear Arcanum x2 + Minor Haste, Enhancement and Fury DW Arcanum x2. The second Arcanum still holds (melee haste stacks): paired 4000 x 2 seeds, Ret twist -3.5 for Voracity +8 Str, Enhancement -2.9 for Voracity +8 Int. No stale enchant pick. |
| Channel delay | Shadow's 115 ms (a52c7907a, user ruling) rests on a client rule ("no queue behind a channel") that hits every channel; the mages' Arcane Missiles keep 50 ms. **fairness-20261227-1.** |
| Pets | b84b46873 (creature dps 72.5435) reached hunter pets and demons alike: BM +1.1%, Demonology +1.2%, Destruction +0.9%. |
| Rotation baselines | Only one APL change in range: the Enhancement Stormstrike hold, tuned at 170 s on b0fbf9381, the same sim as the re-sim (+0.08 to +1.11). No other class was re-tuned. |
| BiS lists | Every DPS Phase 1 list was ranked 2026-12-17/18 at 180 s, on sims of those days; all the same age, so none is behind the others. phase0_check.py --phase 1: no request off its set; open items 1.1 to 2.3 above a pick spread over nine specs (gear pass's to sort). |

## What moved (fa9a1d54a -> 092384d94, published DPS)
40 of 68 moved by 1% or more. Each traces to its own class's commits; no class without a change moved.
- Mages: Arcane +5.3%, Fire +4.8%, Frostfire +2.0% (492e8298f Dec 22 nuke damage, d77cb9954, 156044b6e, 1799a38f6 Eureka); Frost flat (c26a35e07).
- Paladins: twist -4.5%, sub-Holy -4.4%, Shock -3.4% (paladin log fixes 1fc3cd6c6, eb1802fc6, 18a4b13be, f9ffe8063, aa73820ae Shadow Oil and chili lose spell power, 43f2904bd).
- Enhancement -4.0% to -4.2% (9b2bf8b73, f9ffe8063, aa73820ae, 43f2904bd; 1e3c0144a +0.1 to +1.1).
- Subtlety -2.9%, Fury DW -2.0% to -2.3%, Feral -1.5%, Balance -0.6% to -1.5%, Shadow -1.4%, Affliction -1.4%, Smite -1.4%, Arms -0.5% to -1.4%; hunters BM / Survival +0.5% to +1.1%, Demonology / Destruction +0.9% to +1.3%.

## Ranking (published, report race)
Subtlety 1239.9, SF Swords 1192.0, Fury DW 1181.5, Fury 2H 1177.9, Combat Swords 1171.7, Arms 1165.1, Enhancement 1162.9, Feral 1158.6, Survival 1131.2, SF Daggers 1129.9, BM 1125.9, MM 1124.1, Lone Wolf 1112.7, Combat Daggers 1097.4, Ret twist 1080.6, Mutilate 1076.6, Demonology 1054.4, Fire 1052.0, Ret sub-Holy 1042.4, Shadow 1025.9, Destruction 1023.2, Elemental 1015.5, Ret Shock 1006.6, Affliction 999.3, Frostfire 982.4, Shadow Bolt 982.4, Balance 977.6, Arcane 955.5, Destruction Fire 942.4, Balance Wrath 905.7, Frost 828.9, Smite 711.5. Top over bottom 1.74x. Full table: orchestration/fairness_report.md §1.

## Races (builds.json race tables, 10k)
Over the report race by 1 or more: Fire Gnome +4.9, Lone Wolf High Order +4.5, Ret sub-Holy Dwarf +2.0 to +2.2, Feral Windshaper +2.0 / +1.6, Balance FF duties High Order +1.3 / +2.0, Affliction Orc +1.3 to +1.9, MM variants High Order +1.6 / +1.9, Ret Shock Dwarf +1.2, Frost Undead +1.1.

## Findings
- New: fairness-20261227-1 (medium, needs user ruling): the 115 ms channel delay is on the priests only; Arcane -5.4, Frost -3.4, Fire -1.4 with it (paired). fairness-20261227-2 (low): new race gaps on Ret sub-Holy / Shock, Feral, Affliction.
- Resolved: -20261205-1 (Frostfire Gnome; 156044b6e), -20261204-1 (Shadow Bolt own set; d46ae672a), -20261125-3 (Demonology now Orc-best).
- Updated: -20261207-1 (LW +4.5), -20261203-3 (warlocks settled; Fire Gnome +4.9, Frost +1.1 left), -20261124-2, -20261125-1 (variants only), -20261118-1 (FF duties only).
- Not re-checked: published against a fresh sweep (no sweep); the results auditor's 20k re-sim covers it. The sweep baseline stays bdc5bc098 until the next full sweep, which needs a 170 s, Phase 1 run.
