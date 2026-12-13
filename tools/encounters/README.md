# Boss encounters

Boss fights for the tank bench (`tools/tankbench -encounter`) and the heal bench
(`tools/healbench -encounter`), one file a boss, shared so the two sims score against the same fights
(docs/tank_sim.md, docs/healing_sim.md).

- **The benches' bosses** (`tools/dps_report/tankheal.py` BOSSES, every one scored in both modes) are
  four Hyjal Summit bosses from WoW Forever's own logs (2026-12-13), the ones that do something special,
  picked from the logs (the user: "only include an encounter if it's special. Use logs to choose"):
  `gharalis.json` (Vicious Bite's 12k hit and stacking bleed, Boiling Scream on everyone, tank swaps),
  `kathris.json` (Shrouding Bolt's stacking Shadow hits, tank swaps), `dusksong.json` (the longest
  single-tank fight, Rupture's stacking bleed, spiky random hits on the raid) and `anara.json` (Arcane
  and Shadow on the tank, Lunar Cascade on nearly everyone). Left out as plain or overlapping: Bandalar,
  Time-Lost Battalion, Old Gloomlurker, Ancient of Decay, Elder Minderel; Tracker Stillwind and Council
  of Thorns (armor shred, four bosses at once, too few kills); Nythus and The Wild King (no kills yet).
- **`classic/`** holds the Classic bosses the benches used before (Magmadar, Golemagg, Onyxia,
  Broodlord, Vaelastrasz, Chromaggus, Ragnaros), from the Anniversary realms' logs, and `classic/sod/`
  the same bosses from Season of Discovery's.

```json
{
  "name": "Gharalis the Abyssal",
  "source": "where each number comes from, with its source tier",
  "abilitiesSource": "where the abilities' numbers come from (from_logs.py keeps it and writes the rest of source)",
  "reports": ["Warcraft Logs report code:fight, for the numbers taken from logs"],
  "warcraftLogs": {"site": "forever", "encounter": 3345, "zone": "Hyjal Summit", "difficulty": "Normal", "mined": "logs/forever_hyjal_tank.json"},
  "notes": "what the file leaves out",
  "encounter": { "a proto Encounter in protojson": "the boss's melee (targets, with tankSwapSeconds), raidDamage, naturalFlaskZone" },
  "healing": {
    "healers": 3, "hpsEach": 300, "castSeconds": 2.5,
    "notes": "the raid's healing on its main tank: the tank bench's stand-in stream until the healing sim's healers heal"
  },
  "raidSource": "where the raid damage (who NotTanks) comes from, raid_from_logs.py",
  "raidReports": ["the kills it was mined from"],
  "raidHealing": {"healers": 4, "raidHps": 1100, "deathsOthersPerKill": 0.2, "notes": "what real raids had"}
}
```

- A boss's abilities on the tank are `raid_damage` events with `who` BossTarget or Tanks. A
  melee one (Mortal Strike, Cleave, Hateful Strike) sets `melee`, so it rolls the tank's
  avoidance and block. A healing cut sets `healing_taken_multiplier` and `debuff_seconds`. A DoT
  that stacks is one event a stack, since a sim DoT restarts instead of stacking.
- **Sources, best first** (docs/data_sources.md): WoW Forever's own Warcraft Logs (site `forever`,
  since its raids opened); for a Classic boss, Season of Discovery, then the Anniversary realms
  (Vanilla, then TBC), then Classic Era, then the private server cores (the user, 2026-11-02).
  `tools/warcraftlogs/wclcli.py tank` reads a boss's damage on its main tank and the tank's
  healing from logs.
- **What the miner can't express** is fixed by hand in the template and said in `notes`: a
  stacking DoT is one event a stack (Rupture's two), a tank swap is the target's
  `tankSwapSeconds` (the heal bench's tank role then has two tanks, and the tank bench trades the boss between the tank and a copy of it), and
  a stacking damage taken debuff is a documented multiplier (Kathris's Shrouding Bolt).
- The tank side (the boss's melee, its abilities on the tank, the healing on the tank) comes
  from the tank sim, the raid damage from the healing sim.

## The raid side, from the logs

The healing sim's part of each file: the damage on the players who aren't tanks, as `raidDamage`
events with `who` NotTanks, and what real raids had for healing it. `raid_from_logs.py` writes them
from what `wclcli.py raid` mined, after `from_logs.py` (which leaves NotTanks events in place but
copies the Anniversary files' into `classic/sod/`). Each script picks a site's folder itself (Forever's
here, the Anniversary realms' in `classic/`, the other sites' in `classic/<site>/`):

```sh
W="python3 tools/warcraftlogs/wclcli.py"
$W --site forever raid tools/encounters/logs/forever_hyjal_sample_k.json --difficulty 3 \
    --encounter 3340 --encounter 3341 --encounter 3345 --encounter 3346 -o tools/encounters/logs/forever_hyjal_raid.json
python3 tools/encounters/raid_from_logs.py --site forever tools/encounters/logs/forever_hyjal_raid.json
python3 tools/encounters/raid_from_logs.py --site anniversary tools/encounters/logs/anniversary_*_raid.json
python3 tools/encounters/raid_from_logs.py --site sod tools/encounters/logs/sod_*_raid.json
```

- Each ability that dealt 2% or more of the non-tanks' damage in 10% or more of the kills is an
  event: its unmitigated 5th to 95th percentile stretched to an even roll, the `share` of the
  non-tanks a cast hits (so a file fits a raid of any size), and a DoT's ticks an application and
  their spacing. Its rate, at random times from its median first cast, is the one that lands the
  logs' damage a second on each non-tank, at the logs' mitigation, over the rest of the kill; the
  abilities under the line are spread over the rest. The logs' cast counts are rough for a ground
  effect, their damage isn't.
- `healbench -role raid` and `both` run the logs' median kill (`raidHealing.fightSeconds`), since
  the file's `duration` is the main tank's time on the boss.
- `raidHealing` is what the raids had, to check the healing sim's healer counts against (the
  user's 20% margin): raid size, tanks, healers by Warcraft Logs' healer role and their classes,
  HPS each, the raid's healing on the tanks and the rest, the non-tanks' damage taken, deaths a
  kill, and the fight's 10th, 50th and 90th percentile length.
- `raidSource` says where each event's numbers come from, `raidReports` lists the kills.

## From the logs

`from_logs.py` writes the tank side: the boss's melee, the fight's length and the healing on the main tank
are Warcraft Logs numbers.

- **Forever's bosses** (`--site forever`): each ability event in the file whose spell `from_logs.py` lists
  (`log`) takes its rate from the logs, its hits or ticks a minute of tanking, on a timer that lands that
  many over the file's fight on average, starting at the logs' first use counted from the main tank's first
  swing (`first_tanked_median`: the tank bench's fight starts there, and Dusksong's Stormwraith comes a minute
  into her pull), and its damage from the logs' unmitigated hits when there are 8 or more. The
  logs' abilities on the tank the file leaves out are spread over the kept ones. The length is the main
  tank's time on the boss, or for Gharalis, whom raids trade between tanks, his longest stretch on one
  tank. The abilities themselves (which ones, their school, how a DoT ticks) are written by hand from the
  logs and the client's spell text, in `abilitiesSource`. A boss with no `log` (Gharalis, whose bleed
  starts with each bite) keeps its events as the file has them, set by hand from the kills' events.
  An ability the miner's boss abilities miss (Dusksong's own Shoot and Charged Shot: she isn't marked a
  boss in the logs) is a hand-set event too. `raid_skip` lists abilities `raid_from_logs.py` leaves off the
  non-tanks: an attack on the boss's target the logs count on a player they don't call a tank, or a hit no
  healer can keep anyone through.
- **The Classic bosses** (`classic/`): the Anniversary Hardcore realms' logs, which scored tanks until
  2026-12-13 (the user, 2026-11-02); `classic/sod/` has the same bosses from Season of Discovery's Normal
  raids, tuned far above a pre-raid tank, to compare. His weapon damage abilities are the logs'; the other
  abilities keep the client's spell data and the scripts' timers.

```sh
W="python3 tools/warcraftlogs/wclcli.py"
# Fights: the newest public reports of a zone (rankings favour the fastest kills, and old
# ranked reports are archived).
$W --site forever sample -o tools/encounters/logs/forever_hyjal_sample.json --zone 3002 --since 2026-12-11 --reports 50
# (forever_hyjal_sample_k.json is its kills, up to 6 raids a boss with a raid's duplicate uploads dropped;
# what tank and raid mined for the files: forever_hyjal_tank.json and forever_hyjal_raid.json.)
$W --site forever tank tools/encounters/logs/forever_hyjal_sample_k.json --difficulty 3 \
    -o tools/encounters/logs/forever_hyjal_tank.json
$W --site sod sample -o tools/encounters/logs/sod_mc_sample.json --zone 2012 --reports 60 --class Priest
# What the bosses did to their main tanks, Normal difficulty only.
$W --site sod tank tools/encounters/logs/sod_mc_sample.json --difficulty 3 \
    --encounter 100664 --encounter 100670 --encounter 100672 -o tools/encounters/logs/sod_mc.json
# Into the files (it runs tankbench -boss-stats for the debuffs).
python3 tools/encounters/from_logs.py --site forever tools/encounters/logs/forever_hyjal_tank.json
python3 tools/encounters/from_logs.py --site anniversary tools/encounters/logs/anniversary_*.json
python3 tools/encounters/from_logs.py --site sod tools/encounters/logs/sod_*.json
```

`logs/` keeps each sample (the fights read) and what `tank` mined from it, so the files can be
written again without the API. How each number is picked is in `from_logs.py` and
docs/tank_sim.md, Encounters.
