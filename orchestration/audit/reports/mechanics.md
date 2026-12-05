# Mechanics pass 125 (2026-12-05, master 001cdfc3c, client 1.60.1.71309)

Why due: forced, after the class tuning round for Blizzard's "Class Tuning Incoming – December 4, 7" (t/2438971).
Pass 124 audited dcd34ff4c; no `sim/**/*.go` or mksettings change since (c871ce50b..HEAD touches only test goldens,
report data, presets and APLs). One new finding; mechanics-20261205-1 and -3 confirmed fixed.

## Get current

| Source | Newest | New? |
|---|---|---|
| Client (wago.py latest --probe 300) | 1.60.1.71309 | no |
| Dev notes t/2360696 | 8 posts in JSON, last 2026-11-04 19:35Z; post 1 edited 2026-11-03 03:20Z | no |
| Hotfixes t/2403040 | post 19, 2026-12-05 02:13Z (December 4, hunter wave) | no; Dec 7 wave not yet posted |
| Blue post t/2438971 | post 1 edited 2026-12-04 21:11Z; Kaivax reply #537 21:13Z "Fixed the typo there. One of those changes is to Garrote." | text re-read, already in the sim |
| Blue tracker | Kaivax 2026-12-05 02:13Z (hotfix post) | no |

## Resolved findings re-checked

| Finding | Check | Verdict |
|---|---|---|
| mechanics-20261205-1 | Hunter's Mark 16/37/62/90 (debuffs.go:321, :1282), Trueshot Aura 18/32/45/68/90 (buffs.go:1859-1862); rogue (Eviscerate 1.11, Deadly 1.35, Instant 1.20, Garrote / Rupture 1.18, Mutilate 1.0 and x1.5 poisoned, Aggression 10/20/30, Hemorrhage 1.45 / 2.10 and 1.40, Boot Knife -10, Death Mark cap x1.5), priest (Shadow Weaving 0.03, Improved Mind Flay 0.18/0.25), paladin (Fury x0.82, Righteous Fury 1.8, Improved RF 4%, shield share 1.0, Holy Shock heal x1.2, Oath of Light x1.5), shaman (Call of Thunder cost x0.5, Lightning Mastery 2 min, Maelstrom), bear (Natural Reaction 2%, Thick Hide 1/2/3, Lacerate 20%, threat 1.2 / 1.5 / 2.3 / 2.1) against the post text | fixed; Maelstrom's damage reading is open as -4 |
| mechanics-20261205-3 | 71309 SpellEffect: 1301721 Bloodrage -30 s; 1301488 Arcane Power -60 s, Combustion +1 charge, op 12 +5 on Fingers of Frost 400647 effect 1 (15 -> 20%); 1301711 Lightning Mastery -30 s; 1301012 traps -3 s | fixed |

## New finding

mechanics-20261205-4 (high, user ruling): Maelstrom Weapon's "increases damage done by Lightning Bolt per stack of
Maelstrom by 3/6/9/12/15%" is simmed as 3% x rank a stack (15% a stack at 5/5, +75% on a five-stack bolt). Read as
3% a stack (the list as a 1-5 stack table), Enhancement loses 41 DPS:

| Request (20k, seed 1) | Sim reading | 3% a stack | Δ |
|---|---|---|---|
| shaman__enhancement-level60 | 1037.8 | 996.2 | -4.0% |
| shaman__enhancement-imp-gw | 1037.8 | 996.2 | -4.0% |
| shaman__enhancement-water-shield | 977.3 | 936.1 | -4.2% |
| shaman__enhancement-mana-tide | 933.6 | 892.1 | -4.5% |

The Dec 7 hotfix post, a client bake or an Enhancement log after Dec 7 settles it.

## Notes

- The Dec 7 wave (paladin, priest, rogue, shaman, druid) is simmed ahead of its live date; next pass reads the
  hotfix post that confirms it and checks its wording against each line, Maelstrom first.
- Bear Maul threat: the post says 1.2 "(was 1.75)", while the sim's Maul ThreatMultiplier was 1 before 6fe526031;
  left to the tank auditors (where the old 1.75 lived is theirs to trace).
