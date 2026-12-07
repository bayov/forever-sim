# Gear re-rank: Druid (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs: balance, feral, druid_restoration, druid_bear_balanced,
druid_bear_max_survival, druid_bear_max_threat. Phase 0, item pool, scored shortlist, full search with 2 paired SE
swaps, 20000-iteration confirms, set search and enchants. Branch `claude/gear-rerank-druid-1206`.

## Commands and shas

- Full runs: `ALLOW_UNLISTED=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` on master c474660 merged (the enchant phase
  cap fix; the first Balance run on 4d78e5e picked Power of the Scourge and stopped on unlisted enchants).
  `ALLOW_UNLISTED=1` because pool phase 0 items and enchants are fair under the new rules; `phase0_check.py` lists
  what is unlisted.
- Ring re-rank after the Watchers ruling (master 7b1165f5): `RANK_ONLY=1 SLOTS=finger` on Balance and the three bears.
- Weapon re-rank after the class_of fix (master bbac49e21, merged as 0fa2e1291): `RANK_ONLY=1 SLOTS=mainhand,offhand`
  on Feral and the three bears.
- Resto: full run on 0fa2e1291 (after both rulings and the class_of fix).
- Recall: `SHORTLIST_CHECK=1 SPEC=<spec>`, no `REQUIRE` (no open auditor item names a druid pick).

## Pool and guide changes

- `guides/druid.json`: "Atalai Spaulders" is **Atal'ai Spaulders 10783** (the guide drops the apostrophe; its
  Wowhead link is 10783). Sunken Temple Balcony Minibosses, phase 0 in the pool, any suffix. A guide spelling, not a
  pool gap. The three entries now carry the id; `unresolved.json` has no druid entry left.
- `phase0_content.json` includes (pool regenerated, +7 items):
  - 744 Thunderbrew's Boot Flask, 1713 Ankh of Life: Resto guide alts with use effects, below the ilvl 50 floor;
  - 17774 Mark of the Chosen: bear guide's first trinket;
  - 226804 Feralheart Armor: the Feralheart set's (1667) bear chest, missed by the hand check, seen in game;
  - 249396 Mystic Mushroom (Resto idol), 249441 Talons of Wrath (Balance idol), 274615 Heart of the Primeval
    (Balance trinket).
- `phase0_specs.json`: balance `shortlistN` 25 (Feralheart Wraps, the current wrist pick, needed N >= 25 by score).

## Per spec

| spec | recall picks (by score at N >=) | above a pick | shortlist options | full run | capped totals, final |
|---|---|---|---|---|---|
| Balance | 17/17 (25, Feralheart Wraps) | 0/0 | 556 (N 25) | 12m13 | spell hit 8.0% (below 16%) |
| Feral | 16/16 (5) | 0/0 | 453 (N 20) | 47m01 | hit 5.0% (below 8%) |
| Bear Balanced | 16/16 (5) | 1/1 | 542 | 28m48 | hit 7.0%, Defense 306 |
| Bear Max survival | 16/16 (9) | 3/3 | 540 | 19m13 | hit 2.0%, Defense 321 |
| Bear Max threat | 16/16 (3) | 0/0 | 499 | 23m52 | hit 8.5% (above 8%), Defense 306 |
| Resto | 15/15 (39) | 0/0 | 758 (N 45, built 42 s) | 9h58m (restarted once: the container was reclaimed mid-run) | no cap (healer) |

Ring re-ranks took 22 to 160 s each, weapon re-ranks 108 to 128 s per bear and 268 s for Feral.
Recall check times: Balance 32 s, Feral 96 s, bears about 100 s each, Resto 932 s. Resto's first check: 15/15 plus
Medallion of the Dawn 22659, which is not in the pool (excluded).

Recall again after the class_of fix (druid specs had got weapon values): Balance 17/17 (6), Feral 16/16 (3), Bear
Balanced 16/16 (2), Max survival 16/16 (3), Max threat 16/16 (2), above a pick 0/0 everywhere. Balance's
mainhand/offhand shortlists were the same; Feral's and the bears' main hand shortlists changed a lot, so their weapon
slots were re-ranked: no pick and no score changed.

## Slot changes

List value is the list's own score (DPS for Balance and Feral, the tank score for the bears). Before is the list on
4d78e5e (made on an older sim).

| spec | list before -> after |
|---|---|
| Balance | 855.38 -> 875.67 (888.48 before the Ironfeather ruling) |
| Feral | 1053.06 -> 1064.60 |
| Bear Balanced | 4058.83 -> 4048.84 |
| Bear Max survival | 2038.66 -> 2628.11 |
| Bear Max threat | 5658.79 -> 5290.14 |
| Resto | 151.70 -> 146.81 (old list wore Medallion of the Dawn, a Watchers signet and Don Mauricio's Band, all now out) |

The bear lists before were scored on an older sim and wore The Watchers' signets. On the current sim at 30000
iterations, old set -> new set: Balanced 3817.8 (3.8) -> 4009.7 (3.8), Max survival 2052.5 (6.4) -> 2575.4 (6.6),
Max threat 5292.5 (2.4) -> 5263.5 (2.6) (both with the old rings on; Max threat loses only by the ring ruling).

### Balance

| slot | old | new |
|---|---|---|
| wrist | Feralheart Wraps (226775) | Dryad's Wrist Bindings (19595) |
| legs | Ironfeather Leggings (252486) | Adventurer's Legguards of Magic (10262) |
| waist | Adventurer's Belt of Magic (10259) | Feralheart Sash (226772) |
| finger | Channeler's Ring (272406), Songstone of Ironforge (12543) | Rune Band of Wizardry (22339), Channeler's Ring (272406) |
| mainhand | Grove Subjugator's Blade (287034) | Sageclaw (20070) |
| offhand | Spirit of Aquementas (11904) | Therazane's Touch (19315) |
| ranged | Idol of the Moon (23197) | Swarming Idol (272430) |

### Feral

| slot | old | new |
|---|---|---|
| back | Howler's Furs (272414) | Cape of the Black Baron (13340) |
| wrist | Adventurer's Bracers of the Tiger (10256) | Forest Stalker's Bracers (19587) |
| hands | Timbermaw Brawlers (19049) | Theramore Gloves (271948) |
| finger | Protector's Band (19514), Cutthroat's Signet (272408) | Don Julio's Band (19325), Protector's Band (19514) |
| trinket | Darkmoon Card: Maelstrom (19289), Blackhand's Breadth (13965) | Chained Essence of Eranikus (10455), Heart of Wyrmthalak (22321) |
| mainhand | Crystal Spiked Maul (20696) | The Unstoppable Force (19323) |

### Bear Balanced

| slot | old | new |
|---|---|---|
| head | Defias Enforcer's Mask (287019) | Mask of the Unforgiven (13404) |
| neck | Horn of Ve'han (275736) | Amulet of the Darkmoon (19491) |
| shoulder | Truestrike Shoulders (12927) | Highlander's Leather Shoulders (20059) |
| hands | Devilsaur Gauntlets (15063) | Theramore Gloves (271948) |
| legs | Devilsaur Leggings (15062) | Sentinel's Leather Pants (22749) |
| finger | Watcher's Signet of Vigilance (275980), Tracker's Signet of Vigilance (275975) | Don Julio's Band (19325), Cutthroat's Signet (272408) |
| mainhand | Hammer of Thundering Hooves (280018) | The Unstoppable Force (19323) |
| ranged | Idol of the Ursine Twins (279251) | Enraged Idol (272428) |
| mainhand enchant | Enchant 2H Weapon - Strength | Enchant Weapon - Recovery |

### Bear Max survival

| slot | old | new |
|---|---|---|
| head | Feralheart Faceguard (226801) | Outlaw's Collar (279253) |
| shoulder | Feralheart Pauldrons (226798) | Darkspear Pauldrons (272105) |
| chest | Dawn Armor (252483) | Feralheart Armor (226804) |
| wrist | Feralheart Wristguards (226796) | Blackmist Armguards (12966) |
| waist | Feralheart Waistguard (226797) | Shifter's Belt (272396) |
| legs | Feralheart Legguards (226799) | Outrider's Leather Pants (22740) |
| finger | Watcher's Signet of Vigilance (275980), Tracker's Signet of Vigilance (275975) | Myrmidon's Signet (2246), Cutthroat's Signet (272408) |
| trinket | Chained Essence of Eranikus (10455), Darkmoon Card: Heroism (19287) | Chained Essence of Eranikus (10455), Adaptive Combat Assistant (272437) |
| mainhand | Unyielding Maul (18531) | The Unstoppable Force (19323) |
| ranged | Idol of the Ursine Twins (279251) | Idol of Brutality (23198) |
| hands enchant | Enchant Gloves - Greater Agility | Enchant Gloves - Superior Strength |
| mainhand enchant | Enchant 2H Weapon - Agility | Enchant Weapon - Recovery |

### Bear Max threat

| slot | old | new |
|---|---|---|
| head | Defias Enforcer's Mask (287019) | Mask of the Unforgiven (13404) |
| chest | Dawn Armor (252483) | Timbermaw Tunic (252484) |
| wrist | Blackmist Armguards (12966) | Forest Stalker's Bracers (19587) |
| finger | Watcher's Signet of Vigilance (275980), Tracker's Signet of Vigilance (275975) | Don Julio's Band (19325), Protector's Band (19514) |
| mainhand | Hammer of Thundering Hooves (280018) | The Unstoppable Force (19323) |
| mainhand enchant | Enchant 2H Weapon - Strength | Enchant Weapon - Recovery |

### Resto

ui/restoration_druid/bis/level60_phase0_druid_restoration.bis.json: list 151.7 -> 146.81

| slot | old | new |
|---|---|---|
| neck | Medallion of the Dawn (22659) | Orb of the Darkmoon (19426) |
| back | Cloak of the Cosmos (18389) | Drape of Recovery (272413) |
| chest | Feralheart Vest (226776) | Feralheart Embrace (226783) |
| wrist | Feralheart Wraps (226775) | Feralheart Bindings (226782) |
| waist | Belt of the Archmage (18405) | Elderwild Waistcord (279252) |
| finger | Watcher's Signet of Brilliance (275977), Don Mauricio's Band of Domination (22433) | Blessed Band of Light (272407), Rune Band of Wizardry (22339) |
| mainhand | Hammer of Divine Might (22333) | Staff of Metanoia (22394) |
| head enchant | Lesser Arcanum of Voracity | Arcanum of Focus |
| back enchant | Enchant Cloak - Fire Resistance | Enchant Cloak - Minor Resistance |
| chest enchant | Mystic Rugged Armor Kit | Thick Armor Kit |
| mainhand enchant | Enchant Weapon - Mighty Spirit | Enchant 2H Weapon - Spellblasting |

## Requests and faction copies

| request | list | request | note |
|---|---|---|---|
| `druid__balance` (verify 20000, seed 1) | 875.7 | 855.98 ± 0.29 | standing offset (was 18.6 before) |
| `druid__feral-cat` | 1064.6 | 1053.39 ± 0.24 | standing offset (was 12.7 before) |
| `tankbench druid_bear_balanced` | 4048.84 | matches the list at 1000 iterations | |
| `tankbench druid_bear_max_survival` | 2628.11 | matches | |
| `tankbench druid_bear_max_threat` | 5290.14 | matches | |
| `healbench druid_restoration` and `_raid` | 146.81 | 145.8 (0.5) at 1000 iterations, tank and raid roles, 7 bosses | within noise (1.5% of 132 is 2.0); `phase0_check.py` finds both wear the gear set |

Only `equipment` was replaced in the requests (Feral's rotation is hand-edited). The duty-ff and wrath variants of
Balance and Feral wear the same sets.

Faction copies (`RACE=Horde`):
- Balance Horde 866.80 (878.81 before the Ironfeather ruling): Mindfang 20214 for Sageclaw. Requests `races/druid__{balance,balance-wrath}.{Tauren,SkyborneWindshaper}.json`.
- Feral Horde 1049.53: shoulder 272105, hands 272099, ring 19510. `races/druid__feral-cat.Tauren.json`.
- Bear Balanced Horde 3882.81: Darkspear Pauldrons 272105, Raider Gloves 272099, Outrider's Leather Pants 22740.
- Resto is Horde already (SkyborneWindshaper); no Alliance copy exists or was asked for.

`race_gear.py --write` warned that `druid__balance.SkyborneWindshaper.json`'s rotation was simmed on the preset gear;
not re-checked with rotopt.

## Rulings and fixes, how each landed

- Enchant phase cap (master c474660): every list is from runs after it.
- Pool: all-resistance suffix items kept (9f0a6c9): no druid guide item was missing for that reason.
- The Watchers' signets excluded (7b1165f5): the three bears and Balance wore them; their finger slots were re-ranked
  (Bear Balanced Don Julio's Band + Cutthroat's Signet, Max survival Myrmidon's Signet + Cutthroat's Signet, Max
  threat Don Julio's Band + Protector's Band, Balance Rune Band of Wizardry + Channeler's Ring; Balance 890.4 ->
  888.5). Bear Balanced's idol was re-ranked after: Enraged Idol stays (30000 iterations: 4009.7 (3.8) against
  Idol of Brutality 4006.0 (4.0); the auditor's 17.7 was noise). Resto wore Watcher's Signet of Brilliance: its full run came after the ruling and picks Blessed Band of Light and Rune Band of Wizardry.
- Skipped avail (The Blackrock Slicer 13285, Don Mauricio's Band 22433): only Resto wore one (22433). Resto's full run (after the ruling, `-gear-no-pick 13285,22433`) dropped it.
- Ironfeather Leggings 252486 skipped (user, 2026-12-06, on master when I merged it last): Balance and its Horde
  copy wore them. Legs re-ranked (`RANK_ONLY=1 SLOTS=legs`, Horde with `RACE=RaceTauren FROM/OUT` the Horde list):
  Adventurer's Legguards of Magic 10262 in both, Balance 888.48 -> 875.67, Horde 878.81 -> 866.80. Requests, Horde
  gear set (`GEAR_ONLY`) and race copies (`race_gear.py --write`) redone. Resto had dropped them in its full run.
- class_of (bbac49e21): see recall above; weapon slots re-ranked, nothing changed.
- Off-hand search bug (master 3fd14b2d0): `grep 'offhand: .* takes the place'` over every druid log hits twice, neither
  suspect. Balance: Sageclaw (one-hander) for Ironbark Staff with Therazane's Touch into the empty off hand, both in
  the written gear set. Resto: Staff of Metanoia for Hand of Edward the Odd empties the off hand (Obsidian Bauble out),
  no off-hand challenger in that round; the gear set has no off hand. No re-rank needed.
- Per-spec pins (1bd0f4c2, a4f31bca1): no druid run started on those commits and no druid list or log has Brain
  Hacker; nothing to redo.
- `phase0_check.py` at the end: no druid pick is excluded or skipped and every druid request wears its set. One flag remains: Resto's list 146.81 is 3.7% under the Healing bench pack's 152.51, a stale pack made on the old gear (re-sim not in this round's brief).

## Guide items that missed

Classified with a scratch script over `bis_guides.json` and the shortlists:
- Other faction, profession crafts the spec can't wear without the profession, class-restricted (Hunter trinket,
  Glimmering Mithril Insignia), polearms (druids can't use them), phase > 0, excluded by the user.
- Below the ilvl 50 floor and not added (weak low-level gear): 873, 943 Warden Staff, 9533, 9534, 12470, 13089,
  17721, 19590, 19597, 20099, 20117, 20429, 20439, 252523, 252533, 252538, 286428.
- SoD-range ids not in the pool: 219345 Infernal Lasso, 220606 Idol of the Dream, 235044 Goo-Covered Demonic
  Gauntlet. In Forever's client data but no source and never seen in game: doubtful, left out.
- 237818, 237820, 237822 (ilvl 78 pants) are not in Forever's client data: guide error.
- Grovekeeper 273884, 273892, 273893 are phase 1.
- Added items reach the shortlists: Heart of the Primeval, Talons of Wrath (Balance), Mark of the Chosen, Feralheart
  Armor (bears; Feralheart Armor is Max survival's chest). Resto: Ankh of Life and Heart of the Primeval reach the shortlist; Thunderbrew's Boot Flask is Alliance only (Resto is Horde); Mystic Mushroom is an Enchanting craft that binds on pickup.

## Open

- Request offsets: Balance request 856.0 against list 875.7, Feral 1053.4 against 1064.6, both beyond noise. The
  offset was there before (18.6 and 12.7); it comes from the request's setup (uses counted on 90 s in the list).
- Arathi Basin rewards are new picks and AB in Forever is unconfirmed (doubtful): Sageclaw 20070, Therazane's Touch
  19315, Dryad's Wrist Bindings 19595, The Unstoppable Force 19323, Don Julio's Band 19325, Forest Stalker's Bracers
  19587, Highlander's Leather Shoulders 20059 (now listed doubtful on master).
- Enchant Weapon - Recovery (1248760) is new on all three bear main hands.
- The Healing bench pack (`tools/dps_report/raw/bench/heal.tgz`) still holds Resto on its old gear (152.51); it needs a re-sim of the preset, outside this brief.
- Resto's full run took 10 hours on four cores; a container reclaim killed the first one, so long healer runs need a live waiter.
