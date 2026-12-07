# Gear re-rank: Warlock (2026-12-06)

Brief: `briefs/gear_rerank_group_1206.md`. Specs `affliction`, `demonology`, `destruction`. All three lists re-ranked on
the scored shortlist at master c474660 (the enchant phase cap fix; an earlier run at 4d78e5e offered ZG, AQ and Naxx
enchants and was thrown away), then the finger lists again after master 7b1165f put the Watchers' signets out of Phase 0.

## Runs

| Spec | Commands | Shortlist | Full run | Rings again |
|---|---|---|---|---|
| Affliction | `SHORTLIST_CHECK=1 SPEC=affliction`, `SPEC=affliction`, `RANK_ONLY=1 SLOTS=finger SPEC=affliction` | 454 items, 18 s | 1062 s, 6311 sims | 252 s |
| Demonology | same with `SPEC=demonology` | 486 items, 24 s | 1575 s, 8882 sims | 299 s |
| Destruction | same with `SPEC=destruction` | 484 items, 27 s | 1598 s, 8069 sims | 312 s |

All `tools/rotopt/bis_phase0.sh`. The old screen took about 1000 to 1250 s a spec on the same container (the aborted run).

**Recall** (shortlist check on the old lists, n = 20): picks 17 of 17 for every spec (needed n 8, 3 and 4: the wrist picks
Tearfall, Elegant and High Councillor's Bracers). Open gear auditor items for Warlock: none (`REQUIRE` empty). Destruction's
one item above a pick: 1 of 1. No `shortlistN` change.

**Capped stats of the final sets** (scorer.md): spell hit 6.0% Affliction, 11.0% Demonology, 12.0% Destruction, all below
the 16% cap, so the below-cap weights decide. No melee hit or Defense.

## Guide items

`tools/rotopt/bis_guides.json` lists 281, 323 and 309 items. In the shortlists: 225, 258 and 249. The rest:

- Later phase (1 or 3): Demonheart pieces, Robes of Fiery Devastation, Gloves of Spell Mastery, Robes of Servitude, Abyss
  Shard, Soul Harvester, Deathmist Wraps, Sageblade.
- Hard filters: Alliance only (Songstone of Ironforge, Stormpike Sage's Cloak; the Alliance copies rank Songstone), Hunter
  only (Royal Seal of Eldre'Thalas), maces (Hand of Edward the Odd, Scepter of the Unholy), Enchanting to make (Brilliant
  Wand, Frozen Heart of the Mountain, Truesilver Conduit).
- In the pool's `excluded` list (Armaments of Battle rewards, Scourge Invasion and the like: 23125, 272548 to 272805).
- Not in the pool at all, below level 60's floor (leveling gear in the guides, required level 18 to 44: 4545, 5249, 6440,
  7001, 7685, 7888, 9448, 9470, 10002 to 10044, 10770, 11469, 11860, 15108, 19597, 20099, 274615).
- 237820 is a second database item named Outrider's Silk Leggings that the guide name resolved to. The real one, 22747,
  is in the pool and is Destruction's pick.
- **Pool bug, fixed (master 9f0a6c9):** Dragonskin Cowl (22225, Gyth) is in `item_pool.json` at Phase 0 but every one of
  its random suffixes is a resistance, so `usefulSuffix` dropped every roll and it never reached the search
  (`tools/rotopt/gear.go`). It now stays in with its first roll. A head re-rank with it in: 23rd for Affliction (15.5
  behind), 24th for Demonology (16.7), 22nd for Destruction (18.1). No pick moves.

## Gear changes

List DPS is the list's own measure (uses on a 90 s fight). The old lists held the Watchers' signets, now out of Phase 0.

### Affliction: list 946.8 -> 960.32

| Slot | Old | New | Enchant |
|---|---|---|---|
| wrist | Tearfall Bracers of Shadow Wrath (13409) | Dryad's Wrist Bindings (19595) | same |
| feet | Master's Boots of Shadow Wrath (10247) | Eternal Boots of Shadow Wrath (14329) | same |
| finger 1 | Watcher's Signet of Brilliance (275977) | Don Mauricio's Band of Domination (22433) | same |
| main hand | Blade of the New Moon (18372) | Mindfang (20214) | same |
| off hand | Eternal Rod of Shadow Wrath (15989) | Tome of Shadow Force (19309) | same |
| ranged | Lunar Wand of Shadow Wrath (15283) | Skul's Ghastly Touch (13396) | same |

### Demonology: list 909.25 -> 931.19

| Slot | Old | New | Enchant |
|---|---|---|---|
| head | Eternal Crown of Shadow Wrath (14332) | Spellweaver's Turban (22267) | same |
| neck | Orb of the Darkmoon (19426) | Nacreous Shell Necklace (22403) | same |
| wrist | Elegant Bracers of Shadow Wrath (10213) | Dryad's Wrist Bindings (19595) | same |
| hands | Deathmist Wraps (226911) | Felcloth Gloves (18407) | same |
| legs | Eternal Sarong of Shadow Wrath (14334) | Leggings of Torment (22342) | same |
| feet | Master's Boots of Shadow Wrath (10247) | Eternal Boots of Shadow Wrath (14329) | same |
| finger 1 | Watcher's Signet of Brilliance (275977) | Channeler's Ring (272406) | same |
| finger 2 | Channeler's Ring (272406) | Rune Band of Wizardry (22339) | same |
| trinket 2 | Chained Essence of Eranikus (10455) | Weakness Analyzer (272438) | same |
| main hand | Blade of the New Moon (18372) | Mindfang (20214) | same |
| off hand | Eternal Rod of Shadow Wrath (15989) | Tome of Shadow Force (19309) | same |
| ranged | Lunar Wand of Shadow Wrath (15283) | Skul's Ghastly Touch (13396) | same |

### Destruction: list 877.79 -> 904.72

| Slot | Old | New | Enchant |
|---|---|---|---|
| neck | Orb of the Darkmoon (19426) | Nacreous Shell Necklace (22403) | same |
| wrist | High Councillor's Bracers of Magic (10136) | Dryad's Wrist Bindings (19595) | same |
| legs | Eternal Sarong of Magic (14334) | Outrider's Silk Leggings (22747) | same |
| finger 1 | Watcher's Signet of Brilliance (275977) | Channeler's Ring (272406) | same |
| finger 2 | Channeler's Ring (272406) | Rune Band of Wizardry (22339) | same |
| main hand | Grove Subjugator's Blade (287034) | Mindfang (20214) | same |
| off hand | Spirit of Aquementas (11904) | Therazane's Touch (19315) | same |
| ranged | Lunar Wand of Magic (15283) | Bonecreeper Stylus (13938) | same |

**Alliance copies** (`RACE=RaceHuman RANK_ONLY=1 SLOTS=finger,mainhand,offhand`, plus legs for Destruction, then
`GEAR_ONLY` to `<gearOut>_alliance.gear.json`): Sageclaw for Mindfang everywhere; Affliction Songstone of Ironforge for
Eye of Orgrimmar (956.29); Destruction Sentinel's Silk Leggings for Outrider's Silk Leggings (905.22); Demonology the
weapon only (927.37). Demonology and Destruction have Alliance copies for the first time (Mindfang, the Defilers' dagger,
is Horde in the pool). Sageclaw and the Alliance Ironbark Staff were missing from `phase0_content.json` at first; master
had already added them.

## Requests

The 13 requests' equipment equalled their old sets (the Shadow Bolt build's Revelation main hand aside), so the item lines
were swapped in place, keeping Revelation on Shadow Bolt. `race_gear.py --write` on the five base builds: the Human and
Gnome rows of every build now wear their spec's Alliance copy (new files for Demonology, Destruction and Destruction Fire
Human). The Shadow Bolt Human and Gnome files had Mighty Intellect put on Sageclaw by race_gear; set back to Revelation by
hand, as before. race_gear warns that the Gnome rows' rotations were paired on the preset's gear ("check it with rotopt"):
not re-checked here.

wowsimcli, 20000 iterations, seed 1, 180 ± 20 s (`verify.py`):

| Request | Old verify | New | List plain 180 s |
|---|---|---|---|
| warlock__affliction | 930.1 | 949.04 (0.17) | 949.2 (0.2) |
| warlock__affliction_shadow_bolt | 814.8 | 835.52 (0.38) | — |
| warlock__demonology | 891.5 | 922.06 (0.35) | 922.8 (0.5) |
| warlock__destruction | 867.5 | 897.56 (0.35) | 898.0 (0.5) |
| warlock__destruction_fire | 823.6 | 857.10 (0.23) | — |

The duty variants wear the same sets. `tools/audit/gear/phase0_check.py`: no Warlock finding.

## Follow-up: Don Mauricio's Band skipped (2026-12-06)

The user ruled Don Mauricio's Band of Domination (22433) "skipped" for now (master 722b3c4). Affliction's finger slot was
ranked again (`RANK_ONLY=1 SLOTS=finger SPEC=affliction`, 233 s), then the Alliance copy (73 s):

| Set | Old rings | New rings | List DPS |
|---|---|---|---|
| Affliction | Don Mauricio's Band of Domination, Eye of Orgrimmar | Eye of Orgrimmar, Maiden's Circle | 960.32 -> 958.81 |
| Affliction Alliance | Don Mauricio's Band of Domination, Songstone of Ironforge | Songstone of Ironforge, Maiden's Circle | 956.29 -> 955.04 |

The four Affliction requests take the new rings (the Shadow Bolt build keeps Revelation; race_gear put Mighty Intellect on
its Human and Gnome rows again, set back by hand). warlock__affliction 949.04 -> 947.46 (0.17) against the list's plain
947.7 (0.2); Shadow Bolt 835.52 -> 835.25 (0.38). `phase0_check.py`: no Warlock line.

## Follow-up: skips are for the user's character only (2026-12-07)

The user ruled that "skipped" items count as available in the report (master 8158e18: only the character spec honours
skips). Affliction's finger slot ranked again (`RANK_ONLY=1 SLOTS=finger`, 320 s): Don Mauricio's Band of Domination is back
for Maiden's Circle, list 958.81 -> 960.32 (plain 180 s 949.2); Alliance copy 955.04 -> 956.29. The four Affliction requests
and their Human and Gnome rows follow (Shadow Bolt keeps Revelation, set by hand again). warlock__affliction 947.46 ->
949.04 (0.17), Shadow Bolt 835.25 -> 835.52 (0.38). `phase0_check.py`: no Warlock line.

## Open

- Picks now lean on doubtful sources: Mindfang and Sageclaw (Arathi Basin in Forever unconfirmed), Tome of Shadow Force and
  Therazane's Touch (AV queue unconfirmed), Rugged Mantle of the Timbermaw, Fel Cape.
- The Gnome race rotations were tuned on the preset's gear (race_gear's warning).
- The meta `published` and `verify` fields are unchanged; the parent re-sims.

