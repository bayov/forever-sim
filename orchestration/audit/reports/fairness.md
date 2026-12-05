# Fairness pass 76 (2026-12-05, master 001cdfc3c)

Previous: pass 75 at dcd34ff (baseline sweep dcd34ff). Client 1.60.1.71309. Forced pass after class tuning step 2 (Blizzard's "Class Tuning Incoming – December 4, 7"): re-tunes, two rogue gear re-ranks, race rows and the report re-sim, published at 001cdfc3c.

## What changed (dcd34ff..001cdfc3c, gated paths)
- No sim code (only shaman test goldens and report hashes).
- Rogue 6ee82343b / 6e93a0b49: new APLs and talents on all six builds; Seal Fate Daggers main hand Alcor's Sunrazor, Seal Fate Swords off hand Felstriker (both factions); both SF lists re-made on dcd34ff.
- Shaman 12c6d44ac / 930421dbb: Elemental talents (Mindfulness -> Improved Lightning Shield), Imp GW takes Maelstrom Weapon 5; Enhancement gear re-rank left open.
- Hunter 001f66d79: BM to Summon Hawk (variants follow); gear kept ("stat weights barely move").
- Priest da969770e: Shadow knobs re-checked, metas only.
- Mage / warrior presets: comments only (T1 5P measured). Every other meta: published numbers only (662010109).
- Race tables re-run for rogue, shaman, hunter, priest; report re-simmed and published (001cdfc3c).

## What I checked
No full race sweep this pass: no sim code moved, the shared run matches the published numbers, and the published race tables were just re-run. Sims kept to the checks below (the healer auditors share the 4 CPUs).

- **Published against current:** the shared 20k run (/tmp/audit-work/runs/master) is within 1.1 DPS of every published number, 68 of 68. The tuned specs were re-simmed together with the rest, so the published order matches what the requests sim. Confirms results-20261205-1's re-sim.
- **Raid buffs, debuffs, party buffs, encounter, sim options:** a per-request diff of all 68 requests against dcd34ff (scratch `consist.py`) shows no change other than key order. The role split is as before (casters without melee totems / Might, warriors and rogues without Mana Spring, hunters without Strength of Earth / Windfury, druid duty variants without Moonkin / LotP), the duty debuffs as before. One encounter everywhere except Sub Holy Undead and Arms dragonkin (by design).
- **Consumables:** identical to dcd34ff on every request, the re-tuned ones included (flask, food, elixirs, potion, Zanza, Sapper, imbues, conjured). The same nine requests still carry no filler explosive (fairness-20261125-2, re-measured below).
- **Race picks:** read from the published race tables (ui/dps_report/data/races.json). Subtlety is now Night Elf-best (1026.3 vs Undead 1022.8) on its new APL, so it leaves fairness-20261203-3. No re-tuned spec gained a race gap: SF Swords, Mutilate, Combat, SF Daggers, Shadow (Undead), Enhancement (Orc), Elemental (Windshaper) and BM (Orc, with Summon Hawk) are all best at their report race. Still open: MM Night Elf +1.7, the seven Undead specs (+0.9 to +6.3), Frostfire Gnome +2.4, Fire Undead +3.3, Balance High Order +4.0 / +6.4.
- **Gear (standards 43):** phase0_check.py: no request is off its list; no legality flag on a DPS list beyond the old sub-2 DPS "open" items (Destruction, Enhancement, BM, Ret). Where the class tuning moved stat values:

| Spec | List made | Re-checked after the tuning | Status |
|---|---|---|---|
| Rogue SF Daggers / SF Swords | 2026-12-05, dcd34ff | full re-rank | done, but SFS's Felstriker skipped the gold line (fairness-20261205-3) |
| Rogue Mutilate, Combat, Subtlety | 12-03 / 12-04 | weapon and poison searches (6ee82343b) | reason recorded |
| Hunter (4 lists) | 12-03 / 12-04 | stat weights checked (001f66d79) | reason recorded |
| Enhancement | 12-03, 5f088bf | re-rank left open, about +20 | fairness-20261205-2 |
| Elemental, Shadow | 12-03, 5f088bf | no gear note | fairness-20261205-2 (unmeasured) |

- **Gold line on the new weapons:** Felstriker (2352.9g in phase0_content.json) is infeasible on Mutilate, Combat Daggers, SF Daggers, Subtlety and Fury DW (137 to 623g per DPS), but has no SFS price, so SFS picks it. Paired 10k, report request, off hand only changed: Felstriker 989.2, Alcor's Sunrazor 984.8, Bonescraper 983.6, Distracting Dagger 983.2: about 420g per DPS over Bonescraper. Alcor's Sunrazor (SFD's new main hand) has no price at all though its note says about 300g; Teebu's has a 5000g hand price.
- **Explosives re-measured** (paired 10k, seeds 1 / 1000003, mine over none): Mutilate +6.5, Combat Swords +6.3, Combat Daggers +6.6, SF Swords +6.7, Fury DW +3.2, Fury 2H +2.3, Ret +6.9, Shock Ret +7.7, Sub Holy +7.6. SF Swords with the mine (995.9) would pass Lone Wolf and Fury 2H. tools/audit/fairness/explosives.py fails on requests with `"consumables": null` beside `consumes` (all of these); I used a scratch copy with `if p.get(k) is not None`. The helper needs that one-line fix.

## Ranking (published, 001cdfc3c)
Top over bottom 1.53x (Feral 1045.0 / Smite 682.0). The order is in orchestration/fairness_report.md §1. Moves against the dcd34ff sweep are the step 2 re-tunes: Subtlety +4.1%, BM +4.4% (Summon Hawk), SF Daggers +2.2%, SF Swords +0.8%; everything else within 0.2%.

## Findings
- New: fairness-20261205-2 (high: the Enhancement list was not re-ranked, about +20 left, which would take first place; its phase0_specs row is pinned to the pre-tuning Imp GW talents; the Elemental and Shadow lists were not re-checked). fairness-20261205-3 (medium: the SFS Felstriker off hand skipped the gold line, -4.5 to -5.6).
- Updated: 20261203-3 (Subtlety resolved out of it; seven specs remain), 20261125-2 (re-measured), 20261125-1, 20261205-1, 20261124-2, 20261118-1, 20261125-3, 20261204-1.
- Results auditor: results-20261205-3 (Imp GW identical to Level 60) is consistent with the talent strings here. Not filed again.

## Open items for the next pass
- After the Enhancement re-rank, check that the enh row's talents match the report build and re-measure the ranking at the top (Enhancement against Feral and Sub Holy Ret).
- Take a full 5k sweep and a new baseline once CPUs are free. The baseline stays dcd34ff; this pass used the published race tables instead.
