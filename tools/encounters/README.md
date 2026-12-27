# Boss encounters

Boss fights for the tank bench (`tools/tankbench -encounter`) and the heal bench
(`tools/healbench -encounter`), one file a boss, shared so the two sims score against the same fights
(docs/tank_sim.md, docs/healing_sim.md).

- **The benches' bosses** (`tools/dps_report/tankheal.py` BOSSES, every one scored in both modes) are
  four Hyjal Summit bosses from WoW Forever's own logs (picked 2026-12-13, mined again from kills of 2026-12-26
  and 27, after client 1.60.1.71619 cut their damage: docs/tank_sim.md), the ones that do something special,
  picked from the logs (the user: "only include an encounter if it's special. Use logs to choose"):
  `gharalis.json` (Vicious Bite's 7k hit and its bleed, Boiling Scream on everyone, tank swaps),
  `kathris.json` (Shrouding Bolt's growing Shadow hits), `dusksong.json` (the longest
  tank fight, Rupture's stacking bleed, spiky random hits on the raid) and `anara.json` (Arcane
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
  "raidHealing": {"healers": 4, "raidHps": 1100, "deathsOthersPerKill": 0.2, "dtpsEachOther": 97.6,
                  "dtpsEachOtherUnmitigated": 134.8, "dtpsEachOtherModeled": 134.8,
                  "schoolsEachOther": {"Physical": {"landed": 84.8, "unmitigated": 122.2, "landedShare": 0.69}},
                  "notes": "what real raids had"},
  "tankSwaps": {"kills": 6, "killSeconds": [198, 210, 289], "tanks": 2, "stretches": [5, 8, 11],
                "stretchSeconds": [6.0, 11.3, 23.6], "gapSeconds": [0.2, 6.0, 43.1], "meleeSeconds": [73, 90, 142],
                "mainTankShare": 0.72, "swaps": [0, 2, 5], "holdSeconds": [12.6, 27.8, 73.5],
                "retakeHealth": [0.72, 0.96, 1.0], "handoffHealth": [0.24, 0.57, 0.89], "source": "..."},
  "reactiveHealing": {"tanking": 638, "tankingBleeding": 926, "off": 450, "offBleeding": 868,
                      "bleedSpellIds": [1263129], "source": "..."},
  "addTank": {"raidDamage": ["events with who Tanks"], "dtps": 84.4, "dtpsUnmitigated": 241.7, "notes": "..."}
}
```

The fields outside `encounter` that a bench reads (protojson can't hold them in the Encounter):

- **`tankSwaps`** (every Forever boss, from_logs.py from `wclcli.py tank --swaps`): how the logs' raids traded the
  boss, each a `[10th, 50th, 90th]` percentile over the kills (a lone number is the median). A tank is a player he
  swung at 10 times or more and for 5% or more of his swings; a stretch is a run of his swings on one tank with no
  gap over 6 s, of 3 swings or more (one swing is a taunt's overlap). `killSeconds` the kill's length; `tanks` the
  tanks a kill; `stretches` the stretches a kill (all tanks); `stretchSeconds` a stretch's length; `gapSeconds` the
  time between one stretch's end and the next's start (he melees nobody: casting, moving, an intermission), and
  the wait before his first stretch and after his last when over 2 s, with its 90th percentile set so the engine's
  model melees the logs' share of the kill (`gapSecondsLogs` the logs' own percentiles, `meleeShare` the logs' share
  and the model's, from_logs.py `fit_gaps`; Gharalis's 90th is set in the tank bench, `gap90`, since the engine
  melees less of his kill than this model at the same gaps: his `meleeShare` is the model's, and `meleeShareHandoffs`
  says the bench's is the logs'); `handoffBelow`
  the health share under which a stretch's tank hands him over at once (`Target.tank_swap_handoff_health`, fit in the
  tank bench, from_logs.py `HANDOFF_TEXT`);
  `meleeSeconds` his stretches' total a kill (Gharalis melees 90 s of a 210 s kill); `mainTankShare` the main tank's
  part of it; `swaps` the changes of tank a kill; `holdSeconds` from a tank taking him to the next tank taking him;
  `retakeHealth` a tank's health (a share of its maximum, before the hit) at the first boss hit of a stretch after
  its first; `handoffHealth` its health after the last hit of a stretch. `encounter.targets[0].tankSwapSeconds` is the
  median hold for a boss that swaps (Gharalis, Kathris, Anara). For such a boss the tank bench fights the whole kill
  (`killSeconds`, tankscore.SwapFight) in place of `duration`, one tank's time on him, which the abilities' rates
  are still fit over (their rates a second of tanking; he melees only `meleeSeconds` of the kill).
- **`reactiveHealing`** (the bosses mined with `--swaps`, from `heal_states`): the healing others put on the main
  tank a second, with overheal and absorbs, in each of its states over the whole kill, sampled every 0.5 s:
  `tanking` (the boss swung at it within 2 s) and `tankingBleeding` (with a tick of `bleedSpellIds` within 1 s,
  from `--bleed`), `off` the boss and `offBleeding`. A state the logs held under 60 s is 0 and heals at the clean
  rate. The tank bench's Death column, the report's "dies at real raid healing", heals at these
  (docs/tank_sim.md); healing needed stays on `healing`'s flat stream.
- **`addTank`** (none since client 1.60.1.71619): what the add tanks took (the tank of an enemy the logs don't mark a
  boss: Sylvestris herself, given a tank of her own in 2 of 6 kills of 2026-12-12 and 13), its abilities in a fifth
  of the kills or more, as events with `who` Tanks at the logs' rate over every kill's
  time, `dtps` landed and `dtpsUnmitigated` a second. The proto has no `who` for one tank but the boss's target, so
  they stay out of `encounter.raidDamage`: a bench with a tank for her gives that tank these; the tank bench leaves
  them out.
- **`raidHealing.dtpsEachOtherUnmitigated`** is the logs' damage on each non-tank a second before armor, resistances
  and absorbs (the unmitigatedAmount of what landed), **`dtpsEachOtherModeled`** that without the abilities
  `raid_skip` leaves out (what the NotTanks events deal), and **`schoolsEachOther`** each school's landed and
  unmitigated damage on each non-tank a second and the share that landed, the logs' mitigation.
- A tank-side event's **`share`** on BossTarget (a group of one) is the chance a cast reaches the tank: the share of
  the logs' uses that landed (the engine's events can't be resisted whole, and Shrouding Bolt was in 16 of 68 on the
  tanks), times, for an ability under once a fight, how often it came at all.

- A boss's abilities on the tank are `raid_damage` events with `who` BossTarget or Tanks. A
  melee one (Mortal Strike, Cleave, Hateful Strike) sets `melee`, so it rolls the tank's
  avoidance and block. A healing cut sets `healing_taken_multiplier` and `debuff_seconds`. A DoT
  that stacks is one event a stack, since a sim DoT restarts instead of stacking. A melee hit that
  leaves a DoT where it lands sets `dotMinDamage` and `dotMaxDamage` with its `ticks` (Vicious Bite's
  bleed: the logs' bites left it after a hit or a block, never after a dodge, parry or miss; as two
  events with their own timers the bleed came without its bite, and after the avoided 32%). A spell the
  boss casts while meleeing nobody sets `inGaps`, so it lands in a swap fight's gaps on the tank he last
  meleed, at the kill's rate (Kathris's Shrouding Bolt: 51 of the 68 bolts on his tanks in the kills since client
  1.60.1.71619, 142 of 236 before), and one whose hits raise its next on the same player sets `stackMultiplier` and
  `maxStacks` (the bolt, 0.09 a landed bolt, up to 10: since the patch a stand-in for a growth by the cast, as its
  debuff falls off before the next bolt on a tank).
- **Sources, best first** (docs/data_sources.md): WoW Forever's own Warcraft Logs (site `forever`,
  since its raids opened); for a Classic boss, Season of Discovery, then the Anniversary realms
  (Vanilla, then TBC), then Classic Era, then the private server cores (the user, 2026-11-02).
  `tools/warcraftlogs/wclcli.py tank` reads a boss's damage on its main tank and the tank's
  healing from logs.
- **What the miner can't express** is fixed by hand in the template and said in `notes`: a
  stacking DoT is one event a stack (Rupture's three), a tank swap is the target's
  `tankSwapSeconds` (the heal bench's tank role then has two tanks, and the tank bench trades the boss between the
  tank and a copy of it) with the logs' swaps in `tankSwaps`, and Kathris's Shrouding Bolt (in the gaps, stacking)
  and Gharalis's Vicious Bite (with its bleed) are set by hand.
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
# All four from the kills after client 1.60.1.71619 (forever_hyjal_sample_dec23_k.json, below). The earlier
# mines (forever_hyjal_raid.json, forever_hyjal_raid_dec16.json) stay in logs/ for comparison.
$W --site forever raid tools/encounters/logs/forever_hyjal_sample_dec23_k.json --difficulty 3 --top 30 \
    -o tools/encounters/logs/forever_hyjal_raid_dec23.json
python3 tools/encounters/raid_from_logs.py --site forever --boss gharalis --boss kathris --boss dusksong --boss anara \
    tools/encounters/logs/forever_hyjal_raid_dec23.json
python3 tools/encounters/raid_from_logs.py --site anniversary tools/encounters/logs/anniversary_*_raid.json
python3 tools/encounters/raid_from_logs.py --site sod tools/encounters/logs/sod_*_raid.json
```

- Each ability that dealt 0.5% or more of the non-tanks' damage in 10% or more of the kills is an
  event: its unmitigated 5th to 95th percentile stretched to an even roll, the `share` of the
  non-tanks a cast hits (so a file fits a raid of any size), and a DoT's ticks an application and
  their spacing. Its rate is the one at which the engine's casts deal the logs' **unmitigated** damage a
  second on each non-tank (what landed, before armor and resistances) over the logs' median kill: one cast at
  its median first cast, then waits drawn at random (sim/core/raid_damage.go), a DoT's ticks cut by the next
  cast on the same player and by the fight's end (`per_target`). What lands is then the bench players' own
  armor and resistances. An ability under one cast a kill comes once, on the share of the non-tanks that makes
  its damage; one whose first cast comes after the median kill (Kathris's Shriek) moves to 90% of it. The
  abilities under the line (under 1% on the Hyjal bosses) are spread over the rest. The logs' cast counts are
  rough for a ground effect, their damage isn't. A full resist isn't in the damage, so Shrouding Bolt's 20 of
  51 on the non-tanks only lower its rate.
- `check_files.py` (and `test_check_files.py`, its test) simulates each file's events as the engine casts them,
  apart from the formulas the scripts solve with, and fails when the tank side (the melee and the BossTarget and
  Tanks events, on one tank over `duration` ± `durationVariation`; for a boss that swaps, over the kill with the
  bench's stretches and gaps from `tankSwaps`, a second of stretch, as the miner counts a second of tanking) or the non-tank side (over the median kill) is
  more than 5% off the logs' unmitigated damage a second. `--no-melee` (no go) can't check the tank side: it says
  TANK SIDE SKIPPED and exits 2. An `inGaps` event (Kathris's Shrouding Bolt) is left out of both sides and printed
  as not checked: nothing tests its rate. The stretches here have no handoffs (`handoffBelow`, which needs the tank's
  health), so Gharalis's tank events are checked over the model's stretches without them. On 2026-12-14:

  | Boss | Non-tank, before | after | logs | Tank, before | after | logs |
  |---|---|---|---|---|---|---|
  | Gharalis | 136.3 (+1%) | 134.3 | 134.8 | 3,781 | 3,810 | 3,810 |
  | Kathris | 79.3 (+12%) | 71.1 | 70.9 | 2,406 (+5%, 4 kills) | 2,355 (+4%) | 2,274 (24 kills) |
  | Dusksong | 104.1 (+6%) | 98.7 | 98.4 | 2,252 | 2,249 | 2,200 |
  | Anara | 146.0 (+43%) | 102.1 | 102.2 | 2,111 | 2,077 | 2,122 |

  The old rates assumed (kill - first) / every casts where the engine makes one more, and a DoT that runs all its
  ticks where the next cast restarts it. Later the same day Gharalis's bite leaves its bleed only where it lands (the
  tank side 3,646, -4.3%: the one-stretch fight cuts more of the bleed than the logs' tanking did), and Kathris's
  Shrouding Bolt, at the kill's rate in the gaps too, is left out on both sides (2,246 against 2,170, +3.5%).

  Mined again from the kills after client 1.60.1.71619 (2026-12-27), against those kills:

  | Boss | Non-tank | logs | Tank | logs |
  |---|---|---|---|---|
  | Gharalis | 91.2 | 90.8 | 2,504 (-2.1%) | 2,557 |
  | Kathris | 64.0 | 63.5 | 2,247 (-0.1%) | 2,248 |
  | Dusksong | 85.5 | 85.3 | 2,291 (-0.2%) | 2,297 |
  | Anara | 84.5 | 84.4 | 2,019 (-0.6%) | 2,030 |

  The first pass had three tank sides past 5% (Kathris -6.0%, Dusksong -5.4%, Anara -7.3%), and all three were
  the melee: the new kills' hits spread unevenly around each kill's median (Anara's hits sat at about 3,600 and
  4,600 in the same kill), so the even roll from_logs.py stretched from each hit over its kill's median (5th to 95th
  percentile) centred 6 to 8% under the median, and Gharalis's 10% over it. The roll keeps that width now and is
  centred on the median over all kills, the hit check_files counts each logged swing at, so the bench's melee deals
  the logs' normal hits a second; the percentiles' centre was the spread's shape, not the hits' level. Two
  abilities were short too: Gharalis's Boiling Scream hit on the tank had no event (it was left to the raid side,
  whose events reach only the non-tanks: 45 a second of tanking), and Dusksong's Rupture's two bleed events on 8 s
  timers restarted before their 4 ticks landed (53 ticks a fight, the logs' 73), which three events every 11.9 s
  fix.
- **The mitigation gap.** The logs' non-tanks kept (`schoolsEachOther.landedShare`): Physical 0.69 on Gharalis
  and 0.56 on Dusksong, Nature 0.97, Shadow 0.80 on Kathris and 0.88 on Anara, Arcane 0.98. The heal bench
  (`-role raid`, 2 holy priests and 7 affliction warlocks, which absorb nothing) lands 99.1, 60.9, 74.9 and 94.2 a
  second on each non-tank, against the logs' 97.6, 57.1, 75.0 and 96.8 landed: a share of 0.74 on Gharalis
  (logs 0.72), 0.86 on Kathris (all Shadow, logs 0.80: its raids resisted more Shadow), 0.76 on Dusksong (0.76)
  and 0.92 on Anara (0.95). The default frost mage fillers' Ice Barrier took the bench's landed damage 11 to 19% under
  the logs before (85.6, 47.1, 61.4 and 78.3).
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
  (`log`) takes its rate from the logs, its uses a minute of tanking, on a timer that makes that
  many over the file's fight on average, starting at the logs' first use counted from the main tank's first
  swing (`first_tanked_median`: the tank bench's fight starts there, and Dusksong's Stormwraith comes a minute
  into her pull; a first use past half the fight goes in its second half in the logs' order and spacing,
  `first_use`, where capping them at half put Anara's eight once-a-fight events together at 43.5 s), and its damage from the logs' unmitigated hits when there are 8 or more. Its `share` is the
  chance a cast lands (the logs' full resists, which an event can't roll), and an ability under once a fight
  comes once at its first use with the share that lands the logs' rate. Every ability the logs show on the
  main tank is an event (Anara's marks and bursts, Kathris's Shriek, Gharalis's Rotting Spit); the few without
  one (Kathris's Aura of Fear, 2 ticks in 24 kills) are spread over the logged ones. Medians are true medians
  and percentiles interpolate (a nearest rank took the upper middle of Kathris's 4 kills, 63 s for 48.6 s).
  `schools` overrides Warcraft Logs' school with the client's, where they differ. None differ now: Rotting Spit was
  set to Nature from its tooltip text until build 1.60.1.71427's SchoolMask made it Shadow, as the logs had it. The length is the main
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
    --swaps 3340 --swaps 3341 --swaps 3345 --swaps 3346 --bleed 3345:1263129 -o tools/encounters/logs/forever_hyjal_tank.json
# Kathris's tank side from 24 kills (2026-12-13, the zone's reports since 2026-12-11, a raid's duplicate uploads
# dropped): forever_hyjal_sample_kathris.json. Its numbers override the 4 kills of forever_hyjal_tank.json.
$W --site forever tank tools/encounters/logs/forever_hyjal_sample_kathris.json --difficulty 3 --encounter 3346 \
    --swaps 3346 -o tools/encounters/logs/forever_hyjal_tank_kathris.json
$W --site sod sample -o tools/encounters/logs/sod_mc_sample.json --zone 2012 --reports 60 --class Priest
# What the bosses did to their main tanks, Normal difficulty only.
$W --site sod tank tools/encounters/logs/sod_mc_sample.json --difficulty 3 \
    --encounter 100664 --encounter 100670 --encounter 100672 -o tools/encounters/logs/sod_mc.json
# (Before client 1.60.1.71619: Kathris and Dusksong were written from the two mines above, Gharalis and Anara from
# these.) Gharalis and Anara since the December 15 hotfix (Boiling Scream's ticks 20% less, Lunar Mark's 10%): 6 kills
# each of 2026-12-16 (from 04:22 UTC; the hotfix's hour isn't given, so none of the 15th), a raid's duplicate uploads
# dropped, the six earliest raids a boss.
$W --site forever sample -o tools/encounters/logs/forever_hyjal_sample_dec16.json --zone 3002 --since 2026-12-16 --reports 50
$W --site forever tank tools/encounters/logs/forever_hyjal_sample_dec16_k.json --difficulty 3 --encounter 3341 \
    --encounter 3345 --swaps 3341 --swaps 3345 --bleed 3345:1263129 -o tools/encounters/logs/forever_hyjal_tank_dec16.json
# All four since client 1.60.1.71619 (live 2026-12-22; the damage cuts in docs/tank_sim.md): the zone's 40 newest
# reports from 2026-12-23 (all of 2026-12-26 and 27), a raid's duplicate uploads dropped, 6 raids a boss and 10 for
# Gharalis (his melee fell) and 15 for Kathris (he melees 30 s a kill): forever_hyjal_sample_dec23_k.json.
$W --site forever sample -o tools/encounters/logs/forever_hyjal_sample_dec23.json --zone 3002 --since 2026-12-23 \
    --reports 40 --class Priest
$W --site forever tank tools/encounters/logs/forever_hyjal_sample_dec23_k.json --difficulty 3 --swaps 3340 \
    --swaps 3341 --swaps 3345 --swaps 3346 --bleed 3345:1263129 -o tools/encounters/logs/forever_hyjal_tank_dec23.json
# Into the files (it runs tankbench -boss-stats for the debuffs). Two files with as many kills of a boss stop the run,
# so each boss is written from its own. Then set the hand-set events (Vicious Bite, Boiling Scream on the tanks,
# Shrouding Bolt, Shriek, Gravity Well) and the tank events with under 8 hits from the raid side (their files'
# abilitiesSource), and run from_logs.py again so each file's source carries them.
python3 tools/encounters/from_logs.py --site forever --boss gharalis --boss kathris --boss dusksong --boss anara \
    tools/encounters/logs/forever_hyjal_tank_dec23.json
python3 tools/encounters/check_files.py   # after raid_from_logs.py: every file against the logs within 5%
python3 tools/encounters/from_logs.py --site anniversary tools/encounters/logs/anniversary_*.json
python3 tools/encounters/from_logs.py --site sod tools/encounters/logs/sod_*.json
```

`logs/` keeps each sample (the fights read) and what `tank` mined from it, so the files can be
written again without the API. How each number is picked is in `from_logs.py` and
docs/tank_sim.md, Encounters.
