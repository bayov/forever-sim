# Mechanics pass 122 (2026-12-05, master fb177b9)

Range bebbff3ab..fb177b9. Client 1.60.1.71139 (unchanged per the gate). Dev notes thread t/2360696: still 8 posts, newest 2026-11-04.
Hotfix thread t/2403040: newest post 18 (Dec 3 notes), unchanged. New Blizzard information: blue post t/2438971 "Class Tuning Incoming – December 4, 7" (Kaivax, 2026-12-04 19:36Z, edited 21:11Z); t/2437911 (raids open Dec 9, no mechanics). The daily update landed nothing since bebbff3ab (no TASKS.md or ledger commit).

## Commits

| Commit | Change | Verdict |
|---|---|---|
| 9855e5fac | Preparation resets Shank | Holds (Dec 3 hotfix, tier 1); resolved mechanics-20261204-2 |
| 9855e5fac | Libram of Law x1.04 on Judgement of Command (Forever) | Holds: applied to the judge spell config in soc.go, Nov 25 hotfix |
| 9855e5fac | Item swaps: ranged speed skips melee-only haste enchants | Holds, mirrors applyEquipment |
| 9855e5fac | Might of Shahram skips StunImmune targets (Forever) | Holds, as consumes.go explosives (EV-0088) |
| 9855e5fac | Weakening Disease: -92 AP under Forever | Holds (70938) |
| 9855e5fac | Spell category 30 (60 s) for Robe, gems, Demonic Rune, Healthstones | Gems / robe / rune right; Healthstones have no category recovery in 71139, so they shouldn't start it: mechanics-20261205-2 (low) |
| 9855e5fac | Oath of Light 60 min; Mana Well as EnergizeMP5 | Nov 25 hotfix; aura 24 periodic energize, holds |
| 9855e5fac | Riptide 150 / 180 / 230 | Matches 71139 SpellPower 304804 / 310863 / 310864 |
| 9855e5fac | ForeverRaidInstance comment cites Attributes_6 0x800 | Matches 71139 |

## Blizzard: Class Tuning Incoming – December 4, 7 (tier 1)

Shared: Hunter's Mark max rank 143 -> 90, Trueshot Aura 100 -> 90, lower ranks in proportion; the sim has 143 (debuffs.go:1279) and 100 (buffs.go:1857). Class: hunter (Arcane Shot -30%, Lone Wolf 15%, Volley 30 s, Strider Kick shared cooldown, Summon Hawk -25%), paladin (Fury -18%, Righteous Fury 80%, Oath +50%, Holy Shock +20%), priest (Shadow Weaving 3%, Improved Mind Flay 18/25%), rogue (many damage buffs, Mutilate, Aggression, Hemorrhage, Boot Knife, Death Mark), shaman (Call of Thunder, Lightning Mastery, Maelstrom Weapon), druid (tank only). Filed as mechanics-20261205-1 (high); live in two waves (Dec 4, Dec 7), the post doesn't say which change is which, confirmation comes in the hotfixes post.

## Findings

- New: mechanics-20261205-1 (high), mechanics-20261205-2 (low).
- Still open: mechanics-20261204-1, -20261127-1, -20261124-1, -20261118-2, -20261104-1.
- Already moved to Resolved by 9855e5fac's author: -20261123-1, -20261113-2, -20261126-1/-3/-4, -20261204-2 and the item swap one.
