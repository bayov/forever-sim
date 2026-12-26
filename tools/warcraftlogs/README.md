# Warcraft Logs miner

Pulls public Warcraft Logs reports through the v2 API and answers the `notes.md` questions
that need many players' logs. These are proc cooldowns (Windfury Totem and Windfury Weapon,
items 4.11 and 4.12), proc rates (Maelstrom Weapon) and glancing blows by target. We built it
before WoW Forever's release and tested it on Season of Discovery logs (2026-10-13). The SoD
numbers only show that the tool works. They say nothing about Forever, so they never go into
`notes.md` or the sim.

## Setup

Make an API client at https://www.warcraftlogs.com/api/clients/ (any name, redirect URL
`http://localhost`, not public). Put its ID and secret in `~/.config/forever-sim/wcl.json`:

```json
{"client_id": "...", "client_secret": "..."}
```

Or set `WCL_CLIENT_ID` and `WCL_CLIENT_SECRET` in the environment, as a cloud session's
environment variables.

## Going easy on the API

Every client gets 3600 points an hour, except the key in the cloud environment (2026-12-13), which
gets 1000: the 90% stop below then comes at 900, so mine in small runs there. A report's fights, actors and abilities cost about 2
points, and one page of events (up to 10000) about 1. The tool spends as little as it can:

- Every response is cached in `~/.cache/forever-sim/wcl/`. Report data stays there forever,
  because a report doesn't change once uploaded. Rankings, zone lists and report listings
  are kept for a day. So we can rerun an analysis with other flags for free.
- We wait 1 sec between requests.
- Each run stops when it has spent `--budget` points (300 by default). It also stops when
  the hour has spent 90% of its points, so other runs still have room. A stopped run keeps
  what it fetched, and the next run picks up from the cache.
- A 429 (rate limited) answer stops the run. We never retry it.

Every command ends with a line like `[wcl] 29 requests, 47 from cache, 28.0 points spent this run`.

## Commands

All of them take `--site` first (the Warcraft Logs subdomain: `forever`, `sod`, `vanilla`,
`fresh`, `classic`). The default is `sod`.

```sh
W="python3 tools/warcraftlogs/wclcli.py"

# Zones, encounters and ranking partitions of a site.
$W --site sod zones

# Pick fights to read. From the rankings of a class and spec on some encounters:
$W sample -o sod_enh.json --class Shaman --spec Enhancement --encounter 201118 --per-encounter 15
# Or every player of a class in the newest public reports of a zone (finds trash and
# dungeon runs too, for when a game has no rankings yet):
$W sample -o forever_war.json --zone <ID> --reports 10 --class Warrior
# Or one player by hand (leave the fight empty for the whole report):
$W sample -o one.json --report DqwpC17Z328HjdQB:116:Kim
# --append adds to an existing sample file.
# --race keeps only players of a race (repeat for more), read off the racials they use; --race any
# tags every entry with its race and keeps them all. About 1 point a report.
$W --site forever sample -o undead.json --zone 3002 --reports 20 --class Warrior --race Undead

# Each player's race in some reports, and the racials that show it (wclrace.py).
$W --site forever races PqxzyfHmD3pNK4cW

# Every ability a player shows up with, by event type, to find a game's spell IDs.
$W abilities DqwpC17Z328HjdQB:116:Kim

# Gaps between procs. Two procs closer than a cooldown rule that cooldown out.
$W gaps sod_enh.json --ability 439440

# White swing outcomes on bosses (--targets all for every target), with 95% intervals.
$W glance sod_enh.json

# Procs per landed hit, per minute and as PPM.
$W procrate sod_enh.json --ability 408505 --triggers 1,17364,408507

# What each boss does to its main tank, and the healing the tank takes (docs/tank_sim.md).
# Sample boss fights first, from any spec's rankings: only the fights matter, not the player.
$W --site sod sample -o mc.json --zone 2012 --reports 60 --class Priest
$W --site sod tank mc.json --difficulty 3 --encounter 100664 --encounter 100670 -o mc_tank.json
# --swaps ENC adds a boss's tank swaps: every tank's stretches on him each kill and its health taking him
# back (one more query a kill, the boss's damage done with includeResources' hit points), and the main tank's
# healing in each state (heal_states: tanking or off the boss, bleeding or clean). --bleed ENC:SPELL names a DoT
# whose ticks make it bleeding (Gharalis: --bleed 3345:1263129).
```

# The raid side of the same boss fights (docs/healing_sim.md): damage on the non-tanks by
# ability, deaths, healers and healing. The same sample files, so the same fights.
$W raid mc.json --encounter 663 --encounter 664 -o mc_raid.json
```

The analysis commands take `--limit N` to read only the first N entries of a sample. That's
useful for a first look that costs little.

### Tank profiles

`tank` reads two things a fight past the report's own (about 3 points): the bosses' damage done
(asked for as enemies), and every event on the main tank, the player the bosses swung at most,
for its damage and healing taken. Checked on real reports 2026-11-02: the bosses' damage only
comes back with `hostilityType: Enemies` (none without), and the main tank's events have `heal`
events with `overheal` and `absorbed` events.

Everything is measured while the boss is on the main tank: stretches of his swings on it no more
than 6 s apart. Tank swaps, air phases and knockbacks fall outside them, so the rates are the main
tank's own. A boss ability's hit counts within 2 s of a stretch (`EDGE_MS`): the logs'
tanks swapped right after a bite or a bolt, and the stretches alone left out 87 of Gharalis's 534
ability hits on the main tanks and 50 of Anara's 140. Ticks and white swings keep the stretches. By encounter it prints:

- the fight length (kills' median and spread), the main tanks' classes, and their time on the boss
- the white swings on the main tank: a second, gaps, outcomes, the normal hit after mitigation and
  before it (`unmitigatedAmount`, which is before the crit or crushing multiplier), and each hit
  over its own kill's median, the boss's roll without the spread between raids' debuffs
- each boss ability on the tank, its ticks apart from its hits: a minute, outcomes, size, and its
  first use and gap between uses
- the tank's damage taken a second and its healing taken (effective, overheal, absorbs, heals a
  second, the tank's own share, the healers with 5% or more of it, the top heal spells), and the
  healing as an encounter file's healers, HPS each and cast time

`--encounter` and `--difficulty` (3 Normal, 4 Heroic, 5 Mythic: Season of Discovery's heat
levels) pick the fights before any query, and `--min-size` (default 10) drops bosses soloed by
characters of a later expansion. Kills only, unless `--wipes`. `-o` writes the numbers that
`tools/encounters/from_logs.py` turns into the encounter files.

Where the realms are (2026-11-02, Forever 2026-12-13):

- **WoW Forever:** `--site forever` (forever.warcraftlogs.com). Zones 3001 Onyxia's Lair, 3002 Hyjal Summit and
  3003 Barrow Deeps, the Phase 1 raids. Hyjal Summit's encounters are 3337 to 3349 (3337 Bandalar, 3338 Old
  Gloomlurker, 3339 Time-Lost Battalion, 3340 Sylvestris Dusksong, 3341 Anara Chillwind, 3342 Elder Minderel,
  3343 Tracker Stillwind, 3344 Ancient of Decay, 3345 Gharalis the Abyssal, 3346 Kathris the Haunted, 3347
  Council of Thorns, 3348 Nythus the Dreambound, 3349 The Wild King), 20 players at difficulty 3. Its first
  kills are from 2026-12-12. `tools/encounters/logs/forever_hyjal_*.json` keeps the samples and what `tank`
  and `raid` mined from them (the tank and healing benches' bosses, tools/encounters/README.md).
- **Season of Discovery:** `--site sod`. Encounter IDs are Classic's with 100 in front (100664
  Magmadar), Onyxia 151084. Molten Core and Blackwing Lair have Normal, Heroic and Mythic.
- **Classic Era and the Anniversary Hardcore realms** (Doomhowl, Soulseeker): `--site vanilla`,
  encounter IDs with 50 in front (50664 Magmadar, 51084 Onyxia). `sample --zone` with `--server`
  or `--exclude-server` tells them apart by the reporting guild's realm.
- **The Anniversary Normal and PvP realms** (Dreamscythe, Nightslayer, Thunderstrike,
  Spineshatter) weren't found: `fresh` serves the same reports as `classic` (the 2019 progression
  realms, now on later expansions, whose characters solo the old raids), and no realm listing or
  ranking shows them.
- Ranked reports from 2019 to 2024 are archived: their events need a paid account, and `tank` skips
  them. Newest reports by zone (`sample --zone`, with `--since` and `--until` for a phase) work.

The source order for tank and healing numbers (the user, 2026-11-02): WoW Forever's own logs
first (since its raids opened, 2026-12-09), then for a Classic boss Season of Discovery, then the
Anniversary realms (Vanilla, then TBC), then Classic Era, then private server cores (vmangos).

### Every tank, log against sim

`wcltanks.py` measures every tank of a boss kill (a player the bosses swung at 10 times or more and for 5% of their
swings) the same way from the logs and from the tank bench (docs/tank_sim.md), to compare the sim's tanks with real
ones. `measure` reads three things a tank (about 4 points): the bosses' damage done (tank_fight's query, so its cache
serves both), every event on the tank and every event of the tank; it writes, over the tank's stretches, the boss's
white swings by outcome, normal hits before and after mitigation, blocked amounts, the boss's abilities, damage taken a
tanking second by kind and school, absorbs, healing and deaths, and over the kill and while tanking its damage done,
casts a minute, aura uptimes, its debuffs on the boss and its combatantinfo. `avoid` is the cheap one: the white swings
on every tank of every boss kill with the raid's combatantinfo (one query a kill past the bosses' damage), for the
sheet's chances against the logs' (`tools/wclsim -tank-requests`). `debuffs` reads the raid's debuffs on the bosses
(one Debuffs table a kill). `sim` reads tankbench `-dump` into the same shape, and `compare` prints both by boss and
class, with the tank's own white swings on the boss (the logs' over the kill and while it tanks, where the boss can
parry; a glance counts as a hit on both sides, as Warcraft Logs' hitType 6 does) and a mark on a boss whose miss is
over twice the sims'. Listing a sample's kills reads only cached reports (`--fetch-meta` reads the rest).

`sheet` sets `avoid`'s swings beside the tank sheets of the same tanks simmed on their own gear (`tools/wclsim
-tank-requests`, then `tankbench -dump` on one boss; `--stats` takes the requests' stat layers, tools/dashstats'
JSON by request path, and `--debuffs` each kill's Insect Swarm uptime from `debuffs`). By boss it prints the
outcomes against the sheet, the miss at the kill's Insect Swarm (or Scorpid Sting) uptime, the dodge at the
combatantinfo's Agility, and flags a boss that misses over twice the expected or over 4 standard errors more
(dual wield or a debuff the sim lacks); those stay out of the class totals (`--keep-odd` keeps them). Then, swing by
swing, it rebuilds the tank's buffs from the aura events on it (measure's query when cached, else one Buffs query,
fetched only with `--fetch-auras`, about 2 points) and the combatantinfo at the pull: Agility from Elixir of the
Mongoose, Elixir of Greater Agility, Gift of the Wild and Kings as they come and go, block from Shield Block, Holy
Shield and Redoubt (its rank from the talents). Grace of Air leaves no aura on Forever, but the combatantinfo's
Agility shows whether it was up at the pull (85 above what the rest gives); the models hold it as at the pull, up
all kill or never. Each swing gets the boss's table cut where it fills (Classic's crit at the sheet's Defense, or
Forever's), and the sums of the swings' chances meet the observed outcomes by class, by buff state, by Defense and
block aura for crits, and for every aura on the tank (the up-minus-down excess). Held at the pull, the per-swing
model gives the snapshot's numbers exactly (the check of the method).

### Elite, trash and dungeon crit

`wcltrash.py` (its own script, like `wcltanks.py`) counts the white swings of raid trash, boss-fight adds and dungeon
mobs on players, by the NPC's level (the players' swings with includeResources carry each NPC's level and health),
its kind (boss, or elite or normal by health) and the player's Defense (tank bench sheets from `wclsim
-tank-requests`), against Classic's crit rule and the sim's Forever rule (docs/tank_sim.md, "Elites and dungeon
bosses"). `find` picks raid reports (`--reports-from` wcltanks avoid's records) or dungeon runs (`--zone 3000`:
Warcraft Logs' Dungeons zone makes a whole run one fight), `fetch` reads two queries a report or run plus
combatantinfo (about 6 points a dungeon run, 2-3 a raid report, 12 more for each of the first `--level-reports`
raid reports), `records` writes the tank class players with no sheet for wclsim, and `table` prints the counts.

### Raid profiles

`raid` (`wclraid.py`) reads, a fight past the report's own: every damage event on a friendly
player (`DamageTaken`), the deaths, `playerDetails` (Warcraft Logs' tank, healer and dps roles) and
the Healing table by source and by target. About 5 points a fight. The tanks are the players the
bosses swung at (5% or more of the swings); everyone else is "the non-tanks". It skips archived
reports and logs with under 80% of the raid in them. By encounter it prints:

- the fight length, the raid and the tanks
- the damage taken a second by the non-tanks and by the tanks
- each ability on the non-tanks: its share, the share of the non-tanks a cast hits (hits of one
  ability from one source 1.5 s or less apart are a cast), casts a fight and a second, first cast,
  gap between casts, ticks and their spacing, landed and unmitigated amounts. A player's damage on
  themselves (Seal of Martyrdom, Life Tap, logged as from the environment) is left out: an
  Environment row whose hits are all on one class.
- deaths a kill, tanks apart, and what killed them
- the healers (Warcraft Logs' healer role, their share of the healing and classes), HPS each, the
  raid's healing and overheal, and the healing on the tanks and on the rest

`-o` also has each ability's and each school's unmitigated damage on each non-tank a second
(`raw_dtps_each`, `schools_others_each`, `raw_dtps_others_each`: the unmitigatedAmount of the hits that
landed) and what the add tanks took by ability (`add_tank_abilities`).

`--difficulty`, `--encounter` and `--min-size` pick fights as `tank`'s do. `-o` writes what
`tools/encounters/raid_from_logs.py` puts in the encounter files.

### Healer profiles

`wclheal.py` (its own script: `python3 tools/warcraftlogs/wclheal.py --budget 100 fetch ...`) reads what each healer
of a boss's kills did: two queries a healer (their events with includeResources, so each cast carries their mana and
its cost, and the auras on them; `--no-buffs` skips the second, `--light` skips the kill's damage taken and takes
the tanks from Warcraft Logs' roles). About 3 points a healer with both. `summary` prints per spec and role the
healing, overheal, crits and ranks by spell, the tanks' share, casts and active time, mana by source and at the end,
HoT uptime, dispels and auras; `compare` sets them beside `tools/wclsim heal`'s sims of the same healers
(tools/wclsim/README.md).

### How procs are counted

`--ability` is the proc's spell IDs and `--type` the event types that count. The default for
`gaps` is `damage,extraattacks` and for `procrate` it's `applybuff,applybuffstack,refreshbuff`.
A buff counts for the player who has it (a Windfury Totem buff from the shaman on a warrior
counts for the warrior). Everything else counts for the player who did it.

- Damage and extra attack events closer than `--merge` ms (50) are one proc. SoD's Windfury
  Weapon logs two attacks per proc, usually on the same ms but up to 21 ms apart.
- Buff events count one by one, because two procs can land on the same ms. A stack added
  logs `applybuffstack` and then `refreshbuff` 0 or 1 ms later, so we drop a `refreshbuff`
  that comes within 5 ms after a stack event. A proc at full stacks logs only `refreshbuff`,
  and that one counts.

`gaps` prints how many gaps fall under each limit, a histogram and the shortest gaps. For each
of the shortest gaps it shows what came before each proc: the player's last physical cast
(white swing or weapon strike) up to 400 ms before it. In SoD a proc lands 20 to 70 ms after
the hit that caused it. A Windfury Weapon cooldown shows up as an empty histogram below it and
a wall right at it. SoD's Windfury Weapon has nothing under 1503 ms over 145 gaps, which fits
its 1.5 sec cooldown.

### Weapon speeds for PPM

The log doesn't say which hand a white swing came from. `procrate` reads the weapons from
each player's combatantinfo gear and looks up their speeds in `assets/database/db.json`.
Items the database lacks (every SoD item) need `--speed ITEM=SPEED`. We assume each hand
swings in proportion to 1 / its speed, which splits the white hits between the hands. Yellow
hits count as main hand. `--main-hand-only` is for procs that the off hand can't trigger,
like Windfury Weapon.

## What the log gives us

What we learned from SoD logs (they should hold for Forever, which reuses the client):

- Damage events have `hitType`: 0 miss, 1 hit, 2 crit, 4 block, 6 glance, 7 dodge, 8 parry,
  15 crush. `amount` is after armor. `unmitigatedAmount` should be the log's raw field, but
  on SoD crits it is smaller than `amount`, so check it before trusting it.
- White swings of both hands are ability 1 ("Melee") with no hand flag.
- Extra attacks (Thrash, and maybe Forever's Windfury) are `extraattacks` events.
- Pitfall: a `filterExpression` with `type="damage"`, or any `type in (...)` list that names
  "damage", silently drops every fully avoided outcome: hitType 0 miss, 7 dodge, 8 parry, 10
  immune and 14 full resist (13 evade and deflect too). Warcraft Logs files them under
  `type="miss"`, though their JSON says type "damage" (report 6dq1DGVaHftAhNxM fight 34, Auto
  Shot: 3 misses without the filter, 0 with it). Use no type clause, `type != "cast"`, or
  `type in ("damage","miss")`. Never read a miss, dodge or parry rate from the other queries.
  (The "0 white misses against 1,598 dodges" once read in `verify_hunter/fresh.pkl` was a
  misreading: it has 6,451 misses.)
- Pitfall: filter abilities by `ability.id`, never by `ability.name in (...)`. Some reports name
  abilities with the rank ("Frostbolt (Rank 10)"), and the name filter silently drops them.
- Pitfall: `characterRankings(includeCombatantInfo: true)` sometimes returns empty gear, which
  reads as 0 spell hit and penetration. Confirm with the fight's combatantinfo.
- Pitfall: a cached sample that holds damage for sampled players only (like the
  `b4_resist/rows*.pkl` ones) must not be divided by all players' casts.
- With the `Buffs` data type, the API reads `sourceID` as the unit that has the aura. So to
  get the buffs on a player we pass the player as `sourceID`.
- combatantinfo has item IDs and enchants but no weapon speeds.
- We don't get the target's level. Bosses are actors with subType `Boss`, and the raid
  bosses are 3 levels over the level cap.

## On WoW Forever's release

1. Find the site. Try `zones` on the candidate subdomains, or open a Forever report on the
   website and read the subdomain from its URL.
2. Take one report with an enhancement shaman, one with a warrior in a shaman's group, and
   run `abilities` on both. Note the IDs of the Windfury Weapon proc, the Windfury Totem
   proc and Maelstrom Weapon, and whether each one logs as damage, extra attacks or a buff.
3. Build samples. Use rankings when Forever has them, and `--zone` reports otherwise. Start
   with `--limit 5`, check the output, then go wider. A player's fight costs about 4 points
   the first time (its report's data, the player's events and the buffs on them). So about
   80 new fights fit in one run's default budget.
4. For the cooldowns, run `gaps` with the IDs from step 2. For the Windfury Totem use
   players who don't have Windfury Weapon (warriors and rogues).

## Races

Warcraft Logs doesn't record a player's race, so `wclrace.py` reads it off the racials the player
uses in the report: a Touch of the Grave drain is Undead, a Blood Fury an Orc, Eureka! a Gnome,
Plainsrunning a Tauren. The spell IDs are `ui/core/forever/racials.json`'s, which
`tools/sources/racials.py` builds from the client, plus the spells a racial sets off that only the
log shows (`LOG_ONLY` in `wclrace.py`: Touch of the Grave's drain, Read Leyline's Energized and
others). One events query a report, filtered to those IDs, reads every player's (about 1 point).

A player who used no racial in the report has no race (2 of 20 in a Hyjal Summit test raid,
2026-12-21). Walk on Air and Wind Blessed belong to both Skyborne races; a player seen with only
those gets the race of the report's faction, which the other players give, or stays `Skyborne`.
A player whose racials point at two races gets none (`races` prints `conflict` and what it saw).
The IDs are Forever's: on other sites only the racials whose IDs Classic shares (Blood Fury 20572,
War Stomp, Stoneform, Shadowmeld, Perception and others) are read, and Touch of the Grave isn't there.

In a script: `wclrace.report_races(code)` gives `{actor id: race}`, `wclrace.player_race(code, id)`
one player's, and `wclrace.tag_sample(entries, races)` tags and filters a sample.
