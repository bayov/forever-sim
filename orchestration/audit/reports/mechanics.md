# mechanics: pass 120, master 39c0f8df0 (2026-12-03)

## Get current
- Client: newest 1.60 build is still 1.60.1.71139 (`wago.py latest --probe 300`).
- Blizzard: dev notes t/2360696 unchanged (8 posts, Nov 4); hotfix thread t/2403040 unchanged (15 posts, Dec 1).
  Blue tracker since 02:38: Midnight posts and the WoW Forever Podcast episode 9 (video only, no mechanics).
- Daily update: PRs #137-#142 merged today (16:21-17:29), then 5f088bfe2 (Dec 1 hotfix rulings) and 27c0c658a
  (TASKS: Frostfire Bolt, Pyroblast, item bleeds still unchecked).

## Moved since 3154d8c4e
19 non-test sim files. Shared and class-claimed values triaged:

| Commit | Change | Verdict |
|---|---|---|
| 08ddfa19d / PR #142 | 15 health per Stamina above 20, players only | Matches the Dec 1 note: -100 + 5/Sta on top of 10/Sta gives 20 + 15*(Sta-20). Pets keep 10 (user ruling) |
| 08ddfa19d | Healing potions x1.25 | Push 114504 midpoints 160/320/520/800/1400 -> x1.25 match 858/929/1710/3928/13446 ranges; healthstones untouched (not named) |
| 08ddfa19d | Leveling food, drink, bandage x1.25 a tick, half up | Matches the note and push 114504 tick values |
| 5f088bfe2 | Outdoor leveling mobs x1.2 | MinBaseDamage only; DamageSpread is max/min - 1, so the max scales too. Raid targets untouched (correct) |
| 08ddfa19d, 5f088bfe2 | Fingers of Frost once per Blizzard wave; once per Cone of Cold cast | Wave roll uses the chill spell outside the target loop; the chill cast deals no result, so OnSpellHitDealt can't roll again. Cone of Cold de-dup by spell and time. Cone of Cold part is a user ruling |
| 3f1c2708d / PR #139 | Fengus' Ferocity +115 SpellPower under Forever | Matches 71139 22817 (115). Resolves mechanics-20261126-2 |
| 3ad9ef6b0 / PR #140 | Blackhand's Breadth mark Physical, no defense type, always lands | Matches push 114402 and the Nov 25 note. Resolves mechanics-20261125-2 |
| 2b398b601 / PR #138 | Grimstitch 5P covers Death Mark | Matches 71037 SpellEffect 1326934. Resolves mechanics-20261120-2 |
| 23e7db886, c071d1819, 3ad9ef6b0 | Genesis on Hurricane/Tranquility, Chastise in Shadowform, Intensity on Incinerate, Chain Lightning spends Clearcasting | Class items with push citations; left to the class auditors |

## Conclusions
- No new findings. Three open findings resolved.
- Still open from the Dec 1 post: Frostfire Bolt, Pyroblast and item bleed lines (TASKS.md 27c0c658a).
