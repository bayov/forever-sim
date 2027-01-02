# Tank sim

Tank presets built like the DPS Report's, scored on threat and on survival. Tank optimization trades
TPS against damage taken, so the sim has to sim the boss hitting the tank and say how close the tank came
to dying. This comes before the raid sim's simmed tanks ([raid_sim.md](raid_sim.md), Threat), which
replace its 700 TPS stand-in.

**Where it stands (2026-11-04; the bosses 2026-12-13):** the engine reports a tank sheet with the thresholds tanks
gear for, and `tools/tankbench` sims tank builds against four Hyjal Summit bosses (`tools/encounters`) with the
healing a raid puts on its tank, and finds each build's healing needed and death floor. The bosses' melee, their
abilities on the tank, the fight lengths and the healing are Warcraft Logs numbers from WoW Forever's own first
kills ([Hyjal Summit](#hyjal-summit-2026-12-13)); until 2026-12-13 they were seven Classic bosses from the
Anniversary realms' logs, now in `tools/encounters/classic` ([Encounters](#encounters)). Four tanks run, three presets each (Max threat, Balanced, Max
survival): the Protection warrior, the Protection paladin, the Feral bear and the Warden shaman. Each has had three
rounds of talent, rotation, race, gear and consumable searches on the score (the class docs: [tank_warrior.md](tank_warrior.md),
[tank_paladin.md](tank_paladin.md), [tank_druid.md](tank_druid.md), [tank_shaman.md](tank_shaman.md)); the current
numbers are in `orchestration/audit/ref/tank_bench/summary.tsv`. The optimizer's objective is ruled and built: the
bench prints it, and rotopt's searches maximize it with `-tank`, with a paired noise test. The tank score audit
(2026-12-13) revised it: one healer price on every boss, a threat need (a hard ceiling, then diminishing returns, then since 2026-12-14 a curve bounded by the DPS's measured needs), SafeDPS's bad case, two-tank swaps and the
report's gaps ([The revision of 2026-12-13](#the-revision-of-2026-12-13)). The rules audit has done
all four tanks ([Rules audit](#rules-audit), [tank_shaman.md](tank_shaman.md#rules-audit)), and the tank_fairness,
tank_mechanics and tank_rotations audits run on the bench (`orchestration/audit/findings/`). Real healers come from the healing sim ([healing_sim.md](healing_sim.md)).

## The user's rulings (2026-11-02)

- **Threat against survival:** weights, with 2 or 3 presets along the curve ("Max threat", "Balanced", "Max
  survival"), like the PvP High HP preset. No death chance floor.
- **The survival score:** healing needed (see [Scoring survival](#scoring-survival)). The user: "sometimes no
  amount of healing will work, if tank can be one-shotted". So the bench also reports the boss's biggest hit
  and the death floor, and a build that dies too often whatever the healing says so.
- **Forever's boss crit:** audit which rule is more likely and go with it until a log confirms it. The audit
  picked Forever's 0.6%; the Warcraft Logs settled it on 2026-12-21: a raid boss crits at Classic's 5.6% (see
  [Forever's boss crit](#forevers-boss-crit)).
- **The stand-in healer stays** until the healing sim's healers heal, then tanks switch to them.
- **Tanks are scored on realistic raid encounters**, not a generic boss: each one the boss's real damage on
  its tank and the healing such a raid puts on it, both tunable, the healing most of all, since it's our own
  group's (the user: "healing ... depends on our group which we control rather than the boss itself which
  we dont"). See [Encounters](#encounters).
- **Sources for boss and healing numbers, best first:** Warcraft Logs from Season of Discovery, then the
  Anniversary realms (Vanilla, then TBC), then Classic Era, then private server cores like vmangos
  (docs/data_sources.md). Since Forever's raids opened (2026-12-09), its own logs come first.
- **The optimizer's objective** as proposed (see [The optimizer's objective](#the-optimizers-objective)):
  SafeDPS against healing needed in raid DPS, healing needed by replay, presets at w = 1/3, 1 and 3. Most tanks'
  presets count own damage too, with floors ([Own damage and floors](#own-damage-and-floors-2027-01-02)).
- **Tanks keep 5% deaths** for healing needed. The healing sim judges healers at under 2% tank deaths, a
  separate line for a separate score. The line is a boss's chance of death a fight, not a night's: a raid that
  pulls a boss five times at 5% loses its tank on about one night in four. The audit of 2026-12-13 raised it, and
  it stays the user's ruling.

## What the shipped presets assume (2026-12-22)

The user's rulings of 2026-12-21 fix how the presets and their scores are played, and the Tanking mode's Method text
says it in game terms (`tools/dps_report/tankheal_text/tank.md`, "How the sim plays"):

- **Ideal play only.** Every button on time, nothing lost to moving, latency or mistakes. No log-execution variant
  (an execution factor per class, [Against the logs](#against-the-logs-on-the-re-tuned-presets-2026-12-22)) is
  simmed or shown: the ranking is between tanks played this well, and the gap to the logs is a note.
- **Every raid buff and debuff up**, all fight (the requests' raid block; Salvation stays out, as Forever has none).
- **Each boss at its logs' median kill**: the tank bench's fight is one tank's stretch on a traded boss
  (`encounter.duration`, the median of each kill's longest), and the swaps' schedule fills the kill
  ([Tank swaps](#tank-swaps)). Not the DPS mode's 2:50.
- **No real healer.** The stand-in healer's stream, scaled to the tank's healing needed
  ([The stand-in healer](#the-stand-in-healer)); no dispels.
- **The emergency buttons are pressed by the survival replay** at each preset's threshold
  ([Emergency buttons](#emergency-buttons-2026-12-21)): Last Stand under 40% and Shield Wall under 20% for every
  warrior, Barkskin under 80% (Balanced, Max survival) or 70% (Max threat) for the bear, Templar's Bulwark under 25%
  for every paladin, and Stoneform for a Dwarf (under 60%, 35% for the Warden; [Stoneform](#stoneform-2026-12-22)).
  The thresholds are in each request's `tankScoring` and in the class docs' shipped-preset tables.

## Encounters

**One set of boss encounters for the tank and healing sims** (agreed with the healing sim session,
2026-11-02), in `tools/encounters/<boss>.json` (its README has the format). The tank bench reads them
(`-encounter`), and so does the heal bench. Each file is a proto Encounter
(the boss's melee, its abilities as raid damage events, tank swaps) and the healing a raid puts on its main
tank, with the sources and the Warcraft Logs reports behind the numbers. The tank sim writes the tank side
(the boss's melee, its abilities on the tank, the healing on the tank), the healing sim the raid damage.

**The healing on the tank** is set the way a raid sets it: healers on the tank, each one's healing per second
on it, and their heals' cast time. Until healers heal, the bench turns that into the stand-in stream: their
HPS added up, a heal every cast time over the healers, each one healer's heal. `-healers`, `-healer-hps` and
`-heal-cast` change it for a run.

**A boss's abilities on the tank** are raid damage events aimed at the boss's target or the tanks. A melee
one (Mortal Strike, Cleave, Hateful Strike) rolls the tank's miss, dodge, parry and block like a white swing,
crits on its own roll and never crushes (`melee`, `OutcomeEnemyMeleeSpecial`), with no dual wield miss, and
one can cut the healing taken for a while (`healing_taken_multiplier`, `debuff_seconds`, Mortal Strike's 50%
for 5 s). A ticking event is never melee, and its debuff comes when it's applied. Not modelled yet: threat
drops (Knock Away and the like), armor cuts (Corrosive Acid, Magma Splash), stacking DoTs (each stack is
its own event), and abilities that scale with the boss's attack power (the files take Demoralizing Shout's
cut off the weapon damage ones).

### Hyjal Summit (2026-12-13)

**The benches' bosses are four Hyjal Summit bosses from WoW Forever's own logs** (the user, 2026-12-13: "To
avoid too many expensive sims, let's not include encounters that don't [do] anything, so only include an
encounter if it's special. Use logs to choose"), every one scored in the tank and the healing modes
(`tools/dps_report/tankheal.py` BOSSES). Picked from the first kills' profiles (`wclcli.py --site forever`,
zone 3002, 20 players, kills of 2026-12-12 and 13, 4 to 6 raids a boss; `tools/encounters/logs/forever_hyjal_*`):

- **Gharalis the Abyssal** (3345): Vicious Bite, 11,700 to 12,300 Physical before armor (7,000 to 7,400 since
  client 1.60.1.71619, below), a melee hit with a bleed of about 1,400 a second for 20 s (before armor; 700 since), and Boiling Scream's DoT on the tanks too. Two or three tanks trade him
  (stints of 12 to 38 s), the hardest on his tank (990 damage taken a second, the logs' highest of the kills).
- **Kathris the Haunted** (3346): Shrouding Bolt, 6,000 to 6,800 Shadow, each raising the damage the target
  takes from the next (cumulative to 10 stacks in the client); tanks swap every 10 to 18 s. In for his tank
  side and for healing the tank: his raid damage is the kills' lowest.
- **Sylvestris Dusksong** (3340): the longest single-tank fight (one tank for 98 to 264 s, 74% of the kill on
  the main tank), slow 3,600 swings, Rupture's stacking Physical bleed (33 ticks a minute), Nature pulses and
  Storm Leap; spiky random hits on the raid.
- **Anara Chillwind** (3341): Arcane and Shadow nukes and their burns on the tank; Lunar Cascade on nearly
  everyone every 3 s and Lunar Mark's Arcane DoTs on the raid. The logs are after the December 11 hotfix
  that cut Singularity and Starfall 35%.

Left out: Bandalar and Time-Lost Battalion (plain), Old Gloomlurker and Ancient of Decay (they overlap
Gharalis), Elder Minderel (overlaps Anara), Tracker Stillwind and Council of Thorns (armor shred, four bosses at
once, too few kills), Nythus and The Wild King (no kills yet).

**The December 11 and 14 changes** (checked 2026-12-16, orchestration/update_ledger.md "The four Hyjal bench
bosses"): Dusksong and Kathris stay calibrated to their Dec 12–13 kills. Gharalis and Anara are re-mined from 6
kills each of Dec 16, after the Dec 15 hotfix (last item). Rotting Spit is now Shadow.
- **Anara's Dec 11 hotfix** (Singularity and Starfall 35% less and resistible, Lunar Venting 35% less, Lunar Mark 4%
  less on 5 targets with 7 s more cooldown, Starfall's first cast 2 s later, Lunar Fire's cooldown 2 s shorter) went
  out before every kill her file was mined from (6 kills, 2026-12-12 and 13), so her numbers already include it.
- **Build 1.60.1.71427** (Dec 14) moved one school of the 30 spells the files model: Gharalis's Rotting Spit
  1263733, Nature to Shadow. The logs had called its hit and its DoT 1263738 Shadow from the start, while the file had
  both as Nature from the tooltip text. They are now Shadow on the tank and the raid. The client's damage values
  rose too (Shrouding Bolt 85 to 175, Charged Shot 120 to 250 and others), but 12 kills a boss from Dec 14 to 16 hit
  like the mined ones, so the server already dealt those values. The renames (Hippogryph Rider to Sylvestris and
  Stormwraith, The Haunted to Kathris the Haunted) match the names the files already took from the logs.
- **The Dec 14 hotfix** doesn't touch these fights. Well of Sorrow is a Barrow Deeps boss. The Underdusk Frenzies
  (NPC 262443) show up in the same reports but are never an enemy or a damage source in these four fights.
- **The Dec 15 hotfix** cut Boiling Scream's periodic damage 20% and Lunar Mark's 10%, and moved Lunar Mark to 4
  targets. Gharalis and Anara are therefore re-mined from 6 kills each of 2026-12-16, with the method above
  (`tools/encounters/logs/forever_hyjal_*_dec16.json`). In those kills Boiling Scream's tick fell 284 to 225 and
  Lunar Mark's 782 to 703. The kills were also shorter (Gharalis 210 to 178 s, Anara 167 to 139 s), and the raid took
  less damage. Two pieces stay hand-set from the first kills: Gharalis's Vicious Bite, which the hotfix didn't touch,
  and Anara's Gravity Well on the tank, with one hit before and none after. Gharalis's tank-side abilities now deal
  14% less than the new logs (6% less before). His melee and the total stay within check_files' 5%. The table
  below is of the first kills.
- **Client 1.60.1.71619** (live 2026-12-22) cut most of the four bosses' spell damage in the client's spell data
  (base points): Gharalis's Vicious Bite 40% and its bleed 50%, Boiling Scream 30%; Kathris's Tortured Mind 30% on 5
  targets (7 before) and Shrouding Bolt's debuff 25 s to 15 s; Dusksong's Shoot and Ricochet 40%, Storm Leap 30%;
  Anara's Lunar Fire 13%, both Expulsions 20%, Lunar Venting 22%, Umbral Mark and Starfall 30%, Singularity ticking
  every 1 s (0.5 s), Lunar Mark on 3 (4). All four files are mined again, with the method above, from kills of
  2026-12-26 and 27 (`tools/encounters/logs/forever_hyjal_*_dec23*.json`: 10 kills of Gharalis, 15 of Kathris, 6 each
  of Dusksong and Anara). The server deals the new numbers: every cut spell landed within a few percent of its old
  value times the client's ratio (`test_check_files.py` TestClient71619). Boss melee isn't in the spell data, and
  only Gharalis's changed: his median normal hit before armor fell 4,800 to 3,365 (-30%, 50 hits in 10 kills); the
  others' stayed within 4% (Kathris 4,685 to 4,840, Dusksong 3,603 to 3,669, Anara 3,867 to 3,860). The kills are
  shorter (Gharalis 178 to 170 s, Kathris 255 to 196, Dusksong 310 to 197, Anara 139 to 131) and the raids hold
  them differently: Kathris mostly on one tank now (no swap in the median kill, he melees 30 s of it), Dusksong's main
  tank from the pull (124 s, with a second tank for part of it), so her timers count from the pull and her Rupture
  starts 53 s in. Kathris's Shrouding Bolt still grows over the kill though its debuff falls off before the next bolt
  on a tank, on the raid's bolts as on the tanks': a growth by the cast. Its `stackMultiplier` (0.09 a landed bolt,
  fit to a tank's first six) stands in for it, at the new kills' rate (a bolt reaching a tank every 40.9 s, 26.8 s
  before). Dusksong's Shoot and Charged Shot and Anara's Starfall on the tank now take the logs' rates (the miner sees
  them). Anara's and Kathris's tank events with under 8 hits take the raid side's new damage (Lunar Fire, with no raid
  event, its old roll times 65/75, which its 2 new hits bear out). Gharalis hands over at no health threshold now
  (`handoffBelow` 0: the bench's tanks end his stretches as healthy as the logs' did, 0.91 against 0.86 the median,
  and a threshold only shortened the stretches), with his gaps' 90th percentile at 40 s for the logs' 42% of the kill
  in melee. Kathris keeps `tankSwapSeconds` 63, the hold in the 3 kills that swapped, to switch on the kill-long fight
  of stretches and gaps; every stretch goes to the main tank, as in the median kill. check_files: the non-tank sides
  within 1%, the tank sides within 2.1% (tools/encounters/README.md, after centring the melee roll on the median, a
  Boiling Scream hit on Gharalis's tank and a third Rupture bleed on Dusksong's).

**How a file is written** (`tools/encounters/from_logs.py --site forever`, README there): the melee as for the
Classic set below; each of the boss's abilities on the tank that the file keeps at the logs' rate (its hits or
ticks a minute of tanking, on a timer that lands as many over the file's fight on average) and, with 8 hits or
more, the logs' unmitigated damage; the logs' abilities on the tank the file leaves out spread over the kept
ones. What the files can't express is approximated and said in each file's `notes`:

- **Tank swaps** (until 2026-12-13; the tank bench now trades the boss between two tanks, [Tank
  swaps](#tank-swaps)): Gharalis's fight is one tank's stretch (his longest on one tank, median 25 s) from a full
  health bar. The first file held him for the main tank's whole time on him (63 s, the logs' median time on
  him a kill), which piles two or three bites and their bleeds on one tank that the game spreads over two or
  three. Kathris's is the main tank's time on him (63 s), his bolts at the logs' rate. Both set
  `tankSwapSeconds` (25 and 15 s), which the heal bench's tank role turns into two tanks.
- **Physical ticks go through armor** under Forever when a boss deals them (`SpellFlagArmoredTicks`, set on the
  files' ticking events): the logs' tanks kept 0.28 to 0.32 of the unmitigated amount of Vicious Bite's,
  Rupture's and Boiling Scream's ticks, and the raid 0.70 of Boiling Scream's, as of its hits (0.69). Classic's
  rule, that bleeds ignore armor, made these bleeds three times the logs' on a tank, and was most of the
  first files' tank deaths (calibration of 2026-12-13, below).
- **Timers count from the main tank's first swing** (`first_tanked_median` in the mined logs), where the tank
  bench's fight starts. Sylvestris Dusksong's Stormwraith comes about a minute into her pull, so counted from the
  pull her abilities started a minute late and came twice as often to fit their count.
- **Stacking bleeds** are one event a stack: Rupture is two (the logs' tanks carried about 1.6 stacks). Vicious
  Bite's bleed (20 ticks a second apart after each bite) is the bite's own (`dotMinDamage`), set by hand: 15 s
  in, then every 16.4 ± 3.3 s over the kill, held back in the gaps, the logs' 3.66 bites a minute of the main
  tanks' tanking. The miner's swing windows left out the bites within 2 s of a stretch's edge (87 of the 534
  ability hits on Gharalis's main tanks) and gave 2.68, which made the sim 8% light on him per tanking second
  (`EDGE_MS`, tools/warcraftlogs).
- **Shrouding Bolt's stacking damage taken** is a documented multiplier: the bolts land at the logs' tank bolts,
  about 2.4 times the bolts on the rest of the raid, the stack the real swaps left. Each landed bolt raises the next
  on that tank by 10% (`stackMultiplier`). In a gap a bolt goes to the tank with fewer stacks, ties to the one he
  last meleed (`inGapsFewestStacks`, 2026-12-14): the logs' gap bolts went to the tank with fewer 90 times and more
  47, and 56% of the tank bolts to the main tank, which the rule gives 53% of (73% when every gap bolt went to
  the tank he last meleed, which put 4.8 landed bolts a kill on the main tank against the logs' 3.5).
- **Anara's two halves** are mixed over the main tank's time on her, each ability at its rate.
- **Sylvestris Dusksong's own Shoot and Charged Shot** hit whoever holds her, the main tank once the Stormwraith is
  up: 110 of its 624 a second. The miner's boss abilities miss them (she isn't marked a boss), so they are set by
  hand as BossTarget events.
- The bosses keep the Classic files' level 63 and 805 attack power, and no creature type. Their armor is measured from the
  logs (R-ENC, 2026-12-21; the Classic files' 3,625 it replaced): the kept share of the main tanks' normal physical hits
  12 s or more into 5 Sunder Armor stacks (Faerie Fire and Curse of Recklessness one 505 slot), through the sim's
  A/(A+400+85x63): Gharalis 3,755 (phase 1 only: his later phase takes 1.2x), Dusksong 3,760, Kathris 3,740, Anara 3,010,
  each ±15 to 60 (kills' SE). `from_logs.py` keeps the template's `stats`, so a re-mine keeps them.

| Encounter | Melee before armor | Swing | Length | Healers × HPS, heal | Logs' tank DTPS (tanks) | Bench DTPS (warrior, paladin, bear, shaman Balanced, 200 iterations) | Death at the file's healing |
|---|---|---|---|---|---|---|---|
| Gharalis | 4,141 to 5,939 | 1.92 s | 25 ± 8 s, swaps every 25 s | 4 × 200, 3.5 s | 933 warriors, 972 druids | 705, 553, 1,024, 932 | 0%, 0.5%, 9%, 6% |
| Kathris | 4,485 to 4,864 | 2.13 s | 63 ± 31 s, swaps every 15 s | 4 × 212, 3.6 s | 584 | 618, 542, 774, 676 | 0%, 0%, 1%, 0% |
| Sylvestris Dusksong | 2,996 to 4,458 | 2.66 s | 240 ± 29 s | 5 × 170, 3.7 s | 624 (4 warriors, 2 paladins) | 611, 501, 700, 635 | 0%, 0%, 0.5%, 0% |
| Anara Chillwind | 3,569 to 4,821 | 2.21 s | 87 ± 18 s | 4 × 197, 3.1 s | 620 | 568, 492, 689, 611 | 0%, 0%, 4%, 0% |

**Calibration against the logs' deaths** (2026-12-13). The logs' main tanks died once in 6 Gharalis kills (a
druid, to a bite; Vicious Bite killed 3 tanks in 6 kills, about 1 in 16 stretches) and never on Sylvestris
Dusksong. The first files killed Dusksong's bear in 45% of fights and Gharalis's shaman in 60%: the bleeds
ignored armor, Dusksong's timers ran from the pull, and her Shoot and Charged Shot were missing (her tank DTPS
was right only by those errors cancelling). After the fixes the logs' kind of tank lives about as often as the
logs': Dusksong's warrior and paladin never die, Gharalis's bear dies in 9% of stretches. The bench's warrior
takes less than the logs' (its gear and avoidance are the preset's, above a December raid's), the bear about
the logs' druids.

### The Classic set (2026-11-02 to 2026-12-13)

**The seven** (2026-11-02): Magmadar, Golemagg, Ragnaros, Onyxia, Broodlord Lashlayer, Vaelastrasz and
Chromaggus, their tank side only, now in `tools/encounters/classic`. Forever's own raids had no logs yet, so
these were stand-ins.

**Their numbers are Warcraft Logs'** (2026-11-02). **Tanks were scored on the Anniversary realms' set**,
`tools/encounters/classic/` (the user, 2026-11-02). `tools/encounters/classic/sod/` is the same bosses from Season of
Discovery's Normal raids, first in the source order but tuned far above a pre-raid tank, kept to compare. From the logs: the boss's melee, his weapon damage abilities (Cleave,
Mortal Strike, Knock Away), the fight's length, Elemental Fire's rate and the healing on the main tank. The other abilities
keep the Classic Era client's spell data and the vmangos scripts' timers. `tools/encounters/from_logs.py`
writes them from what `wclcli.py tank` mined (`tools/encounters/logs/`, with each sample of fights), and
each file's `source`, `reports` and `warcraftLogs` say which kills.

- **What was checked first:** `wclcli.py tank` on real reports. The boss's damage comes back only with
  `hostilityType: Enemies` (133 events against none without, SoD Onyxia), and the main tank's events have
  `heal` events with `overheal` (130 of 136) and `absorbed` events.
- **The fights** are the newest public reports of each zone, not rankings: ranked fights are the fastest
  kills, and ranked reports from 2019 to 2024 are archived (their events need a paid account). Season of
  Discovery: 20 to 47 Normal kills a boss (2025 to 2026; Heroic and Mythic, the heat levels, hit up to 40%
  harder and are left out). Anniversary: 21 to 30 kills a boss from the realms' first months (Molten Core
  and Onyxia December 2024 to February 2025, Blackwing Lair March to July 2025), all 40 players.
- **The Anniversary logs are its Hardcore realms'** (Doomhowl, Soulseeker, the same raids). Its Normal
  and PvP realms weren't found through the API: `fresh` serves the Classic progression realms' reports
  (`tools/warcraftlogs/README.md`). Era wasn't needed, both sources having all seven, and TBC has none of them.
- **Everything is measured while the boss is on the main tank**: his swings on it no more than 6 s apart.
  Tank swaps, Onyxia's air phase and Ragnaros's knockbacks fall outside.
- **The melee** is the median normal hit's `unmitigatedAmount` (before armor and before the crit or
  crushing multiplier), with the spread of each hit over its own kill's median (about 0.8 to 1.2 of it, close
  to Classic's ±14%: across kills the raids' debuffs on the boss differ), an even roll of that width centred on the
  median (since client 1.60.1.71619, whose kills' lopsided spreads moved a roll centred on the percentiles 6 to 10%
  off the logs' damage). The swing gap is the mean while he's on
  the tank, parry haste and Frenzy in. Both are taken back through the debuffs the bench puts on him
  (`tankbench -boss-stats`: attack power 805 to 601, −37 a swing, attack speed 0.833), so under them he
  swings as in the logs. That assumes the logged raids had about the bench's debuffs.
- **Parry haste is off in these files** (`parryHaste: false`, 2026-11-04, tank_mechanics-20261104-3). The
  fitted gap already holds the logged tanks' parry haste, so the sim's own on top counted it twice (+5% DTPS on
  Chromaggus once the tank stood in front). The other choice, the boss's base gap with the sim's parry haste,
  needs how often the boss parried the logged tanks, and the mined logs hold only the boss's swings at the
  tank, not the tank's swings at him, so that base gap can't be fitted. The fitted gap with parry haste off
  gives every tank the logs' mean gap. What it loses: a tank the boss parries more or less often than the
  logged warriors doesn't swing him faster or slower. The bench's own default boss (no file) keeps Classic's
  parry haste.
- **The length** is the kills' median, except Onyxia and Ragnaros (the main tank's time on him a kill) and
  Vaelastrasz (his longest stretch on one tank, one tank's stint).
- **The healing** is the healers with 5% or more of the main tank's healing in the median kill, the
  healing it took from them with overheal and absorbs, and their heals and HoT ticks a second. The tank's own
  heals are left out (Season of Discovery's main tanks were mostly druids, warlocks and paladins, the
  Anniversary's warriors).
- **Golemagg's Double Attack** goes: its swings log as white swings, so they're in the swing rate.
  **Elemental Fire** comes at the logs' rate: 18.9 a minute on the Anniversary realms (3 of 4 swings, the
  client's proc on landed hits), 5.5 in Season of Discovery's Normal.

| Encounter | Melee before armor | Swing | Length | Healers × HPS, heal | SoD | Anniversary |
|---|---|---|---|---|---|---|
| Magmadar | 1,902 to 2,699 / 1,541 to 2,441 | 1.37 / 1.38 s | 29 / 53 s | 3 × 374, 1.8 s / 8 × 258, 3.1 s | 20 players | 40 |
| Golemagg | 1,441 to 2,147 / 1,744 to 2,914 | 1.70 / 1.45 s | 27 / 56 s | 3 × 445, 1.5 s / 7 × 258, 3.2 s | | |
| Ragnaros | 1,918 to 2,879 / 1,626 to 2,671 | 2.70 / 2.40 s | 64 / 71 s | 3 × 383, 2.1 s / 6 × 285, 2.9 s | | |
| Onyxia | 3,029 to 4,428 / 1,309 to 2,166 | 2.22 / 1.92 s | 124 / 35 s | 3 × 307, 2.3 s / 8 × 174, 4.5 s | 40 | 40 |
| Broodlord | 3,096 to 4,652 / 2,042 to 3,195 | 1.74 / 1.78 s | 97 / 41 s | 4 × 485, 1.5 s / 8 × 300, 3.0 s | 20 and 40 | 40 |
| Vaelastrasz | 4,417 to 6,681 / 3,325 to 4,705 | 2.56 / 2.64 s | 25 / 17 s | 3 × 1,098, 1.1 s / 6 × 714, 1.8 s | 20 | 40 |
| Chromaggus | 4,237 to 6,071 / 2,513 to 4,161 | 1.16 / 1.37 s | 218 / 115 s | 4 × 424, 1.7 s / 8 × 303, 3.1 s | 20 and 40 | 40 |

(Season of Discovery / Anniversary.) Broodlord's Mortal Strike is 16,110 to 26,548 before armor in Season
of Discovery and 10,784 to 15,905 on the Anniversary realms. Raids heal their main tank at 2 to 4 times its
damage taken, with 60 to 80% overheal (Season of Discovery up to 90%).

**What it shows:**

- **Season of Discovery's Molten Core is near Classic's; its Onyxia and Blackwing Lair aren't.** Its Normal Molten
  Core hits like the Anniversary's (and vmangos's). Its Onyxia hits twice as hard, and its Blackwing Lair 1.4 to 1.6
  times, tuned for its own players: at Onyxia, Broodlord and Chromaggus its main tanks took 460 to 800 damage a second
  where ours take 920 to 1,380.
- **vmangos's melee was about right**, Broodlord's too: the 0.6 of vmangos the file took from players' reports
  was low (the Anniversary's 2,042 to 3,195 against vmangos's 2,746 to 3,640 before debuffs).
- **Classic raids' healing is many healers on slow heals**: 6 to 8 healers with 5% or more, a heal every 0.3 to 0.6 s
  in all. Season of Discovery's is 3 or 4 healers on fast heals.

**The bench on them** (1,000 iterations, the two Valor-geared builds, healing needed at 5% deaths, the death
chance at the file's healing):

| Encounter | Warrior TPS | DTPS | Healing needed | Death | Paladin TPS | DTPS | Healing needed | Death |
|---|---|---|---|---|---|---|---|---|
| Magmadar (SoD) | 1199 | 470 | 385 | 0% | 627 | 520 | 448 | 0% |
| Golemagg (SoD) | 1111 | 294 | 155 | 0% | 583 | 335 | 203 | 0% |
| Ragnaros (SoD) | 1142 | 695 | 1013 | 1.9% | 498 | 744 | 1150 | 5.1% |
| Onyxia (SoD) | 1271 | 917 | 1471 | 88% | 620 | 984 | 1605 | 98% |
| Broodlord (SoD) | 1255 | 932 | none works (floor 87%) | 92% | 605 | 1022 | none works (floor 92%) | 96% |
| Vaelastrasz (SoD) | 1237 | 1584 | 2747 | 3.2% | 568 | 1683 | 4324 | 7.1% |
| Chromaggus (SoD) | 1283 | 1271 | 2124 | 47% | 639 | 1381 | 2387 | 73% |
| Magmadar (Anniversary) | 1176 | 402 | 372 | 0% | 614 | 450 | 421 | 0% |
| Golemagg (Anniversary) | 1190 | 441 | 427 | 0% | 601 | 494 | 484 | 0% |
| Ragnaros (Anniversary) | 1223 | 1219 | 2761 | 31% | 520 | 1265 | 2961 | 40% |
| Onyxia (Anniversary) | 1209 | 538 | 556 | 0% | 663 | 569 | 587 | 0% |
| Broodlord (Anniversary) | 1196 | 606 | 3519 (floor 4.5%) | 6.5% | 595 | 666 | 2541 (floor 3.8%) | 5.5% |
| Vaelastrasz (Anniversary) | 1219 | 1171 | 1528 | 0% | 563 | 1244 | 1635 | 0% |
| Chromaggus (Anniversary) | 1261 | 718 | 905 | 0% | 611 | 791 | 1006 | 0% |

- **Season of Discovery's Broodlord is a one-shot** for a pre-raid tank (7,000 health): his Mortal Strike lands for
  7,000 to 11,500 through 56% armor. Its Onyxia and Chromaggus kill at the healing their raids gave their own,
  sturdier tanks. Scoring Forever's pre-raid tanks on them mostly measures that gap, so **tanks are scored on the
  Anniversary realms' set** (the user, 2026-11-02).
- **Healing needed under the damage taken** (Golemagg, Magmadar) is the short fights: a 27 s kill takes about a
  quarter of a tank's health from its own pool.
- **Ragnaros on the Anniversary realms** needs 2.3 times the damage taken, and its tanks took 725 a second where
  ours take 1,219: theirs wore fire resistance, which resists most of Elemental Fire (its ticks landed for 135 of 600).
- **Broodlord's Mortal Strike** puts the death floor near 5% on the Anniversary realms (11,000 to 16,000 before
  armor), so healing needed there is unstable (its error is unbounded): a 7,000 health tank is near the line.

**From the logs:** `tools/warcraftlogs/wclcli.py tank` reads, per encounter, the boss's swings and abilities
on the main tank, the tank's damage taken a second, and its healing taken (effective, overheal, absorbs,
heals a second, healers, top heal spells). It needs a Warcraft Logs API client, on the user's machine or as
`WCL_CLIENT_ID` and `WCL_CLIENT_SECRET` in a cloud environment. `tools/warcraftlogs/README.md` has where each
realm's logs are.

## What tanks gear for

From the Classic, TBC and Season of Discovery tanking guides and wowsims' code (sources at the end), and
what our engine does under Forever. Chances are against a level 63 boss.

| Threshold | Classic | What it means | Forever in our sim |
|---|---|---|---|
| Crit immune | 440 Defense (5.6% crit, 0.04% a point) | crits do double damage, the main spike | **the same against a raid boss** (the logs, see below); 315 with `forever_crit` (the normal mobs' 0.6%) |
| Uncrushable | miss + dodge + parry + block ≥ 102.4% on the sheet | a crushing blow does 150%, 15% of swings | the same: the sheet's coverage plus the boss's crit at 100% (our chances already take off the 0.6% a stat for the level gap) |
| Crush chance | 15% from a boss 3 levels up, none from 60 to 62 | | 15% at +3, none below |
| Armor cap | 75% at 17,265 armor | A / (A + 400 + 85 × 63) | the same, capped since 2026-11-02 |
| Hit cap (threat) | 9% special at 300 skill | | **8%**, Forever has no hit suppression |
| Boss dodge, parry | 6.5% and 14% from the front at 300 skill | lost threat, parry haste | from our attack table, on the sheet |
| Effective health | health / (1 − armor reduction) | how much raw damage from full | the same, with damage taken modifiers |

Tanks wear a threat set, a mitigation set or a mix, by fight. The "440 Defense is mandatory" view is
considered disproven for Classic: most raid tanks wore hybrids. A bear can't block or parry, so it can never
be uncrushable and leans on armor and health. TBC's own caps (490 Defense, expertise) don't apply here.

**They shift by encounter.** The sheet reads the boss from the encounter, so all of them move with it:

- **Boss level:** crit and each avoidance move 0.2% a level, and crushing blows need +3.
- **Boss school:** magic damage ignores armor and avoidance. Under Forever resistance takes R / (R + 9 × 63)
  on average with no cap (35.7% at 315), and a DoT's tick meets a tenth of it (`foreverAverageResist`).
  Classic's was R / (5 × 63) × 0.75, capped at 75% at 315. Ragnaros' main tank wore fire resistance.
- **More attackers:** each swing rolls on its own, and they use up Shield Block's and Holy Shield's
  charges faster.
- **A dual wielding boss** misses its white swings 19% more, not its abilities.
- **Swing speed and damage** don't move the caps. They move the spikes, the TMI and the chance of death.

### Forever's boss crit

**Settled 2026-12-21 for raid bosses: a level 63 boss's white swing crits a player at Classic's rate, 5.6% less
0.04% a Defense point past 300**, on the table in Classic's order (miss, dodge, parry, block, crit, crush, hit),
so 440 Defense stops it (`sim/core/target.go`, `newWeaponAttackTable`). The boss's melee abilities don't crit at all.

**Every Forever mob crits at Classic's rate since 2026-12-02, at any level, world mobs too** (`ForeverDec2MobCrit`,
`sim/core/forever_dates.go`). The user's own logs (60,710 mob swings on their characters, checked 2026-12-21) show a
server change, not a rule by zone or classification: before about 12:30 on 2026-12-02 world and dungeon mobs alike
almost never crit (144 crits where Classic's rate expects about 1,700), and from then on world mobs, dungeon mobs
and elites all crit at about Classic's rate (world mobs 5 or more levels under us 4.66%, 202 in 4,338; dungeon
elites 4.3 to 4.9%). Warcraft Logs' December raids and dungeons agree (below, and Elites and dungeon bosses). Before
that day the sim gives every mob the old rule, 0.2% a level above us and no 5% base (`FOREVER_DATE=2026-12-01`),
raid bosses included, which nothing measured then. A mob under 63's melee abilities crit on its white swing's table
(not measured). The four bosses' fights don't move: their adds' hits are the boss's own events (`raid_damage`,
level 63). The same logs show crushing blows nearly gone after 2026-12-02 (558 before, 4 after), which nothing
explains yet: Warcraft Logs' raid bosses still crush tanks at the sim's rate, so the sim's crush is unchanged.

**The measurement** (Warcraft Logs, Forever's Hyjal Summit kills, 149 tank kills, 6,466 white swings on the tanks,
`tools/warcraftlogs/wcltanks.py avoid`; the tank compare of 2026-12-21):

| Class | Swings | Crit taken | Classic's rule at the tanks' own Defense | Why it's lower than the sheet |
|---|---|---|---|---|
| Druid | 1,510 | 3.11% ± 0.45 | 3.03% | it isn't: coverage is about 35%, nothing pushes crits off |
| Paladin | 1,576 | 1.52% ± 0.31 | 1.22% (mean Defense 410) | it isn't: miss, dodge, parry and block reach about 68% even with Holy Shield |
| Warrior | 3,380 | 0.62% ± 0.14 | 2.78% on the sheet | Shield Block: with it up block is about 87%, the table is full and crit, crush and hit go. The warriors crush 3.4%, so the table is full about 23% of the time: 0.23 × 2.79% = 0.64% |

Paladins by Defense: 2.96% at 350 to 399 (Classic 2.20%), 0.61% at 400 to 439 (0.74%), 0 of 378 at 440 and
over. Leaving out the two bosses that fit worst: druids 3.3% (Classic 2.94%), paladins 1.8% (1.06%), warriors
0.5%. Forever's normal-mob rule, which the sim used before (0.6% at 300 Defense, none from 315), gives 0 for all
three, and every tank in the logs has 330 to 445 Defense: it's ruled out for raid bosses (p about 0).

**Why the leveling logs disagree.** Normal mobs 1 to 5 levels over us crit 4 times in 745 swings (0.54%,
notes.md, how often mobs crit us), where Classic gives about 5.6%. Raid bosses 3 levels over crit at Classic's
rate. The same level gap gets two rates. It was a server change on 2026-12-02 (above): the leveling logs are
from October and November, the raid logs from December.

**The boss's melee abilities don't crit.** Its dodgeable abilities on the same kills (Rupture, Vicious Bite,
Gruesome Wail, Putrid Strike, Mournful Blow, Maul, Rake, Ferocious Bite, Pierce Armor, Rip) hit players about
2,400 times (597 on the tanks, about 1,800 on others at about 300 Defense) with no crit, where Classic's table
gives about 110 and the normal-mob rule about 10. The earlier count on the 52 full profiles (0 in about 300) was
weak on its own; together they rule a crit out. So under Forever a level 63 boss's melee ability
(`RaidDamageEvent.melee`, `OutcomeEnemyMeleeSpecial`, `foreverSpecialCrits`) never crits; a lower mob's keeps its
white swing's rule. Its spells never crit either (about 800 in the profiles), as the sim has them.

**What it changes.** Crit immunity costs 140 Defense again, not 15. A bear or Warden can't push crits off, so
every point to 440 is worth something to them again; a warrior pushes crits off in Shield Block and a paladin
partly in Holy Shield, so it's worth less there. The bench's old-rule comparison (12 presets, 4 bosses, 1,000
fights) had every preset losing (Warden Balanced −75, Max survival −129; bear Max survival −63; plate −8 to −20)
with no change in order at the shipped gear, but the presets were searched with Defense worth about nothing past
315, so their gear and talent searches need running again.

**Both rules can still be run.** A target's `forever_crit` (`proto/common.proto`, Target) gives any mob the rule
before 2026-12-02 on any day; on a level 63 boss that's its white swings' and its abilities' old crit, as the sim
had it before the logs, and the bench's `-forever-crit` sets it. `classic_crit` gives Classic's rate at any level, the abilities included, and wins
over `forever_crit`.

### Elites and dungeon bosses (logs, 2026-12-21)

**Every mob in a raid or a dungeon crits at Classic's rate, at any level and size, and Forever's rule as the
sim has it is out for all of them.** `tools/warcraftlogs/wcltrash.py` counted the white swings on level 60
players in 14 Hyjal reports (their trash and boss-fight adds; the reports of `wcltanks.py avoid`) and in about
30 runs of the level 55-60 dungeons (Stratholme, Scholomance, Upper and Lower Blackrock Spire, Dire Maul,
Blackrock Depths, Blackmaw Hold; December 2026). Each NPC's level comes from the log (the players' swings with
includeResources carry it, and their glancing fits it: 11, 23, 34% at 60, 61, 62). Each tank's Defense comes from
its own gear and talents (wclsim -tank-requests, then tankbench -dump's sheet); non-tanks count as Defense 300.
Expected crits are each swing's chance summed, for a table that isn't full:

| Attacker | Defender | Swings | Crits | Rate (95%) | Classic expects | Forever expects |
|---|---|---|---|---|---|---|
| Raid trash, elite (61-62) | druid tanks | 4,520 | 124 | 2.7% (2.3-3.3) | 122 | 0.9 |
| Raid trash, elite (61-62) | every tank | 24,764 | 426 | 1.7% (1.6-1.9) | 618 | 3.0 |
| Raid trash, elite (61-62) | non-tanks | 610 | 24 | 3.9% (2.7-5.8) | 32 | 1.3 |
| Boss-fight adds (60-63) | every tank | 16,214 | 386 | 2.4% (2.2-2.6) | 520 | 16 |
| Boss-fight adds (60-63) | non-tanks | 975 | 40 | 4.1% (3.0-5.5) | 52 | 3.5 |
| Dungeon bosses (58-63) | every tank | 2,317 | 58 | 2.5% (1.9-3.2) | 74 | 0.2 |
| Dungeon elites (15k+ health) | every tank | 13,890 | 261 | 1.9% (1.7-2.1) | 341 | 0.6 |
| Dungeon elites (15k+ health) | non-tanks | 568 | 22 | 3.9% (2.6-5.8) | 28 | 0 |
| Dungeon mobs under 15k health | every tank | 17,383 | 487 | 2.8% (2.6-3.1) | 528 | 0 |
| Dungeon mobs under 6k health (whelps, students) | every tank | 5,736 | 166 | 2.9% (2.5-3.4) | 167 | 0 |

- **Druids fit Classic's rule** (124 crits against 122 on raid elites). Warriors and paladins fall short of it, as on raid bosses, because Shield Block and
  Holy Shield fill the table and push crits off it.
- **Druids fit it in dungeons too:** 147 crits against Classic's 150 from mobs at their level or 1 to 3 under.
- **The level gap doesn't switch it off.** Mobs 1 to 5 levels under a level 60 player still crit at Classic's
  rate (`5% + 0.04% x (skill - Defense)`), where Forever's rule gives none below our level.
- **Classification doesn't either.** Mobs of normal size (3-6k health) in a dungeon crit like the elites.
- **Players under 60 in dungeons take it too:** tank class players at levels 10-39 took 315 crits in 8,002 swings
  (Classic 315, Forever 4). Levels 40-49 took fewer (10 in 1,778, Classic 37), still far over Forever's 0.

**The open question is the open world.** The user's leveling logs (notes.md, how often mobs crit us) saw almost
no crits from world mobs (0.2-0.4% at or below our level in 13,474 swings, 4 in 745 from 1 to 5 levels over),
where these dungeon mobs crit at 2-5%. So the server seems to give instanced mobs Classic's rule and world mobs
Forever's, or it changed between those logs (October and November) and these (December). Warcraft Logs has no
open-world reports to tell them apart. A level 60 log of world mobs (the user's machine, `logcheck -mobs`) would.

**Settled by the user's logs (2026-12-21):** it was a server change on 2026-12-02, world mobs included (Forever's
boss crit, above). The sim gives every Forever mob Classic's crit from that day.

## The tank sheet

`UnitMetrics.tank_sheet`, for a player the boss attacks (`sim/core/tank_sheet.go`). It's taken once, as the
first iteration's prepull starts: permanent buffs and consumables on, no cooldowns or procs. It uses the
same attack table the boss's swings roll on.

- **The boss's swing at us**, on its one roll table in order: miss, dodge, parry, block, crit, crush, hit
- **Defense**, and the Defense at which crits stop
- **Coverage**: miss, dodge, parry and block added up, and the **crush gap** still needed to push crushing
  blows off the table (1 less the crit and the coverage, since crit sits before crush on the table)
- **Armor** and its reduction, **block value**, **health**, **effective health**
- **The biggest hit**: the boss's biggest white swing on us (the top of its damage range with its flat weapon
  damage, a crit if it can crit us, else a crushing blow, through armor and our flat and multiplied damage
  taken). Its abilities aren't in it: a one-shot from one shows in the bench's death floor.
- **Our side**, which sets threat: our special attacks' miss, the boss's dodge and parry from the front,
  our spells' miss

What the fight did with Shield Block and Holy Shield shows in the boss's swing outcomes instead, which the
bench reads from the boss's action metrics ("Took").

## The bench

`tools/tankbench` sims tank requests (`tools/tankbench/req/*.json`, the DPS Report's request format with
the tank as the first player) against a boss attacking the tank, with a stand-in healer:

```bash
go run -tags=with_db ./tools/tankbench -iters 3000 tools/tankbench/req/*.json
```

- **The boss** is the request's, the report's Level 60 boss by default (level 63, 2.0 s swing, about 3,975
  to 4,975 before armor with its 805 attack power), or an encounter's (`-encounter`). `-boss-level` and
  `-boss-damage` change it, `-dur` the fight length.
- **The stand-in healer** is the engine's healing model (below), at `-hps` (default 600) every `-cadence`
  seconds (2 ± `-cadence-variation` 1), or the encounter's healers (`-healers`, `-healer-hps`, `-heal-cast`),
  whose variation is half their cadence. It's the same trick as the raid sim's 700 TPS tank.
- **A boss that trades tanks** (its `tankSwapSeconds`) trades with a virtual partner that mirrors the tank, or with
  a simmed copy of it under `-simmed-partner` ([Tank swaps](#tank-swaps)).
- **The healing model** every caller hands the engine (tankbench, rotopt and abtest's `MakeTank`) is
  `Encounter.HealingModel`: the healer flags' model plus the encounter's `reactiveHealing` rates. Until 2026-12-14
  rotopt and abtest left the rates out, so their handoffs and badge deaths ran on the flat HPS.
- **It prints** the objective at each setup (Max threat, Balanced, Max survival, Max DPS; `tankscore.Setups`) on the goals
  its class uses ([Own damage and floors](#own-damage-and-floors-2027-01-02); `-` for a setup the class doesn't have, and
  the last column names the goals), SafeDPS (its 5th percentile, and its mean), healing needed at
  `-death` (5%) and the death floor, all from the one sim, then TPS, DPS, DTPS, TMI (`-tmi-window` 6 s), the chance
  of death (at the encounter's `reactiveHealing` when it has it, else at the flat HPS), the sheet,
  and how the boss's swings landed over the fight. `-actions` adds threat by ability, `-bisect` checks the
  replay's healing needed by bisection over whole sims (about 10 more a build), `-forever-crit` gives the
  boss the normal mobs' crit (the sim's rule before the logs), and `-dps-start`, `-dps-threat`, `-threat-members` (2, `tankscore.ThreatMembers`),
  `-dps-slot` (1,030, `tankscore.DpsSlot`), `-healer-each` (600, `tankscore.HealerHPS`) and `-threat-curve` (on:
  `tankscore.ThreatNeeds`; off counts all of SafeDPS) set the objective; `-hps`, the stand-in healer without an
  encounter, defaults to HealerHPS. `-gaps` prints
  every two builds' paired gap at each setup (builds named for it, on the same goals), with `-labeled` so they
  share their fights: the report's gaps.

### The stand-in healer

**One stream of heals, not healers** (`applyHealingModel`, `sim/core/health.go`, from wowsims):

- A heal lands every cadence seconds on average. With a variation, each gap is drawn from two even spreads
  either side of the cadence (2 ± 1 s: anywhere from 1 to 3 s).
- **Each heal is the HPS times the time since the last one.** A long gap gets a big heal, so the healing per
  second is exact and only its timing is lumpy.
- Healing over the tank's max health is lost. Healing taken modifiers apply.
- **Approximated:** separate healers, cast times and heal sizes, as one stream whose heals are one healer's
  heal (an encounter's healers).
- **Not modelled:** crits, shields, reacting to the tank's health (a healer who sees a big hit casts a fast
  heal), healers going out of mana. The heal comes whatever the tank's health, and stops for nothing.

**What real raids look like:** wowsims/forever's Classic Era Molten Core logs put the main tank's incoming
healing at 2.4 times its damage taken, overhealing included, in heals about 0.3 s apart, 1.5% of it absorbs
(their Protection warrior's `OtherDefaults`). So a real main tank is healed by several healers at once, far
above its DTPS, and dies to a burst between heals rather than to running short on healing.

**The real healers come from the healing sim** ([healing_sim.md](healing_sim.md)): each healer's own spells,
cast times, mana, shields and targets. Until then the stream is what scores tanks, and healing needed reads
as "how much a steady healer would need", not as a healer comp.

**First numbers** (2026-11-02, 2,000 iterations, 180 s, 600 HPS, Forever's boss crit). Both builds wear the Classic Valor set,
Mirah's Song and Draconian Deflector (`ui/tank_warrior/gear_sets/p0.bis_sword_board`, no neck, back, rings
or trinkets), so these test the sim, not the classes:

| Build | TPS | DTPS | TMI | Death | EH | Coverage | Crush gap | Took: blocked | crushed |
|---|---|---|---|---|---|---|---|---|---|
| Protection warrior | 1137 | 431 | 51 | 0% | 18,048 | 46.6% | 53.4% | 59% | 1.4% |
| Protection paladin | 501 | 497 | 61 | 8.6% | 18,389 | 36.7% | 63.3% | 23% | 12.3% |

Shield Block keeps the warrior nearly uncrushable (2 blocks over 7 s on a 5 s cooldown). The paladin's
Holy Shield was down most of the fight because its rotation was stale (fixed 2026-11-03, [Rules audit](#rules-audit)); these numbers are from before.

**The chance of death is a cliff at the tank's DTPS.** The warrior dies in 98% of fights at 350 HPS, 65% at
425, 12% at 500 and none at 600. The paladin goes from 100% at 350 to 9% at 600. So one healer number mostly
says where the cliff falls, and a small change in DTPS swings the result.

## Scoring survival

**Healing needed** (the user's ruling): the stand-in healer's HPS at which the tank dies in 5% of fights. On a boss
with the logs' reactive rates it has their shape since 2026-12-14 ([On the reactive shape](#healing-needed-on-the-reactive-shape)).
It's one number per build that doesn't depend on picking a healer, and it counts both damage taken and
spikes (a spiky build needs more healing to stay at 5%). TMI and DTPS stay next to it. It comes from a
replay of each iteration (see [The optimizer's objective](#the-optimizers-objective)), checked against the
first version's bisection over whole sims: 611 against 611 for the paladin and 578 against 581 for the
warrior at Onyxia, within the bisection's step.

**Sometimes no healing is enough.** A tank one swing can kill from full, or one a burst kills between two
heals, dies whatever the healing. So the bench also reports:

- **The biggest hit** (the sheet's) and how many of them the tank's health takes. Under 1 is a one-shot.
- **The death floor**: the share of iterations the tank dies in even when every heal tops it off, so only
  damage between two heals kills it. Over 5%, healing needed is "none works", and the build isn't viable
  against that boss with that healer cadence.

The floor depends on the cadence. With 0.3 s heals it's lower than with 2 s heals, so the cadence is part of
the scoring setup and stays fixed across builds.

**The first numbers** (1,000 iterations, the builds above):

| Build | Boss crit | DTPS | Healing needed | Death floor | Biggest hit | Hits to kill |
|---|---|---|---|---|---|---|
| Protection warrior | Forever's | 431 | 515 (1.20× DTPS) | 0% | 2,777 (a crushing blow) | 2.5 |
| Protection paladin | Forever's | 497 | 617 (1.24×) | 0% | 2,697 | 2.6 |
| Protection warrior | Classic's | 433 | 527 (1.22×) | 0% | 3,703 (a crit) | 1.9 |
| Protection paladin | Classic's | 518 | 696 (1.34×) | 0% | 3,596 | 1.9 |

Classic's crit costs the paladin far more than the warrior, since Shield Block pushes most crits off the
warrior's table and the paladin's Holy Shield is down most of the fight.

## The optimizer's objective

From a metrics review (2026-11-02, a subagent that read the bench and measured its noise), adopted by the
user as proposed the same day, and built.

**Score = 0.5 × (threat members × f(SafeDPS) − w × DPS slot × healing needed / HealerHPS)**. The bracket is
raid DPS, and the 0.5 (`tankscore.ScoreScale`, [The scale](#the-scale)) turns it into score points, with
f(x) = E[min(x, D)], D the threat the hungriest DPS members need ([The threat curve](#the-threat-curve)), 2 threat
members (`tankscore.ThreatMembers`), a 1,030 DPS slot (`tankscore.DpsSlot`: the DPS Report's median DPS over its 37
presets, 1,026 in run 20261213-27010c8, since 2026-12-14; a guessed 900 before), HealerHPS 600, and SafeDPS its 5th percentile over the fights (f since 2026-12-14, before it
N × (1 + ln(x/N)) past N = 1,150 for a day and min(x, 1,150) before that; the rest since 2026-12-13, [The revision of 2026-12-13](#the-revision-of-2026-12-13); before it, SafeDPS's mean with
no ceiling, over each encounter's `hpsEach`). Only gaps between two scores mean anything.

- **Healing needed stays the survival number.** DTPS gives Stamina no value, effective health ignores
  avoidance, TMI is a stand-in for what healing needed measures directly, and the chance of death at the
  encounter's own healing is a cliff (mostly 0% or near 100%) with little slope for a search to follow.
- **Computed by replay, not bisection.** Without `track_health` the damage and the heal times don't depend
  on the HPS, only the heal sizes do. So one sim can record each iteration's damage and heal gaps and find
  the least HPS that iteration lives through. Healing needed is then a percentile of those, with no rounding
  step and with a standard error for the search's noise test, at a tenth of the cost. Measured: the
  bisection's step (1% of DTPS, 4.3 HPS for the warrior) is bigger than the sims' own noise (about 2.4 HPS
  over 6 seeds of 1,000 iterations). It's exact only while nothing reads the tank's health (health-based
  defensives and potions), which a scoring run turns off; the replay presses the emergency buttons itself
  ([Emergency buttons](#emergency-buttons-2026-12-21)).
- **SafeDPS for threat:** the steady DPS a reference DPS member can do without passing the tank at any
  moment of the fight: each iteration's lowest ratio, and over the iterations their 5th percentile (their mean
  until 2026-12-13). Passes come in the first
  seconds ([raid_sim.md](raid_sim.md), Threat), which fight TPS hides, and a threat drop shows as a dip.
  Fight TPS stays as a column.
- **Both in raid DPS:** a healer on the tank costs one DPS slot, and SafeDPS frees the DPS of the members
  close to the tank's threat (2 or 3). So w = 1 means one more healer costs one DPS player, which holds
  across bosses and gear. Presets: Max threat w = 1/3, Balanced 1, Max survival 3.
- **Every tank but the Warden counts its own DPS too**, with floors on survival and threat
  ([Own damage and floors](#own-damage-and-floors-2027-01-02)).
- **One hard reject:** a death floor over 5% (no healing saves it). Deaths at the encounter's own healing don't
  enter the score (no death chance floor, the user's ruling); the report marks a preset that dies in over 5% of
  fights there.
- **The sheet's thresholds report and explain, they aren't scored.** Their effect is already in the
  outcomes. Since 2026-12-21 the boss crits at Classic's rate, so a 440 Defense build counts in the outcomes.
  `-forever-crit` gives the old rule to compare with.

**How it's built:**

- **The engine** (`sim/core/tank_score.go`): a player with `tank_scoring` (`proto/common.proto`) and the
  stand-in healer records each iteration's damage taken and heals, and at its end replays them to find the
  least stand-in HPS the iteration lives through (+Inf when none does). It also follows the tank's threat on
  the boss for SafeDPS: the reference member starts 2 s after the pull, makes 1 threat a point of damage
  (Forever removed Salvation, which made it 0.7) and pulls at 110%, all settable. Both land in `UnitMetrics.tank_score`, and
  `core.TankScoreSummary` turns the list into healing needed at a death share, its standard error (from the
  order statistics) and the death floor. A test checks that the replay agrees with the run itself: the
  iterations the run died in are exactly those whose least HPS is over the healer's.
- **The objective** (`tools/tankscore`): the encounter files, setting a request up as a tank, and the score
  with its standard error, shared by the bench and rotopt. A build no healing saves at 5% scores far below
  any other (−1,000,000, lower the more often it dies), so a search still climbs out of it.
- **rotopt** `-tank` with a preset of `tankscore.AllGoals` or `Presets` (or a weight) scores the player as a tank in place of
  DPS, so every search (rotation knobs, gear, talents) maximizes it, against `-tank-encounter` (whose fight
  length is the default `-durs`) or a 600 HPS healer (`-tank-hps`, HealerHPS). `-tank-threat-members`,
  `-tank-dps-slot` and `-tank-death` set the rest, defaulting to tankscore's constants. Those constants are the one
  source of the objective's numbers: tankbench's and rotopt's flags and abtest take them, the DPS Report's tank side
  reads them from the package's source (bench_races.py `go_consts`) and fills its Method text with them
  (tankheal.py `objective_text`).

**First search** (2026-11-02): rotopt's talent search on the warrior at Broodlord, Balanced, 600 iterations a
candidate and 3,000 to confirm (248 sims). It kept the build. Its best swap, Improved Thunder Clap's 3 points
into Cruelty for more threat (SafeDPS 1,487 to 1,517), gained 73 ± 43, short of the search's two standard
errors. **Healing needed is noisy where one ability makes the bad fights**: ±15 HPS at 3,000 iterations at
Broodlord (Mortal Strike's healing cut), against ±3 at Onyxia. Two candidates share the random seed, so their
difference is far less noisy than the two errors added up, which is what the search's test assumed.

**The paired test** (2026-11-02): every rotopt search (knobs, talents, gear, enchants) now tests a tank
candidate's gain against the error of its difference from the best, iteration by iteration
(`tankscore.PairedDiff`). Two runs share their seed and iterations, and the engine keeps each iteration's
SafeDPS and least HPS in seed order (`TankScore.safe_dps_each`, `survive_hps`), so iteration k of two runs had
the same rolls up to where the builds differ. The error is a bootstrap: 400 resamples of the iterations, the same
ones for both runs. It falls back to the two errors added up when the runs don't pair, over several fight
lengths, or near the death floor (more than a tenth of the resamples with no healing that saves the tank).
Checked against the real spread of the difference over 10 seeds (1,000 iterations, the warrior, the Anniversary
files):

| Encounter | Builds | Spread over seeds | Paired error | Errors added up |
|---|---|---|---|---|
| Onyxia | without Strength of Earth Totem | 0.7 | 1.2 | 57.8 |
| Chromaggus | without Strength of Earth Totem | 0.5 | 0.8 | 34.9 |
| Onyxia | without Power Word: Fortitude | 12.9 | 20.4 | 57.1 |
| Chromaggus | without Power Word: Fortitude | 22.5 | 19.4 | 39.9 |

So the search's noise drops 2 to 50 times, least where survival moves. At Broodlord the pre-raid warrior sits on
the death floor (4.5%), where healing needed has no finite error and nothing pairs: a search there needs a
sturdier tank or more healing.

**Seeds** (2026-11-04, finding tank_rotations-20261104-13): the engine runs iteration i on seed + i, so seeds 1
and 2 would share all but one iteration. The tank tools (tankbench, abtest and rotopt's tank runs, all with
`-seed`, default 1) space the seeds a billion apart (`tankscore.Seed`: start at 1 + (seed − 1) × 10⁹), so different
`-seed` values run disjoint iterations for any count under a billion, and the default seed 1 still starts at 1, so
numbers benched before stand; the DPS sims keep the plain seed. One seed at 3,000 and at 10,000 iterations still shares the first
3,000, so confirm a search's result on a different seed. **Each boss runs its own iterations** (2026-12-14,
`tankscore.BossSeed`): the seed's window moves by a slot of a million iterations picked from the boss's name
(FNV-1a, 1,000 slots; `TestBossSlotsDistinct` checks the encounter files' bosses each get their own), the same for
every preset and in every tool (tankbench, its `-first-seed`, rotopt, abtest, the report), so presets pair on a boss
and the bosses' scores are independent. When every boss ran the same iterations, their scores correlated and the
four-boss mean's error came out about 1.2 times the independent one, which the tools made up for with factors
(`SharedSeedSD` 1.25, `SharedSeedGapSD` 1.4); they are gone (Noise, below).

**First search with it** (2026-11-02): the warrior's talent search at Chromaggus (Anniversary), Balanced, 600
iterations a candidate and 3,000 to confirm (789 sims, 73 s). It took Improved Thunder Clap's 3 points into Cruelty
(+66, noise 8: the swap the Broodlord search couldn't tell from noise), then Improved Shield Wall's 2 (+22, noise
7.7), to `35-05-251530120331201351`. **Both moves are the sim's gaps, not findings yet**: the bench's requests give
the boss Improved Thunder Clap as a raid debuff whatever the tank takes, and a scoring run has no health-based
defensives, so Shield Wall and Last Stand can't pay. Many talents score exactly the same (Iron Will, Lingering
Rage, Booming Voice), the sim not reading them. So the rules audit (Next steps, 1) comes before the presets'
searches: the debuffs a tank brings itself have to come from its own talents.

Not modelled yet, which the score would reward once it is: threat drops from boss abilities (Knock Away),
and a tank's own health-based effects, which the replay can't follow (health potions, defensives at a health
share, APL conditions on health). A scoring run leaves those out.

### The revision of 2026-12-13

The tank score audit (2026-12-13: a design auditor recomputed the rankings from the shipped data under other
choices, an implementation auditor read the bench and the report) found the objective's parts measured against
different things, and the main session ruled each fix:

- **One healer price on every boss** (`tankscore.HealerHPS`, 600). Healing needed was divided by each encounter's
  `hpsEach` (170 to 212), the logs' healing on the tank split over however many healers had 5% of it: a headcount,
  not what a healer can do, so the same HPS cost 25% more on Dusksong than on Kathris. The price is now the healing
  sim's tank healers' useful HPS at the bosses' own damage, the median of its five tank-healer presets (Restoration
  Shaman 599; Holy Priest 575, Discipline 583, Restoration Druid 712, Holy Paladin 730; the DPS Report's Healing mode,
  run 20261213-27010c8). `hpsEach` stays the stand-in healer's stream: the healing those raids put on their tank.
- **A threat ceiling** (`tankscore.ThreatNeed`, 1,150). Threat past what the raid's DPS can use frees nothing, but
  SafeDPS had no end: every tank but the shaman sat at 1,500 to 3,000, and Max threat bought the gap above any DPS's
  reach. The ceiling is the DPS Report's highest threat a second over the opening, in SafeDPS's terms (1 threat a
  point, pulling at 110%): Fury (one-hand) 1,296 DPS over 60 s, its shortest length with the opening's cooldowns,
  × 0.89 threat a point = 1,154; next the Lone Wolf hunter's 1,197 TPS, at range pulling at 130%, so 1,013 in melee
  terms, and two-hand Fury's 1,103 (`builds.json` and `lengths.json` of that run). Rounded to 1,150.
  Replaced twice on 2026-12-14: first by diminishing returns past it, N × (1 + ln(x/N)) (the user: "Instead of hard
  cap, let's just use diminishing returns for more threat per second than max dps needed"), which left the score
  almost all threat (a gap worth 2N ln(x1/x2), the Max threat bear that dies in half its fights on top); then by
  [the threat curve](#the-threat-curve), the user's choice.
- **SafeDPS is a bad case like survival**: its 5th percentile over the fights (`tankscore.SafeShare`), with the
  order statistics' error as healing needed's (`tankscore.LowQuantile`). The mean let a tank's good openings pay
  for its bad ones, while healing needed is the 95th percentile. The bench prints the mean beside it.
- **Deaths at the raid's real healing** are marked, not scored (the user ruled out a death chance floor in the
  score, 2026-11-02): each preset's chance of death at the encounter's logged healing (the bench's Death column),
  and over 5% on a boss the report's Ranking and Specs pages mark it ("dies in X% of fights at real raid healing";
  `tank_builds` `diesAtRaidHealing`, `deathMax`, `deathMaxBoss`; `tank_bosses` `diesAtRaidHealing`). The bear's Max
  threat preset dies in 40 to 73% of fights on every boss at that healing.
- **The badge's healing reacts** (2026-12-14). Healing needed stays a flat stand-in HPS found by replay, to
  compare specs with each other. The badge heals as the logs' healers did: an encounter's `reactiveHealing` is the
  healing others put on the main tank a second, with overheal and absorbs, in each of its states over the whole
  kill (`wclcli.py tank --swaps` with `--bleed`, `heal_states`): tanking (the boss swung at it within 2 s) and
  bleeding (a tick of the file's `bleedSpellIds` within 1 s), tanking clean, off the boss, off and bleeding. On
  Gharalis that is 926, 638, 450 and 868 HPS; a bite and its bleed draw 1.45 times the clean tanking rate. The
  engine (`HealingModel.reactive`) records the boss's swings at the tank and the bleeds' ticks and replays each
  fight with every stand-in heal at its state's rate times the seconds it covers (`tankScore.livesAtLogsHealing`,
  `TankScore.dies_at_logs_healing`); the Death column is the share of those replays that die. A state the logs
  held under 60 s heals at the clean rate; a boss without rates keeps the live run's deaths at the flat HPS. At 200
  fights a boss the Balanced presets die in 34 to 58% of Gharalis's kills (the logs' main tanks: 1 of 6, every
  tank 3 of 12), 2 to 13% of Kathris's (2 of 24, every tank 8 of 48, 7 to Shrouding Bolt past 189 s; the sim's
  deaths too come late, 55% past 189 s), 0 to 1% of Dusksong's and 0.5 to 5.5% of Anara's (0 of 6 each). The logs'
  counts are small: 3 of 12 has a 95% interval of 5 to 57%. Gharalis's deaths came 10 to 25 s into a stretch, under
  a bite and its bleed, where the logs' raids handed him over when a tank ran low (`handoffHealth` 10th percentile
  0.24). With the health handoffs ([Tank swaps](#tank-swaps), same day) the Balanced presets die in 7 to 13.5% of
  Gharalis's kills and 0.5 to 8% of Kathris's (fewer bolts on the main tank). Since the reactive shape (below) the
  badge is k, healing needed's own scale of those rates.

### Healing needed on the reactive shape

**Since 2026-12-14 healing needed heals the way the logs' raids healed** (the user's choice), on a boss with
`reactiveHealing`: each fight's replay heals at k × the logs' rate for the tank's state at each stand-in heal (the
stream still times the heals; their size is k × the state's rate × the seconds since the last), and the engine
bisects the least k each fight lives through (`TankScore.survive_scale`; `tankScore.atLogsRates` turns the heals into
the rates, `leastHps` searches k, and `replayFrom`'s restart holds since health only grows with k). k's 95th
percentile, as healing needed was, is **the scale of the logs' healing the tank needs**.

**In HPS, so the healer price still applies**: healing needed = k at 5% deaths × R̄, R̄ the mean over the run's fights
of each fight's rates weighed by the seconds each heal covers (`TankScore.reactive_hps`, `tankscore.Survival`): the
HPS the stand-in heals at k = 1, the logs' healing in the states this tank's fights had. Its error is k's times R̄.
Healing needed's vector (tankbench `-vectors`) is each fight's k × R̄, so its quantile is the same number. A boss
without rates keeps the flat stream's HPS. `-bisect`'s whole-sim check is the flat stream's, so it checks only a boss
without rates.

**The badge is k** (tankbench's "Logs' healing x", `Score.Scale`): "needs X% more healing than real raids gave
(± Y%)", X = 100 (k − 1), marked when k − 2 SE > 1 (`Score.MoreThanLogs`, tankheal.py `more_than_logs`), on the boss
the preset needs the most on. The Death column stays the share of fights that die at k = 1.
- **Two-tank swaps** ([Tank swaps](#tank-swaps)): `tank_swap_seconds` did nothing in the tank bench (a swap needs
  two tanks, `player_death.go`), so Gharalis was a 25 s health pool test.
- **The report shows gaps.** The score's zero point is arbitrary (it moves with the DPS slot and the weights), so
  a preset's number alone says nothing and its sign misled (Max survival's negatives). The Ranking, the Specs page
  and the boss table show each preset's gap to the best preset of its setup in raid DPS, with the paired error;
  presets within 2 errors of the best are marked about even (≈). The Method text says only gaps count.
- **Noise**: every preset runs on labeled random streams (`-labeled`), so presets share their fights as far as they
  can, and the bench's `-gaps` lines give each gap's paired error per boss (`tankscore.PairedDiff`). Over the four bosses the
  per-boss errors are added as independent ones, times a factor for the seed the bosses share, measured below
  ([Noise](#noise)). The audit measured the real spread of the four-boss mean at about 1.3 times the reported error.
- **Healing needed's error near the death floor** is finite: within 1.96 errors of the floor the 95% interval
  reaches fights no healing saves and the error was +Inf, which the report's parser couldn't read, so the score
  went missing for presets with a floor of 3.7 to 5%. It is now the interval's lower half, doubled, and flagged
  ("near the death floor", `tankscore.Needed`).

**First numbers** (2026-12-13, 200 fights a boss, labeled, the encounter files before their swap figures, so
Gharalis one 25 s stint and Kathris 63 s, both now with two tanks): each preset's gap to the best of its setup over
the four bosses, and the most it dies at the raid's real healing on one boss.

| Setup | Best | Then |
|---|---|---|
| Max threat | Paladin (dies ≤ 1%) | Warrior −101 ± 10 (10%), Shaman −168 ± 10 (40%), Bear −288 ± 13 (73%) |
| Balanced | Paladin (0%) | Warrior −53 ± 24 (0.5%), Shaman −250 ± 35 (6.5%), Bear −408 ± 45 (11%) |
| Max survival | Warrior (0%) | Paladin −28 ± 57, about even (0%), Bear −249 ± 96 (0%), Shaman −1,119 ± 61 (1.5%) |

Every preset's SafeDPS, even at its 5th percentile, is over the 1,150 ceiling on every boss (the shaman's lowest,
1,297 at Max survival), so under the hard ceiling threat no longer separated any two presets: the gaps were all
healing needed, and the three setups differed only in how much they weigh it. That is why the ceiling became
diminishing returns (2026-12-14, above): threat past the need counts again, at N/x of its full worth.

### Emergency buttons (2026-12-21)

Real tanks press Last Stand, Shield Wall, Barkskin and Templar's Bulwark when their health drops (Last Stand is in
half the logs' warrior talents, 6.5% uptime). The live run can't (nothing in a scoring run reads the tank's health),
so until now they scored nothing or on a timer, and no search took Last Stand. The user's ruling (2026-12-21, 2:
yes; 1: ideal play only) puts them in the survival replay (`sim/core/tank_score_reactive.go`):

- `TankScoring.last_stand_below`, `shield_wall_below`, `barkskin_below`, `templars_bulwark_below`: after a hit that
  leaves the replayed health under that share of max health, a ready button fires at once. 0 never presses it.
  Damage cuts fire before Last Stand when one hit crosses both.
- What a press does is the live spell's: Last Stand +30% max health and that health for 20 s, then cut back to the
  max; Shield Wall damage × 0.4 for 12 s; Barkskin Physical × 0.8 for 15 s; Bulwark an absorb of the max health for
  8 s. A cut comes before the block, as the sim's damage taken modifiers do: 0.4 × (taken + block) − block. A health
  cost (Bloodrage) is never cut. The cooldowns are the live spells' (Improved Shield Wall, Sacred Duty, the warrior
  set's 5-piece), each ready at the pull.
- A button in the replay is never cast in the live run, so a preset's timer for it does nothing and it isn't
  counted twice. So the live run doesn't pay the button's global cooldown (Shield Wall, Barkskin), Bulwark's 110 mana
  or Forbearance: a small bias for the button, largest on Barkskin (a GCD a minute).
- With buttons the health no longer only grows with the HPS (a lower HPS can spend a button a higher one keeps), so
  the replay drops its restart from the last top-off and runs each try from the pull; the bisection finds the
  boundary. `tankbench -bisect`, which sims at flat HPS, doesn't press them. Without buttons nothing changes, bit for
  bit.
- The bench and the searches (`tankscore.MakeTank`) keep the request's buttons (`tankScoring` on the tank in the
  request), set by the preset like its rotation.

Measured (200 fights a boss, the four bosses, `-labeled -gaps`, the presets as they are, a button's threshold the
same for each; paired gap to the preset, ± its error):

| Preset | Button at 20% | 30% | 40% | 50% |
|---|---|---|---|---|
| Warrior Max threat, Shield Wall (timer out) | +28.2 ± 4.2 | +32.0 ± 4.1 | +31.4 ± 4.4 | +25.4 ± 4.2 |
| Warrior Balanced | +64.4 ± 11.9 | +56.9 ± 11.3 | +51.5 ± 11.6 | +46.8 ± 11.5 |
| Warrior Max survival | +179.6 ± 29.5 | +174.8 ± 31.2 | +168.5 ± 31.6 | +158.2 ± 30.6 |
| Bear Max threat, Barkskin (timer out) | −2.7 ± 4.2 | +3.2 ± 4.0 | +6.8 ± 3.4 | +7.2 ± 3.7 |
| Bear Balanced | −13.6 ± 13.4 | +9.9 ± 10.0 | +22.7 ± 10.1 | +28.1 ± 10.4 |
| Bear Max survival | −89.5 ± 23.0 | −68.0 ± 22.5 | −33.2 ± 22.4 | −1.7 ± 26.0 |
| Paladin Max threat, Templar's Bulwark (timer out) | +28.7 ± 4.0 | +27.9 ± 3.9 | +20.2 ± 4.1 | +18.2 ± 3.7 |
| Paladin Balanced | +75.4 ± 13.9 | +82.0 ± 13.6 | +78.0 ± 14.7 | +60.8 ± 14.3 |
| Paladin Max survival | +178.9 ± 29.7 | +168.2 ± 31.2 | +164.6 ± 33.2 | +104.2 ± 33.4 |

The Warden has no such button (its emergency buttons are heals, and Nature's Swiftness is out of a tank build's
reach), so its scores don't move. Barkskin on its 1 min timer keeps more uptime than pressed at low health, so the
bear's Max survival keeps the timer; the others gain from saving the button.

Last Stand, taken for a point of Enrage (Fury, the warrior's cheapest: without buttons the swap costs −2.9 ± 0.8,
−3.6 ± 1.2, −8.2 ± 2.7), with Shield Wall at the same threshold, against Shield Wall alone: Max threat +6.8 ± 3.3
(20%) to −0.5 ± 2.5 (40%), Balanced +24.2 ± 7.8 (20%) / +21.4 ± 6.6 (30%), Max survival +140.6 ± 24.3 (30%).
For a point of Improved Sunder Armor it is −8 to −18 at Max threat and +129 ± 32 at Max survival. So the talent
search should now take Last Stand at Balanced and Max survival (TB8 re-searches talents and the thresholds).

### Stoneform (2026-12-22)

Stoneform (Dwarf, 20594: 10% less Physical damage taken for 8 s, 3 min) is a button too:
`TankScoring.stoneform_below`, a damage cut on Physical hits only, like Barkskin's. A race without the spell never
presses it, so the same request serves every race row, and the live run no longer casts it (the racials' autocast on
cooldown was what the Dwarf rows had before). The bench left it as an autocast unless it gained by more than 2 errors
as a button. Race rows of the shipped presets as Dwarves, button against autocast on cooldown (the four-boss mean,
`-labeled -gaps`, paired ± its error):

| Preset | Threshold | Seed 1, 1,000 fights | Seed 2, 2,000 fights |
|---|---|---|---|
| Warrior Max threat | 60% | +2.2 ± 0.8 | +2.7 ± 0.5 |
| Warrior Balanced | 60% | +7.8 ± 4.2 | +13.7 ± 2.9 |
| Warrior Max survival | 60% | +18.3 ± 8.1 | +10.9 ± 5.7 (pooled z 2.9) |
| Paladin Max threat | 60% | +2.1 ± 0.6 | +2.2 ± 0.6 |
| Paladin Balanced | 60% | +8.7 ± 2.4 | +5.4 ± 1.7 |
| Paladin Max survival | 60% | +20.6 ± 5.2 | +13.9 ± 4.2 |
| Warden Max threat | 35% | +13.4 ± 2.2 | +13.2 ± 1.8 |
| Warden Balanced | 35% | +24.6 ± 3.7 | +26.3 ± 2.5 |
| Warden Max survival | 35% | +46.6 ± 7.7 | +57.5 ± 6.3 |

Every preset gains by more than 2 errors (Warrior Max survival's seed 2 alone by 1.9, pooled 2.9), so Stoneform is
a button in every Dwarf-capable request: 0.6 for the warrior and paladin, 0.35 for the Warden, whose Balanced took
+17.5 at 0.6 against +24.6 at 0.35 (seed 1). The warrior's and paladin's 0.35 was not tried; the threshold is a knob
for the next search. The GCD the live run no longer spends on it is a small bias for the button, as for the others.

### Vigilance Charm and The Lion Horn of Stormwind (2027-01-01)

Both have their effects since 2027-01-01 (`sim/common/forever_item_procs.go` says what the client gives). Each was
scored in each trinket slot of the shipped paladin and bear presets, for the trinket worn there: the mean of the four
Hyjal bosses, `-labeled -gaps`, 5,000 fights a boss on each of seeds 3 and 4, in points (± one standard error).

| Preset | First trinket | Vigilance | Lion Horn | Second trinket | Vigilance | Lion Horn |
|---|---|---|---|---|---|---|
| Paladin Max threat | Blackhand's Breadth | −0.7 (0.2) | −2.2 (0.2) | Rune of the Guard Captain | +0.5 (0.2) | −0.9 (0.2) |
| Paladin Balanced | Onyxia Blood Talisman | +3.1 (0.6) | −1.5 (0.5) | Frostwolf Insignia Rank 6 | +4.7 (0.6) | +0.6 (0.5) |
| Paladin Max survival | Onyxia Blood Talisman | −6.7 (1.3) | −6.7 (1.1) | Frostwolf Insignia Rank 6 | −2.1 (1.3) | −3.0 (1.0) |
| Bear Max threat | Cannonball Runner | −5.8 (0.3) | −5.3 (0.3) | Darkmoon Card: Heroism | +0.4 (0.2) | +1.2 (0.2) |
| Bear Balanced | Darkmoon Card: Heroism | +1.0 (0.5) | +2.4 (0.5) | Seed of Eternity | −4.1 (0.6) | −2.1 (0.4) |
| Bear Max survival | Darkmoon Card: Heroism | −2.0 (1.4) | −6.2 (1.4) | Defender's Grip Stabilizer | −0.9 (1.7) | −4.0 (1.3) |

Vigilance Charm is a defensive use, which the autocast never presses in a tank score, so its runs have a line of
their own above the autocast: cast it with 60 sec or less left. It has one use a fight whenever it's pressed (6 min
cooldown). [Defensive trinkets](#defensive-trinkets-2027-01-01) has the lines the presets ship since.

### Defensive trinkets (2027-01-01)

The cooldown autocast never presses a survival use in a tank score, so a gear search scored such an item at its
stats alone. The bear, paladin, Warden and warrior rotations now have a cast line for each of them above the autocast, in the
requests, the UI's APL files and the templates (`tools/rotopt/tank_defensive_uses.go` has the list and the timing, and
its test fails when the pool opens one without a line). A line for an item that isn't worn does nothing.

Vigilance Charm, when it was the only one on the list:

What pressing it adds to a set that wears it in the second trinket slot, in points (± one standard error): the mean
of the four Hyjal bosses, `tankbench -labeled -gaps`, 5,000 fights a boss. 0 is never pressed.

| Preset | Seed | As soon as ready | 120 sec left | 90 sec | 60 sec | 30 sec |
|---|---|---|---|---|---|---|
| Paladin Balanced | 5 | +6.1 (0.8) | +5.4 (0.7) | +8.3 (0.7) | **+10.2 (0.7)** | +8.9 (0.6) |
| Paladin Max survival | 6 | +3.5 (2.0) | | | **+20.4 (1.6)** | |
| Paladin Max threat | 6 | +1.9 (0.4) | | | **+3.2 (0.3)** | |
| Bear Balanced | 5 | +5.2 (0.8) | +5.4 (0.7) | +5.6 (0.6) | **+5.8 (0.6)** | +5.5 (0.5) |
| Bear Max survival | 5 | −17.2 (3.1) | +8.9 (2.2) | +15.1 (1.9) | **+20.6 (1.8)** | +16.9 (1.7) |
| Warden Balanced | 5 | **+17.2 (1.9)** | +8.0 (0.9) | +6.8 (0.9) | +9.0 (0.9) | +8.3 (0.8) |
| Warden Balanced | 6 | **+16.9 (1.4)** | | | +7.8 (0.8) | |
| Warden Max survival | 5 | **+45.9 (3.8)** | +29.9 (2.8) | +21.2 (2.7) | +28.8 (2.8) | +23.3 (2.3) |
| Warden Max threat | 6 | **+6.5 (0.8)** | | | +2.8 (0.4) | |

The warrior, over never pressing it, with 60 sec or less left: +9.3 (0.8) Balanced, +21.6 (2.3) Max survival, +3.3 (0.3)
Max threat. Its rotation had no autocast line, so the gear search also scored every on-use trinket but 10455 and 272437
without its use. It has one since 2027-01-01 (Blackhand's Breadth on Balanced: +9.3 (2.8)).

So the bear, the paladin and the warrior press it with 60 sec or less left, and the Warden at the pull (bold). A low-health
condition can't be scored: an APL reads a scored tank as at full health, so that line never fires.

### The other tank trinkets (2027-01-01)

`sim/common/forever_tank_trinkets.go` has the uses and procs of the other open trinkets a tank could pick, with what
the client gives for each. Their defensive uses are on the list above. What pressing one adds to a set that wears it
in the second slot, measured as above (Balanced, seed 5):

| Spec | Trinket | As soon as ready | 90 sec left | 60 sec | 30 sec |
|---|---|---|---|---|---|
| Bear | Lucky Shovelnose Tuft | +1.6 (0.6) | +1.5 (0.5) | **+2.7 (0.5)** | +2.3 (0.4) |
| Bear | Arena Grand Master | +4.6 (0.6) | +4.2 (0.5) | **+5.6 (0.5)** | +6.2 (0.5) |
| Bear | Talisman of Arathor | +3.6 (0.6) | +2.8 (0.4) | **+3.6 (0.4)** | +3.0 (0.3) |
| Bear | Smoking Heart of the Mountain | +1.9 (0.4) | +1.7 (0.3) | **+1.9 (0.3)** | +1.2 (0.2) |
| Bear | Mark of Tyranny | +0.8 (0.3) | +0.9 (0.3) | **+0.6 (0.2)** | +0.6 (0.3) |
| Bear | Ankh of Life | +9.2 (0.6) | +4.2 (0.4) | **+4.6 (0.4)** | +4.3 (0.4) |
| Bear | Prismcharm | +2.1 (0.4) | +1.0 (0.3) | **+1.1 (0.2)** | +0.7 (0.1) |
| Paladin | Lucky Shovelnose Tuft | +1.7 (0.6) | +2.2 (0.5) | **+3.0 (0.5)** | +2.4 (0.4) |
| Paladin | Defender's Grip Stabilizer | **+3.2 (0.5)** | +2.4 (0.4) | +2.1 (0.4) | +1.6 (0.3) |
| Paladin | Arena Grand Master | +4.5 (0.6) | +5.5 (0.5) | **+6.5 (0.5)** | +5.2 (0.5) |
| Paladin | Defiler's Talisman | +2.9 (0.5) | +3.3 (0.4) | **+4.1 (0.4)** | +3.5 (0.4) |
| Paladin | Smoking Heart of the Mountain | +1.1 (0.3) | +1.6 (0.3) | **+1.9 (0.3)** | +1.7 (0.3) |
| Paladin | Mark of Tyranny | +1.1 (0.3) | +0.9 (0.3) | **+0.9 (0.3)** | +0.7 (0.2) |
| Paladin | Ankh of Life | +7.0 (0.5) | +5.6 (0.5) | **+6.6 (0.5)** | +6.1 (0.4) |
| Paladin | Prismcharm | +0.9 (0.4) | +0.8 (0.3) | **+1.0 (0.3)** | +0.9 (0.2) |
| Warden | Lucky Shovelnose Tuft | **+4.7 (1.1)** | +1.4 (0.7) | +2.4 (0.7) | +1.9 (0.7) |
| Warden | Defender's Grip Stabilizer | **−0.2 (1.1)** | +0.5 (0.5) | +0.7 (0.6) | +0.5 (0.5) |
| Warden | Arena Grand Master | **+12.2 (1.0)** | +3.6 (0.6) | +5.5 (0.7) | +6.8 (0.6) |
| Warden | Defiler's Talisman | **+6.8 (0.8)** | +2.5 (0.5) | +3.8 (0.6) | +4.1 (0.5) |
| Warden | Smoking Heart of the Mountain | **+3.9 (0.5)** | +1.8 (0.4) | +3.1 (0.4) | +2.8 (0.4) |
| Warden | Mark of Tyranny | **+4.3 (0.7)** | +1.1 (0.3) | +0.8 (0.4) | +0.9 (0.4) |
| Warden | Ankh of Life | **+8.9 (0.9)** | +4.3 (0.5) | +4.8 (0.6) | +5.3 (0.5) |
| Warden | Prismcharm | **+3.4 (0.7)** | +0.6 (0.4) | +1.1 (0.3) | +0.8 (0.3) |

The warrior, in place of its second trinket (4,000 fights, seeds 1 and 1000001, ± about 1.1; Max survival 5,000, ± about 2):

| Warrior preset | Trinket | As soon as ready | 90 sec left | 60 sec | 30 sec |
|---|---|---|---|---|---|
| Balanced | Lucky Shovelnose Tuft | +0.9 | +2.0 | **+2.6** | +1.8 |
| Balanced | Defender's Grip Stabilizer | +0.2 | +0.3 | **+0.4** | +0.1 |
| Balanced | Arena Grand Master | +0.9 | +3.8 | **+6.4** | +4.0 |
| Balanced | Defiler's Talisman | +1.0 | +2.1 | **+3.9** | +2.4 |
| Balanced | Smoking Heart of the Mountain | +1.0 | +1.9 | **+2.1** | +1.4 |
| Balanced | Mark of Tyranny | +1.3 | +0.6 | **+1.2** | +0.9 |
| Balanced | Ankh of Life | +8.2 | +5.4 | **+6.5** | +5.0 |
| Balanced | Prismcharm | +1.3 | +1.1 | **+1.1** | +0.6 |
| Max survival | Lucky Shovelnose Tuft | +2.4 | | **+5.7** | +4.5 |
| Max survival | Defender's Grip Stabilizer | +2.2 | | **−0.1** | −0.1 |
| Max survival | Arena Grand Master | +9.8 | | **+20.8** | +13.8 |
| Max survival | Defiler's Talisman | +4.6 | | **+12.1** | +8.2 |

Bold is what the rotations do. On Max survival (seed 6) the pull against 60 sec: bear −3.0 (2.0) and **+7.2 (1.5)** for
Lucky Shovelnose Tuft, +2.4 (1.9) and **+24.0 (1.6)** for Arena Grand Master; paladin +11.3 (1.4) and **+18.7 (1.4)** for
Arena Grand Master; Warden **+12.2 (3.1)** and +4.2 (1.8) for the Tuft, **+27.2 (2.7)** and +20.8 (1.9) for Arena Grand
Master.

So Vigilance Charm's timing holds for the others, but for the paladin's block, which goes off at the pull: +3.0 (0.3)
there against +1.7 (0.2) on seeds 6 and 7. **A heal at the pull is worth less than it looks**: the bear's Ankh of Life
needs as much healing as without it (312 against 311 HPS on Anara), and its whole gain is the threat of a heal on a
tank at full health, which a score counts (`healingThreat`) and the game doesn't. So the bear keeps heals for the last
60 sec too. The Warden's at the pull are worth it on Kathris, where it needs 459 HPS instead of 486.

Each trinket in each slot of the presets, for the trinket worn there, in points (± one standard error): the mean of
the four Hyjal bosses, 2,000 fights a boss on seed 11, the sets of 2027-01-01. Defender's Grip Stabilizer and Adaptive
Combat Assistant can't be worn together, so those pairs are empty. The level 48 Talismans are the same with a smaller shield.

| Bear | Balanced: for Seed of Eternity | Balanced: for Defender's Grip Stabilizer | Max survival: for Darkmoon Card: Heroism | Max survival: for Defender's Grip Stabilizer | Max threat: for Darkmoon Card: Heroism | Max threat: for Adaptive Combat Assistant |
|---|---|---|---|---|---|---|
| Thunderbrew's Boot Flask | −5.6 (1.4) | −4.0 (1.4) | +12.3 (3.9) | +13.7 (4.7) | +1.9 (0.5) | +1.1 (0.5) |
| Arena Grand Master | −2.6 (1.2) | −2.2 (1.0) | +6.4 (3.4) | +2.6 (2.9) | −0.1 (0.5) | −3.3 (0.8) |
| Seed of Eternity | worn | worn | −1.0 (3.6) | +1.4 (2.6) | +1.6 (0.5) | −1.9 (0.7) |
| Talisman of Arathor | −4.6 (1.1) | −3.8 (1.3) | −5.8 (2.2) | −1.8 (3.5) | −0.4 (0.3) | −3.6 (0.7) |
| Behemoth Bones | −8.5 (1.2) | −6.7 (1.3) | −12.6 (2.2) | −8.0 (3.6) | −0.7 (0.3) | −3.8 (0.6) |
| Lucky Shovelnose Tuft | −9.2 (1.2) | −7.8 (1.3) | −19.2 (2.5) | −17.1 (3.5) | −1.0 (0.3) | −3.9 (0.7) |
| Ankh of Life | −8.4 (1.2) | −7.1 (1.3) | −11.3 (2.4) | −8.7 (3.6) | −1.4 (0.3) | −4.8 (0.7) |
| Mark of Tyranny | −7.6 (1.0) | −7.0 (0.9) | −13.3 (3.4) | −17.0 (2.5) | −1.5 (0.5) | −5.1 (0.7) |
| Lifestone | −8.8 (1.2) | −7.3 (1.3) | −13.1 (2.3) | −10.0 (3.6) | −1.5 (0.3) | −5.0 (0.7) |
| Major Recombobulator | −8.5 (1.2) | −7.2 (1.3) | −12.6 (2.3) | −9.4 (3.6) | −1.5 (0.3) | −4.9 (0.7) |
| Smoking Heart of the Mountain | −10.1 (1.2) | −9.3 (1.3) | −24.2 (2.3) | −19.2 (3.7) | −1.7 (0.3) | −5.3 (0.7) |
| Mark of Resolution | −9.2 (1.2) | −7.9 (1.3) | −16.4 (2.3) | −14.7 (3.5) | −1.8 (0.3) | −5.2 (0.7) |
| Toy Soldier | −11.9 (1.2) | −10.6 (1.3) | −23.9 (2.4) | −22.6 (3.4) | −1.9 (0.3) | −5.2 (0.7) |
| Heart of the Scale | −12.9 (1.3) | −11.4 (1.4) | −27.6 (2.9) | −21.7 (4.2) | −2.2 (0.3) | −5.4 (0.6) |
| Defender's Grip Stabilizer | worn | worn | worn | worn |  | −2.2 (0.7) |
| Prismcharm | −12.6 (1.2) | −11.1 (1.3) | −26.1 (2.1) | −22.8 (3.6) | −2.5 (0.3) | −5.8 (0.7) |
| Uther's Strength | −12.8 (1.2) | −10.9 (1.3) | −28.7 (2.0) | −24.2 (3.7) | −2.6 (0.3) | −5.8 (0.7) |

| Paladin | Balanced: for Onyxia Blood Talisman | Balanced: for Frostwolf Insignia Rank 6 | Max survival: for Onyxia Blood Talisman | Max survival: for Frostwolf Insignia Rank 6 | Max threat: for Blackhand's Breadth | Max threat: for Rune of the Guard Captain |
|---|---|---|---|---|---|---|
| Arena Grand Master | +1.7 (1.0) | +2.9 (1.0) | +5.7 (2.8) | +9.7 (2.7) | −3.1 (0.5) | −0.8 (0.5) |
| Defender's Grip Stabilizer | +2.2 (0.8) | +3.9 (0.9) | +0.1 (1.9) | +3.0 (1.9) | −1.7 (0.6) | −1.2 (0.6) |
| Seed of Eternity | +1.0 (0.9) | +2.5 (0.9) | −0.1 (2.4) | +2.1 (2.2) | −2.8 (0.5) | −1.0 (0.6) |
| Defiler's Talisman | +0.1 (1.2) | +1.4 (1.2) | −7.1 (3.1) | −2.7 (3.0) | −2.6 (0.4) | −0.5 (0.4) |
| Ankh of Life | −0.4 (1.2) | +0.4 (1.2) | −12.5 (3.0) | −8.7 (3.0) | −2.8 (0.4) | −0.7 (0.4) |
| Major Recombobulator | −0.9 (1.2) | −0.1 (1.2) | −14.8 (3.0) | −9.6 (3.0) | −3.1 (0.4) | −1.2 (0.4) |
| Behemoth Bones | −1.8 (1.2) | −0.5 (1.2) | −16.4 (3.0) | −11.6 (2.8) | −2.6 (0.4) | −0.4 (0.4) |
| Lifestone | −1.8 (1.3) | −0.8 (1.2) | −14.8 (3.0) | −10.3 (2.9) | −3.2 (0.4) | −1.4 (0.4) |
| Lucky Shovelnose Tuft | −3.8 (1.3) | −1.4 (1.2) | −16.6 (2.9) | −14.6 (2.9) | −4.1 (0.4) | −2.0 (0.4) |
| Mark of Resolution | −3.3 (1.2) | −2.1 (1.1) | −17.1 (3.0) | −13.4 (2.8) | −4.1 (0.3) | −2.0 (0.4) |
| Uther's Strength | −5.2 (1.2) | −3.3 (1.2) | −24.9 (2.9) | −21.0 (2.7) | −4.1 (0.3) | −2.1 (0.4) |
| Smoking Heart of the Mountain | −4.5 (1.2) | −3.0 (1.1) | −23.0 (3.0) | −17.5 (2.8) | −4.5 (0.4) | −2.3 (0.4) |
| Glimmering Mithril Insignia | −4.8 (1.3) | −2.9 (1.2) | −22.8 (3.0) | −19.2 (2.9) | −4.5 (0.3) | −2.3 (0.4) |
| Heart of the Scale | −7.2 (1.3) | −5.0 (1.2) | −27.0 (3.0) | −22.2 (2.9) | −4.7 (0.4) | −2.4 (0.5) |
| Mark of Tyranny | −3.9 (1.0) | −3.0 (0.9) | −12.2 (2.7) | −10.5 (2.6) | −5.0 (0.5) | −2.8 (0.5) |
| Prismcharm | −7.1 (1.2) | −4.9 (1.2) | −27.4 (2.9) | −21.9 (2.8) | −5.2 (0.3) | −3.0 (0.4) |
| Earthen Sigil | −6.4 (1.3) | −4.3 (1.2) | −28.2 (2.9) | −23.7 (2.8) | −5.0 (0.3) | −3.0 (0.4) |
| Toy Soldier | −5.3 (1.2) | −3.7 (1.1) | −21.7 (2.9) | −19.4 (2.8) | −5.0 (0.4) | −3.1 (0.4) |

| Warden | Balanced: for Onyxia Blood Talisman | Balanced: for Seed of Eternity | Max survival: for Onyxia Blood Talisman | Max survival: for Seed of Eternity | Max threat: for Eye of the Beast | Max threat: for Adaptive Combat Assistant |
|---|---|---|---|---|---|---|
| Arena Grand Master | +5.2 (2.1) | +1.8 (1.8) | +7.5 (5.6) | −1.7 (4.5) | +4.8 (1.0) | −2.5 (1.0) |
| Seed of Eternity | worn | worn | worn | worn | +6.8 (0.9) | −1.9 (0.9) |
| Defiler's Talisman | −2.6 (2.4) | +0.8 (2.0) | −1.8 (5.4) | −7.1 (5.0) | +5.4 (0.8) | −1.6 (0.8) |
| Behemoth Bones | −7.3 (2.3) | −6.0 (2.1) | −27.2 (5.7) | −28.5 (5.0) | +5.3 (0.8) | −2.2 (0.7) |
| Lifestone | −6.7 (2.5) | −5.5 (2.0) | −26.5 (5.6) | −26.8 (5.0) | +4.3 (0.8) | −2.2 (0.8) |
| Major Recombobulator | −5.3 (2.5) | −4.1 (2.1) | −19.6 (5.6) | −25.0 (5.2) | +4.3 (1.0) | −3.5 (0.8) |
| Ankh of Life | −6.0 (2.5) | −4.3 (2.0) | −18.8 (5.7) | −25.9 (5.4) | +3.7 (1.0) | −4.6 (0.9) |
| Lucky Shovelnose Tuft | −9.9 (2.3) | −9.4 (2.4) | −29.8 (5.4) | −37.1 (5.8) | +3.0 (0.8) | −4.9 (0.8) |
| Mark of Tyranny | −2.2 (2.0) | −5.8 (1.5) | −13.5 (4.7) | −20.2 (3.5) | +2.9 (0.9) | −4.7 (0.9) |
| Smoking Heart of the Mountain | −11.2 (2.4) | −9.6 (2.0) | −24.9 (5.3) | −28.8 (4.7) | +2.6 (0.8) | −4.5 (0.7) |
| Mark of Resolution | −9.0 (2.3) | −6.5 (2.0) | −22.6 (5.3) | −25.7 (5.2) | +2.3 (0.8) | −4.7 (0.8) |
| Heart of the Scale | −15.2 (2.3) | −13.7 (2.1) | −36.8 (5.3) | −40.0 (4.7) | +1.8 (0.7) | −5.8 (0.7) |
| Prismcharm | −14.1 (2.3) | −12.3 (2.2) | −33.1 (5.2) | −35.9 (5.0) | +1.6 (0.7) | −5.8 (0.7) |
| Uther's Strength | −14.8 (2.3) | −13.1 (2.2) | −34.4 (5.2) | −37.9 (4.7) | +1.5 (0.7) | −6.0 (0.7) |
| Toy Soldier | −11.6 (2.1) | −10.6 (2.3) | −30.4 (5.0) | −40.5 (5.8) | +1.4 (0.9) | −6.8 (0.8) |
| Earthen Sigil | −15.3 (2.3) | −14.3 (2.1) | −31.6 (5.4) | −37.1 (4.9) | +1.0 (0.8) | −6.5 (0.8) |
| Defender's Grip Stabilizer | −1.0 (1.8) | −1.9 (1.9) | −4.1 (4.4) | −8.3 (4.6) |  | −2.6 (1.1) |

The best of them again, 5,000 fights a boss on seed 12 (Bear Max survival and Warden Max survival on 12 and 13):

| Preset | Trinket | For the first | For the second |
|---|---|---|---|
| Bear Max survival | Thunderbrew's Boot Flask | +11.2 (1.6) | +13.2 (1.9) |
| Bear Max survival | Arena Grand Master | +9.6 (1.5) | +6.7 (1.3) |
| Bear Max survival | Seed of Eternity | −0.8 (1.3) | +3.5 (1.0) |
| Bear Max threat | Thunderbrew's Boot Flask | +1.7 (0.3) | +0.7 (0.3) |
| Bear Max threat | Seed of Eternity | +2.1 (0.3) | −1.1 (0.5) |
| Paladin Balanced | Defender's Grip Stabilizer | +1.4 (0.6) | +2.7 (0.6) |
| Paladin Balanced | Arena Grand Master | +0.7 (0.7) | +2.4 (0.7) |
| Paladin Balanced | Seed of Eternity | −0.0 (0.6) | +1.7 (0.6) |
| Paladin Balanced | Defiler's Talisman | −0.2 (0.8) | +1.1 (0.8) |
| Paladin Max survival | Defender's Grip Stabilizer | −0.7 (1.2) | +1.1 (1.1) |
| Paladin Max survival | Arena Grand Master | +4.2 (1.6) | +6.3 (1.5) |
| Paladin Max survival | Seed of Eternity | −2.6 (1.5) | +1.6 (1.5) |
| Warden Balanced | Arena Grand Master | −0.3 (1.4) | −2.7 (1.3) |
| Warden Balanced | Defiler's Talisman | −3.0 (1.5) | −3.6 (1.4) |
| Warden Max survival | Arena Grand Master | +1.8 (2.3) | −4.5 (2.1) |
| Warden Max threat | Seed of Eternity | +5.9 (0.5) | −1.7 (0.6) |
| Warden Max threat | Defiler's Talisman | +5.7 (0.5) | −1.9 (0.5) |
| Warden Max threat | Behemoth Bones | +5.4 (0.4) | −2.1 (0.4) |
| Warden Max threat | Arena Grand Master | +5.3 (0.6) | −2.1 (0.6) |

- **Seed of Eternity's use adds nothing here.** Its 252 healing goes on each heal by the heal's coefficient, and a
  score's stand-in healer heals in a stream without spells. So its ranks are its stats alone, too low by what the
  healers' spells would get from it. wowsims/forever's tank score leaves it out the same way.
- Thunderbrew's Boot Flask (Alliance only) is worth its 375 Fire damage in the first 5 seconds: it raises the bear's
  SafeDPS by about 100, and nothing else moves.
- Every one of them beats the Warden's Eye of the Beast on Max threat, Heart of the Scale and Uther's Strength too, so
  that slot is due a new pick.
- Left out, since the client doesn't say enough: Ragged John's Cup (what the extra magic damage taken comes to on a
  boss), the summons (no creature stats), Six Demon Bag (its effect is a script) and
  the reflectors (which boss spells reflect). Highborne Research Tablet takes wowsims/forever's measured rate (EV-0131,
  user ruling 2027-01-01).

### The threat curve

**f(x) = E[min(x, D)]** (2026-12-14, the user's choice; `tankscore.ThreatCurve`): D is what the hungriest DPS members
need of the tank's threat, in SafeDPS's terms, over their fights, so SafeDPS counts for the share of that need it
meets on average. Its slope is P(D > x): 1 under every need, 0 past every one, so f is bounded by E[D] and threat past
what any DPS can use earns nothing, without a hard edge. SafeDPS's error counts times the slope.

**A DPS member's need in a fight** (`AggroMetrics.need_each`, `sim/core/threat_check.go`) is the running peak of its
threat a second from the pull, from `core.ThreatNeedFrom` (2 s) on, at the melee pull ratio (a member at range
needs 1.1/1.3 of its own): the steady SafeDPS it would take for that member never to pass the tank, matching
`checkSafe`'s steady reference member counted from its own start. Before 2 s the peak is a first hit over a sliver
of a second; the floor matters for an opening burst (the Retribution paladin's median need is 2,472 from 1 s, 1,804
from 2 s, 1,479 from 3 s, 1,160 from 5 s; the Fury warrior's 1,534, 1,412, 1,398, 1,238), and 2 s is SafeDPS's own
start (`-dps-start`).

**D** (`tools/tankscore/threat_need.json`, written by `tools/threatneed`, read by tankscore and bench_races.py, its
one source): the DPS Report's five DPS presets with the most threat a second (`builds.json`, no duty or encounter
variants; the Lone Wolf hunter at range), 1,000 fights each on the four Hyjal bosses (the encounter's boss and kill
length, no tank), pooled, stored as its percentiles 0 to 100 and linear between them:

| Preset | 5% | 10% | 25% | 50% | 75% | 90% | 95% |
|---|---|---|---|---|---|---|---|
| Fury (one-hand) | 1,046 | 1,108 | 1,234 | 1,397 | 1,578 | 1,759 | 1,906 |
| Fury (two-hand) | 1,015 | 1,075 | 1,225 | 1,422 | 1,672 | 1,913 | 2,104 |
| Lone Wolf hunter | 1,148 | 1,197 | 1,288 | 1,404 | 1,512 | 1,603 | 1,665 |
| Retribution paladin | 1,304 | 1,394 | 1,574 | 1,804 | 2,065 | 2,368 | 2,521 |
| Enhancement shaman | 1,029 | 1,104 | 1,273 | 1,498 | 1,870 | 2,272 | 2,504 |
| **Pooled D** | 1,067 | 1,146 | 1,293 | 1,474 | 1,737 | 2,063 | 2,297 |

E[D] is 1,552. f(1,000) = 999, f(1,200) = 1,184 (slope 0.85), f(1,500) = 1,385 (0.47), f(2,000) = 1,514 (0.13),
f(3,000) = 1,551. Regenerate with
`go run -tags=with_db ./tools/threatneed -iters 1000 -out tools/tankscore/threat_need.json <the five requests>`.

### Tank swaps

**A boss with `tankSwapSeconds` trades between the scored tank and a second tank**: in the tank bench a virtual
partner ([below](#the-virtual-partner)); with `-simmed-partner`, in the heal bench, or when a swap target has no
stretches, a simmed copy of the scored tank (`tankscore.SwapTanks`) that takes the first free raid slot and the
second place in `Raid.tanks`. The fight is the whole kill: with the encounter file's `tankSwaps` figures, each
fight's length is drawn from the logs' kill times' 10th, 50th and 90th percentiles (`tankscore.SwapFight` sets
`Encounter.duration_quantiles`; linear in the normal deviate on each side of the median like the stretches, within
2.5 deviates, so it keeps the logs' long tail: Gharalis 198, 217 and 289 s); without them, the file's own length
(one stint on Gharalis, the main tank's time on Kathris). Every fight lasts at least a second
(`core.MinFightDuration`), whatever its variation. rotopt on one encounter file keeps the kill too: until
2026-12-14 it set its own 210 s ± 45 s over it, so a Gharalis fight ran from −20 to 70 s at the ends.

**The boss trades them the way the logs' raids did** (2026-12-14, `sim/core/tank_swap_stretches.go`,
`Target.tank_swap_stretch_seconds`): he melees one tank for a stretch, then nobody for a gap, then the next stretch's
tank. Each stretch and gap is drawn from the logs' `stretchSeconds` and `gapSeconds` (10th, 50th, 90th percentile,
linear in the normal deviate on each side of the median, so the long tail stays). The first stretch is the scored
tank's (the main tank), each later one is with the logs' `mainTankShare`, else the second tank's, who taunts. In a gap his
auto attacks stop and his `BossTarget` and `Tanks` events don't land (their rates are a second of tanking, so they
come over his melee); a DoT already on a tank keeps ticking. The model draws every length on its own and starts
with a stretch at the pull, so the logs' waits before a boss's first stretch and after his last (Dusksong's minute
before her Stormwraith, Gharalis's last 30 to 60 s) count as gaps (over 2 s), and the gaps' 90th percentile is set
so the model melees the logs' share of the kill (`gapSecondsLogs` the logs' percentiles, `meleeShare` the two
shares, from_logs.py `fit_gaps`, 2026-12-14): Gharalis 43%, Kathris 27%, Dusksong 77%, Anara 69%. On the
percentiles alone Dusksong's held 97% of her kill (the heal bench's tank role, which trades her too), Gharalis
49%. Without stretches and
gaps in the file the old timer turns him every `tankSwapSeconds`. A `share` on a `BossTarget` event is the chance a
cast lands on the holder (`raidDamageTargets`), melee hits and DoTs included. An `addTank` (Dusksong's before client 1.60.1.71619) stays out: it
is what the tank of an add took, not the boss's tank, and the proto has no `who` for it.

**A tank low on health hands him over** (`Target.tank_swap_handoff_health`, the file's `tankSwaps.handoffBelow`,
2026-12-14): when a hit leaves the stretch's tank under that share of its health and the other tank has more, the
other taunts him at once for a stretch of its own, no gap between. In a healing fight that is real health. The tank
bench's health is replayed at other HPS after the fight, so its handoffs read the health the logs' healing keeps
each tank at (`swapHealth`): the damage the enemies deal it, healed without a break at the encounter's
`reactiveHealing` rate for its state (else the stand-in's HPS), the second tank too. The state looks back only (a
swing in the last 2 s, a bleed tick in the last 1 s), while the logs' states and the badge's replay look both ways,
so a stretch's tanking rate starts at its first swing: at most 2 s of the tanking rate's extra a stretch. So every replay, healing needed's
too, sees the handoffs the logs' raids would have made. Fit in the tank bench (warrior Balanced, 100 to 150 fights a
setting) to the logs' `handoffHealth` and `stretchSeconds`: Gharalis 0.1, with stretches of 4.1, 10.4 and 19.2 s,
8.0 a kill, and handoff health 0.05, 0.47 and 0.86 (the logs: 6.0, 11.3 and 23.6 s, 8, and 0.24, 0.57 and 0.89);
his gaps' 90th percentile is 76 s to keep his melee at 43% of the kill. The sim's tanks run lower than the logs'
whatever the threshold; a higher one ended stretches early and passed him back and forth. On Kathris and Anara no
threshold moved the fit, so they have none, and Dusksong's tank never handed her over. Refit on the kills of client
1.60.1.71619 (150 fights a setting), which cut his damage: Gharalis has none now (0). The bench's tanks end his
stretches at 0.75, 0.91 and 1.00 of their health with no threshold (the logs: 0.55, 0.86 and 0.98), in stretches of
6.4, 10.0 and 27.3 s, 5 a kill (7.0, 10.0 and 27.2 s, 6); a threshold under 0.5 never fired, and 0.7 handed him over
0.6 times a kill and shortened the stretches to 5.7, 9.4 and 22.9 s. His gaps' 90th percentile is 40 s, for 42% of
the kill in melee (the logs' 0.42; their own 43 s gave 0.39 in the bench).

The second tank has no healer and isn't scored, so it can't die. The scored tank's stand-in healer keeps healing it off
the boss and in the gaps, as raids keep healing the tank waiting to taunt back. So healing needed and the chance of
death see the stretches and the rests between them, and DTPS is over the whole fight.

**Threat after a swap follows taunt rules** (`sim/core/tank_swap_threat.go`): the tank taking the boss taunts, which
raises its threat to the highest on the boss, and adds its own from there; the tank off the boss keeps its own
threat, which counts again when it taunts back. The scored tank's SafeDPS follows the holder's threat (its own while
it holds the boss, the second tank's while that one does), since a raid member pulls the boss off whoever holds
it. The taunt costs no GCD here.

### The virtual partner

**The tank bench fakes the second tank** (2026-12-14, `sim/core/tank_swap_partner.go`; the user: "fake second tank
to avoid wasting performance on simming it"). It mirrors the scored tank, as the copy did, without simming it:

- **Health, for the handoffs**: a `swapHealth` at the scored tank's max health, healed at the logs' rates for its
  state. While it holds the boss he swings at it on his own swing timer (kept across a handoff, at once after a
  gap), each swing the next of a tape of what the scored tank took from his swings while it held him (misses,
  dodges, parries and blocks included), from a random point. His `BossTarget` events land on it live on their own
  timers, rolled on the scored tank's mitigation without dealing it, and their DoTs tick on after it hands him back.
  What lands on every tank (`Tanks`, `Everyone`) it takes when the scored tank does.
- **Stacks**: its own count for a stacking event (Kathris's bolts), so the bolt in a gap goes to the tank with
  fewer.
- **Threat**: its own, accruing at the scored tank's own threat a second so far in the same state (holding him or
  not, in a gap or not). The taunt rules above apply to it as to the copy, and its threat moves SafeDPS while it
  holds him.

**Checked against the copy** (2026-12-14, the 12 shipped presets on the four Hyjal bosses at 1,000 fights, copy
against partner, the same seed): the bench runs a swap boss in about half the time (12 presets: Gharalis 17.1 s to
9.3 s, Kathris 18.1 to 9.5, Anara 13.4 to 8.1; Dusksong, which doesn't trade, 10.0 either way). Gharalis's handoffs
(warrior Max threat, 250 fights each): 14.2 ± 1.2 a kill with the copy, 16.9 ± 1.5 with the partner; the second
tank's damage a held second 1,265 against 1,342. By class, over the three swap bosses:

| Class | Score | SafeDPS p5 | Healing needed | Badge deaths |
|---|---|---|---|---|
| Druid | −55 (z −1.6 to −0.2) | −2.0% (z −2.9 to +0.5) | +0.6% (z −1.4 to +1.0) | z −2.0 to +3.0 |
| Paladin | +26 (z −0.7 to +2.3) | +0.7% (z −1.6 to +3.3) | −1.6% (z −2.9 to +0.7) | z −3.6 to 0 |
| Shaman | +4 (z −1.1 to +1.1) | +0.4% (z −0.8 to +3.3) | +0.1% (z −1.5 to +1.0) | z −0.5 to +1.4 |
| Warrior | −69 (z −2.9 to −1.0) | −3.7% (z −4.7 to −0.9) | −1.5% (z −1.9 to +0.3) | z −1.5 to +1.7 |

Healing needed and deaths hold within noise. SafeDPS moved by class: the copy kept its own debuffs on the boss from
the pull (a warrior copy had Sunder Armor at 5 stacks by 6 s, the scored warrior alone at 15 s), so the scored warrior
did more damage and threat early, where SafeDPS's 5th percentile sits.

**So the partner keeps up the scored tank's debuffs** (2026-12-14, `swapPartner.mirrorDebuffs`): each time one of the
scored tank's spells lands one of its debuffs on the boss (a boss aura of the spell's ID with an exclusive effect,
not a DoT: a warrior's Sunder Armor, Thunder Clap and Demoralizing Shout, a bear's Demoralizing Roar), the partner
lands the same one: a stacking one at once (Sunder stacks twice as fast at the pull, as with the copy), any other half
its duration later (the two tanks' refreshes staggered). It books no threat for them. The paladin and shaman presets
put no such debuff of their own on him (their judgements and shocks aren't one). Against the copy again (the same run
as above, the 1,000 fights, the objective of 2026-12-14):

| Class | Score | SafeDPS p5 | Healing needed | Badge deaths |
|---|---|---|---|---|
| Druid | −11 (z −3.1 to +0.5) | −2.2% (z −2.9 to +0.1) | +0.4% (z −1.9 to +3.3) | z −2.0 to +3.0 |
| Paladin | +5 (z −1.0 to +2.9) | +0.7% (z −1.6 to +3.3) | −0.7% (z −3.7 to +1.3) | z −3.6 to 0 |
| Shaman | −4 (z −2.1 to +1.0) | +0.4% (z −0.8 to +3.3) | +0.6% (z −1.3 to +2.3) | z −0.5 to +1.4 |
| Warrior | −11 (z −2.5 to +0.7) | −1.2% (z −2.2 to +0.3) | −0.7% (z −1.8 to +1.3) | z −1.2 to +2.2 |

The warrior's SafeDPS gap went from −3.7% to −1.2%, and its own TPS is the copy world's again (Gharalis 1,647 against
1,641). What's left is **the partner's threat rate**: SafeDPS's mean is higher with the partner (warrior Balanced on
Gharalis 1,833 to 1,981, bear 2,404 to 2,478) while its 5th percentile is lower, a wider spread. The partner accrues
the scored tank's own rate so far in the fight in the same state, which in the first stretches is the scored
tank's opening (its cooldowns and its ramp), where the copy's was its own steady holding. The bear's −2.2% is that,
not debuffs: its presets cast none in these fights. Its health takes the scored tank's holding mitigation, where the
copy took about 5% less a swing on Gharalis.

### The re-tune of 2026-12-14

Every preset was re-searched on the final objective: the threat curve, healing needed on the reactive shape, the
DPS slot at 1,030 and the virtual swap partner with its mirrored debuffs, on the four Hyjal bosses. For each preset,
rotopt ran its knob search (1,000 fights a candidate, 3,000 to confirm) from the shipped knobs, or from the shelved
search of the diminishing-returns objective where there was one. A talent search followed (500 and 2,000). Each
result was then paired against the shipped request by `abtest` at 10,000 fights on two seeds. A preset changed only
when both seeds put it above 2 standard errors (the scoring mean of the four bosses):

| Preset | Change | Seed 1 | Seed 2 |
|---|---|---|---|
| Shaman Balanced | Maelstrom Weapon 5, Ancestral Knowledge 2, Shamanistic Focus for Elemental Warding 3, Improved Lightning Shield 2, 2 Toughness, 1 Reverberation; no Lightning Shield, Mana Spring Totem | +150.2 (4.2) | +143.1 (4.4) |
| Shaman Max threat | Toughness 5, Shamanistic Focus, Elemental Focus for 1 Elemental Weapons, 1 Anticipation, 2 Reverberation | +81.7 (6.0) | +80.1 (4.9) |
| Warrior Balanced | Improved Sunder Armor 2 for a point of Enrage; Shield Block from 40 Rage; Shield Wall in the last 58 s | +66.5 (3.8) | +62.4 (3.5) |
| Warrior Max threat | Thunder Clap kept up; Heroic Strike above 70 Rage; Shield Block from 40 Rage | +75.8 (2.7) | +74.4 (2.7) |
| Warrior Max survival | Blood Craze 3 for 3 points of Enrage; Shield Wall in the last 59 s | +92.5 (7.7) | +89.5 (7.7) |
| Paladin Balanced | Seal of Fury put back under 2 s left; Templar's Bulwark from 9 s | +8.7 (3.3) | +10.3 (3.1) |
| Paladin Max threat | Seal of Fury, not Righteousness (it wins Kathris, Anara and Dusksong, loses Gharalis); Shield Specialization 2 for Anticipation 2 | +16.3 (1.8) | +19.6 (1.9) |
| Bear Balanced | Demoralizing Roar kept up; no Frenzied Regeneration | +51.8 (5.1) | +46.3 (5.0) |
| Bear Max threat | Barkskin on cooldown from 20 s; Lacerate kept up from 5 s; Maul from 65 Rage | +34.3 (3.6) | +31.0 (3.6) |

Unchanged: Shaman Max survival (its knobs −6.9 (7.6) and −9.7 (7.4), with talents +3.5 (12.1) and +13.6 (10.1)),
Paladin Max survival (knobs about 0, talents −36), Bear Max survival (the same rotation).

The searches also showed template drift, and both cases were dead lines. The shaman Max survival's request cast
272437, a trinket it doesn't wear (it wears 280071). The warrior Max survival's cast 18466, which has no use. Each line
is now removed, and the paired score is unchanged (0.0 on both seeds). Holding Flamebreak Talisman for the last 25 s
in place of the autocast scored −6.6 (7.6) and −10.0 (7.4), so it isn't used. Rotopt now writes the worn trinket
itself (`withRealTrinket`). The UI's APLs keep the synthetic sets' trinket IDs.

On the shelved diminishing-returns search (`abtest` at 1,000 fights), only the warrior's gains held: Balanced
+59 (12), Max threat +40 (9), Max survival +91 (26). The bear's and the paladin's were within their errors.

The Balanced ranking after the re-tune is the mean of the four Hyjal bosses at 1,000 fights each, before → after:

| Tank | Before | After |
|---|---|---|
| Paladin | 2,120 | 2,130 |
| Bear | 1,934 | 1,977 |
| Warrior | 1,876 | 1,952 |
| Shaman | 1,479 | 1,618 |

### Noise

Measured on 6 seeds (`tankbench -seed 1` to 6, `-labeled -gaps`) of the 12 presets on the four bosses at 1,000
fights, before the encounter files' swap fields: the spread of each figure over the seeds (SD) against the error
the bench reports for it, pooled over the presets as the root of the mean variance ratio.

| Figure | SD / reported error | Presets |
|---|---|---|
| A boss's score | 0.94 | 12 × 4 bosses |
| A boss's paired gap to the best of its setup | 1.04 | 9 × 4 |
| The four-boss mean score, per-boss errors added as independent | 1.24 (median 0.97) | 12 |
| The four-boss mean gap, per-boss paired errors added as independent | 1.38 (median 1.11) | 9 |

So each boss's errors held, and the shortfall was the bosses moving together on their shared seed, most for the
shaman (its Max survival four-boss mean spread 51 against 22). The four-boss errors took factors: 1.25 for scores
(`tankscore.SharedSeedSD`) and 1.4 for gaps (`tankscore.SharedSeedGapSD`), in rotopt, abtest and tankheal.py.
Re-measured over 12 seeds (the tank score audit, 2026-12-14) they were about 1.2 and 1.15.

**Per-boss seeds** (2026-12-14): rather than a factor, each boss now runs its own iterations (`tankscore.BossSeed`,
Seeds above), and the factors are gone. The same 8 seeds of the 12 presets, 1,000 fights, shared and per-boss seeds:

| Figure | Shared seed | Per-boss seeds |
|---|---|---|
| A boss's score | 0.94 | 0.90 |
| A boss's paired gap to the best of its setup | 0.90 | 0.92 |
| The four-boss mean score, per-boss errors as independent | 1.21 (median 1.16) | 0.95 (median 0.89) |
| The four-boss mean gap, per-boss paired errors as independent | 1.15 (median 1.02) | 0.83 (median 0.73) |
| Bootstrap of the four-boss mean, same fights on every boss / each boss's own | 1.24 | 0.99 |
| Fight-level SafeDPS correlation between two bosses (median) | 0.48 | −0.01 |

The four-boss errors now match the spread across seeds as they are. Between presets of different classes pairing
hardly helps (the Balanced warrior's gap to the paladin spread 7.7 over the seeds, its two scores 4.7 and 5.1): their
fights part at the first roll that differs. It helps where builds stay alike, a preset's races and racials and a
search's candidates, and the paired error is still the right one for a gap.

### Own damage and floors (2027-01-02)

The user's raid goals are to stay alive, hold threat and do damage, and every list has to value all three
([user_rulings.md](user_rulings.md)). So the presets of `tankscore.AllGoals` add the tank's own DPS to
the bracket, in raid DPS like the rest:

**0.5 × (2 × f(SafeDPS) − s × 1,030 × healing needed / 600 + d × own DPS − past the floors)**

| Preset (`-tank`) | Survival : threat : own DPS | s | d |
|---|---|---|---|
| Balanced (`balanced+dps`) | 1 : 1 : 1 | 1 | 1 |
| Max survival (`max-survival+dps`) | 3 : 1 : 1 | 3 | 1 |
| Max threat (`max-threat+dps`) | 1 : 3 : 1 | 1/3 | 1/3 |
| Max DPS (`max-dps`) | 1 : 1 : 3 | 1 | 3 |

Threat always counts once, since f levels off at the raid's own DPS, so "three times the threat" is a third of the other
two. The floors keep every list a tank's: on each boss healing needed stays within one healer (600 HPS) and SafeDPS at or
above an average raider's DPS (1,030). A point past either costs 10 times as much (`FloorPrice`), so a search backs off
rather than meets a wall. Own DPS counts in full and isn't scaled to the preset, so Max DPS's score reads higher (about
2,100) and scores compare only within one preset.

`-tank-variants` scores a file of changed sets against the base and reports healing needed, SafeDPS and own DPS for each.
`tools/bis_page/tank_parts.py` writes them for each list's first items (`<list>.parts.json`), for the page and BayovCore.

The bear's and the Protection Paladin's lists use the same presets since 2027-01-02 (user). The Warden is meant to as
well, but the healing floor doesn't fit it: in the gear of its Phase 1 lists on the old score it needs 700 to 887 HPS at
Dusksong, Max survival included, and Max threat needs 659 at Gharalis. The
bears' and paladins' sets keep within it, but for the Max threat bear's 628 HPS at Dusksong. All of them stay far above the SafeDPS floor (`tankbench`, 1,000
fights). So the Warden keeps the old presets for now, without own damage and floors, and its lists stay as they are (user,
2027-01-02).

**One setting says which goals a spec uses:** its rows' `tankPreset` in `tools/rotopt/phase0_specs.json`
(`tankscore.LoadClassGoals`, and `score_scale.py` `class_goals` for the report). The lists, `tankbench`, `abtest` and the DPS
Report's Tanking mode all read it, so switching the Warden is a change to that file (its three rows to `balanced+dps`,
`max-threat+dps` and `max-survival+dps`), then a new search of its lists and a new sim of its report builds (stale.mjs
marks them).

**The DPS Report** scores each tank on those goals. Max DPS is a fourth setup that only Protection Warrior has: the other
tanks' Max DPS score is empty. A gap needs two tanks on the same goals, so a tank alone in its setup (Max DPS) or on
other goals than the rest of it (the Warden) has no gap and no rank. The page shows its own score and says why
(tankheal.py `other_goals`). The report works the score out for races in Python (`bench_races.py` `tank_score`).
`tools/tankscore/testdata/score_cases.json` holds fights within and past each floor with their score on every preset:
tankscore's `TestScoreCases` and the report's `TankScoreCases` test both check it, so neither side can change alone.

### The scale

The user wants tank scores near the DPS numbers they know, just above 1,000 for a good set (user,
2026-12-31). So the score is multiplied by one constant, 0.5, picked once on the Phase 1 Balanced Protection
Warrior set of 2026-12-31 (2,306 raid DPS, 1,153 points). It is frozen: it isn't fitted again to a new set, so a
score grows with gear like DPS does. Every setup and every class share it, because the report scores each
build at every setup its class has and compares classes. Rejected (-1e6) isn't scaled. Scores written before
2026-12-31, here and in the notes, are the old raid DPS: halve them to compare.
The committed tank lists and shortlists were halved with it, not ranked again.

The DPS Report reads it from `tools/tankscore` too (`tools/dps_report/score_scale.py`, one scale per role): the race
and racial scores `bench_races.py` works out from the fights, and `adaptive.py`'s tank luck goals, whose floors are
scaled with the score so every fight count stays the same. Its pages say points. Tank numbers in a report simmed
before 2026-12-31 are the old raid DPS until its Tanking mode is simmed again.

## Against the logs on the re-tuned presets (2026-12-22)

T-CMP (`orchestration/tankheal_logs_plan/tank_compare.md`, 2026-12-21) ran again on the presets re-searched for boss
crits and the emergency buttons: `tankbench -dump` of the 12 presets on the four bosses (1,000 fights) into
`wcltanks.py sim` and `compare`, and the log tanks' own gear and talents on the new Balanced rotation (`wclsim
-tank-requests`, 300 fights). The logs are the T-CMP cache (Forever, 26 warrior, 13 paladin and 13 bear tank-kills; no
Warden tanked a log); no new Warcraft Logs points were spent.

White swings on the tank, logs against the log tanks on their own gear with the new Balanced rotation (old in
brackets):

| Tank | Block, logs → sim | Crit, logs → sim | Dodge, logs → sim |
|---|---|---|---|
| Warrior | 51.8 → 56.3 (54.0) | 0.4 → 0.4 (0.0) | 13.3 → 16.9 |
| Paladin | 33.8 → 44.6 (44.6) | 1.8 → 0.5 (0.0) | 12.1 → 15.7 |
| Bear | — | 2.9 → 3.2 (0.0) | 21.1 → 27.0 |

The crits now land near the logs ([Forever's boss crit](#forevers-boss-crit)). The warrior blocks more than before
(Shield Block 6.0 a minute, was 4.6; the logs 8.7), the paladin's Holy Shield gap (T-CMP gap 2) and the dodge gap (gap
3) are unchanged: neither is a preset choice.

Damage dealt while holding the boss, log against the same tank on its own gear (median; old → new):

| Tank | Log | Own-gear sim, old → new | Ratio, old → new |
|---|---|---|---|
| Warrior | 372 | 408 → 379 | 0.89 → 0.88 |
| Paladin | 274 | 427 → 404 | 0.64 → 0.68 |
| Bear | 420 | 567 → 540 | 0.69 → 0.78 |

The new presets deal less (the warrior's Heroic Strike 6.5 a minute from 80 Rage, was 10.9, the logs 12.9; the bear's
Maul 20.3, was 22.8, the logs 16.6), so the execution gap narrows, most for the bear. The rest of T-CMP's casts gap
stands: real warriors Revenge 8.2 a minute against the sim's 2.7, Sunder 11.5 against 18.4; paladins Holy Strike 7.6
against 9.3, Consecration 4.9 against 6.7. By the ruling of 2026-12-21 these stay notes: the presets play ideally.

## Open decisions

- **Ruled 2026-12-14: the threat ceiling made threat worthless for every preset**, so the Max threat presets
  traded survival for nothing. The user ruled diminishing returns past the need in place of the hard cap (The
  revision of 2026-12-13, A threat ceiling), then [the threat curve](#the-threat-curve); the tank presets were
  re-tuned on the final objective ([The re-tune of 2026-12-14](#the-re-tune-of-2026-12-14)).
- **Deaths at the logs' healing, under the logs' stretches and gaps** (2026-12-14, 200 fights, the four presets
  of each setup; the logs' main tanks in brackets): Gharalis 5 to 92%, Balanced 50 to 68% (1 in 6 kills);
  Kathris 0 to 42%, Balanced 0 to 3% (1 in 4); Dusksong 0 to 42%, Balanced 0% (0); Anara 0.5 to 26%, Balanced 4 to
  9% (0). Not calibrated away, since the swap model now matches the logs' melee time and stretches.
  After the encounter fixes of 2026-12-14 (Balanced, 200 fights): Gharalis 46 to 61% (paladin 46%, warrior 57%),
  Kathris 0 to 5.5%, Dusksong 0 to 1%, Anara 0 to 1%. What was found:
  - Gharalis's armor is not the gap: Warcraft Logs' `unmitigatedAmount` is before the crushing and crit
    multipliers (normal hits 4,901, crushes 4,906), so landed over unmitigated mixes crushes in; on normal hits the
    logs' warriors kept 0.32 to 0.37 at 7,700 to 10,300 armor and Defensive Stance, the bench's warrior 0.355 at
    8,841 (A / (A + 5,755), as the engine has it). The logs' 0.29 comes from their druids (11,800 to 14,400 armor,
    0.28 to 0.33) and buffs the bench doesn't give: Inspiration 6 to 26% of the kill, Ancestral Fortitude 15 to
    23%, Greater Stoneshield, Barkskin, Shield Wall 5%. The bench's bear has 8,814 armor (0.395 kept).
  - Boiling Scream's 75 ticks are right: the logs' tanks took 60 to 78 a kill (everyone has it from 14 s); the 33
    were only the ticks inside the main tank's tanking.
  - Vicious Bite's bleed came without its bite (two events on their own timers) and after a dodged bite; now one
    event leaves it where the bite lands (`dotMinDamage`), as the logs' 12.4 ticks a bite.
  - What's left is the stand-in healer: the logs' tanks took about the bench's damage a second of tanking (924
    against 942 by 0.5 s states over 12 fights, 1,126 against 1,154 while bleeding) and less over the kill, but
    their healers reacted, 975 a second (gross) while the tank tanked and bled, 697 tanking clean, 497 off the
    boss, where the stand-in heals 800 throughout. A healer that follows the damage, or the logs' buffs, is a
    change to what healing needed measures.
  - Anara's eight once-a-fight events now come in the logs' order (`first_use`, 44 to 71 s), not together at 43.5.
  - Kathris's tanks died to Shrouding Bolt (7 of the logs' 8 tank deaths in 24 kills, all past 189 s, landing
    4,800 to 10,600): 60% of the bolts on his tanks came while he meleed nobody, and each landed one raised the
    next on that tank about 10%. The file now has both (`inGaps`, `stackMultiplier`); the bench's tanks take 60%
    more from him but still die in 0 to 5.5% (Balanced), against the logs' 1 in 3 kills.
- **SafeDPS falls under the need for a few survival presets** under the swap fights (the hard-cap numbers): SafeDPS's 5th percentile
  is under 1,150 for the Max survival shaman on Gharalis (1,144), Kathris (1,104) and Anara (1,136), the Max
  survival warrior on Kathris (1,038), everyone else above it (lowest the Balanced shaman, 1,194 on Kathris).

Before the 2026-12-13 revision: none for the objective. The weights were checked by the gear searches: where two presets land on the same build
(the paladin's Balanced and Max survival) the class doc says so.

## Before and after the core tank fixes (2026-11-04)

Branch `tank-fixes-core`. Three changes:
- Every scored tank stands in front of the boss (tank_mechanics-20261104-1).
- The encounter files keep the swing gap fitted from the logs, with parry haste off (-3).
- Every tank carries Elixir of the Phalanx and Greater Fortitude (tank_fairness-20261104-1).

Each row is a mean over the six scoring bosses, 1,000 iterations on tankbench, default seed. Before is master
f62bfc74; after is `orchestration/audit/ref/tank_bench/summary.tsv`. The score is at the preset's own weight;
the legacy warrior request is scored at Balanced. The last column is the Ragnaros score at the same weight.
Talents and rotations are unchanged here; the class workers re-searched them in rounds 2 and 3, so this table is
a snapshot of the core fixes, not the current scores (those are in `summary.tsv` and the class docs).

| Preset | Score before → after | SafeDPS | DTPS | Healing needed | Ragnaros score |
|---|---|---|---|---|---|
| Warrior Max threat | 4708 → 3752 | 2614 → 2095 | 459 → 446 | 524 → 441 | 2889 → 2085 |
| Warrior Balanced | 3795 → 3074 | 2474 → 2024 | 378 → 369 | 395 → 336 | −1384 → −1907 |
| Warrior Max survival | 1488 → 1125 | 2474 → 2024 | 378 → 369 | 395 → 336 | −13903 → −13526 |
| Paladin Max threat | 3036 → 2786 | 1643 → 1491 | 322 → 311 | 288 → 234 | 1009 → 775 |
| Paladin Balanced | 2555 → 2411 | 1602 → 1452 | 303 → 292 | 257 → 202 | −2692 → −2606 |
| Paladin Max survival | 1257 → 1422 | 1602 → 1452 | 303 → 292 | 257 → 202 | −13608 → −12747 |
| Bear Max threat | 2905 → 2161 | 1715 → 1342 | 569 → 570 | 583 → 580 | 1127 → 360 |
| Bear Balanced | 1855 → 1114 | 1714 → 1341 | 570 → 571 | 583 → 581 | −3233 → −3981 |
| Bear Max survival | −844 → −1469 | 1598 → 1256 | 568 → 571 | 487 → 486 | −16487 → −17175 |
| Warden Max threat | 2552 → 2175 | 1777 → 1523 | 823 → 801 | 1066 → 929 | 687 → 411 |
| Warden Balanced | 501 → 414 | 1745 → 1495 | 816 → 794 | 1055 → 915 | −4310 → −3945 |
| Warden Max survival | −5326 → −4571 | 1688 → 1449 | 782 → 762 | 1017 → 879 | −19134 → −17188 |
| Warrior (legacy request) | −13 → 10 | 1327 → 1060 | 657 → 637 | 947 → 757 | −6008 → −4997 |

**SafeDPS falls 9 to 22%** (paladin 9%, Warden 14%, warrior 18%, bear 22%) because the boss now dodges or parries part of the tank's attacks. The bear
loses most: all of its threat is melee the boss can parry, and its Elixirs were already in. DTPS hardly moves.
From the front the boss's parry haste would add damage, but the encounter files turn it off. Healing needed
falls 15 to 20% for the three tanks that gained the two elixirs.

The paladin passes the bear on Balanced, as tank_mechanics-20261104-1 predicted. Its lower damage taken is
real Forever behaviour and the synthetic set's block value, not a bug (tank_fairness-20261104-2). At the
Balanced weight, the bear's Max survival preset (1185) then beat its Balanced preset (1114); the bear's round 2
re-search (f0ff977) fixed that: each bear preset now wins its own weight (`docs/tank_druid.md`, Presets).

## Findings so far

- **The DPS Report's requests give the raid Salvation** (`raid.buffs.salvation`, −30% threat). Copied into a
  tank's request it cut the warrior from 1137 to 794 TPS. The bench's requests drop it.
- **The raid sim's 700 TPS stand-in** came from the warrior's tank suite. On the report's boss with no
  Salvation the same build does 1137. Check which buffs the 700 had before the raid sim's simmed tanks
  replace it.
- **The Protection paladin's rotation was stale** (Holy Shield only while Redoubt was up, no Holy Strike). The
  bench's is fixed ([Rules audit](#rules-audit)); its options still need Righteous Fury on (`righteousFury`).
- **The Feral tank wasn't simmed at all** (WotLK code left out of the build). It's rebuilt for Forever
  ([Rules audit](#rules-audit)).
- **The paladin and the Warden shaman had no gear** (`blank` sets only), and no tank had Forever synthetic
  gear or a tuned rotation. Fixed since 2026-11-04: every tank wears a synthetic set at its Tanks row (standards
  36; the paladin's 9907xx, the Warden's 9992xx).
- **Armor had no cap.** Armor now takes off at most 75% (`GetArmorDamageModifier`). Nothing simmed before
  got near it.

## Rules audit

**Protection warrior** (2026-11-02), every talent a tank build can reach against Forever's client data (build
70707 with the realms' hotfixes) and forever-wiki/classes/warrior.md:

- **Right in the sim:** Shield Specialization (1% block and a 20% chance of 5 Rage on a block, a point), Anticipation
  (4 Defense a point), Improved Bloodrage, Master of Defense, Improved Revenge (20% a point), Defiance (5% a point,
  with a shield), Improved Sunder Armor, Improved Shield Wall (5.5 min a point), Focused Rage, Bastion (2% Physical a
  point, with a shield), Deflection, Cruelty, Booming Voice.
- **Fixed: Blood Craze** (Fury row 3) wasn't simmed. It heals 1 / 2 / 3% of max health over 6 s after a crit taken, a
  hit over 20% of max health or Bloodthirst (client 70707: 16487 triggers 16488, 3 ticks 2 s apart). Under Forever's
  0.6% boss crit, it's the big hits: a crushing blow on a pre-raid tank is about 20% of its health. At Chromaggus it
  procs 17 times a fight and heals about 2,400, but moves healing needed by nothing measurable (905 to 910 ± 7), since
  the bad fights are bursts it's too slow for. The picker no longer marks it as not simulated.
- **Not simmed, and rightly worth nothing in a boss fight:** Iron Will, Improved Disarm, Improved Shield Bash,
  Concussion Blow (worth only as Shield Slam's prerequisite), Lingering Rage, Piercing Howl. Gore Drinker needs
  Enrage 5/5, out of a tank's reach.
- **Worth something in game, nothing in the score yet:**
  - **Thunder Clap and Demoralizing Shout** were the raid's: the bench's requests gave the boss both whoever cast
    them, and the tank's rotation cast neither, so Improved Thunder Clap and Booming Voice were worth nothing and the
    first talent search dropped Improved Thunder Clap for Cruelty. **The user's ruling (2026-11-02): the tank applies
    them.** So a warrior tank's bench and rotopt runs drop Thunder Clap, Demoralizing Shout and Demoralizing Roar (it
    doesn't stack with the Shout) from the raid's debuffs (`tankscore.OwnDebuffs`), and the bench's warrior refreshes
    Demoralizing Shout under 3 s left and Thunder Clap under 2 s, right after Shield Block. They're up 101% and 96%
    of the fight at Chromaggus, and the boss has the same attack power and swing speed at 30 s as with the raid's
    (`tankbench -boss-stats`: 601 and 0.833), so the encounter files' calibration holds. The cost: 30 to 80 TPS on
    the seven bosses, SafeDPS at Chromaggus 1,811 to 1,494 (the opening GCDs go to the debuffs), and 0 to 30 more
    damage taken a second (the seconds before they're up). The Chromaggus talent search now keeps the build: its
    best swap, Improved Heroic Strike into Cruelty, gains 28 ± 14.4, short of two errors.
  - **Last Stand, Shield Wall and Improved Shield Wall**: real tanks save them for a bad moment, which a scoring run
    can't follow (the replay needs nothing to read the tank's health). Shield Wall on a timer would undervalue it.
  - **Vanguard**: Charge in Defensive Stance, a Rage opener at the pull. The tank's rotation doesn't charge; it's
    the rotations' work (Next steps, 3).

**Protection paladin** (2026-11-03), the bench's build `-55302102513521531-052` against forever-wiki/classes/paladin.md
(the client rows of 70707 with its hotfixes):

- **Right in the sim:** Redoubt, Improved Righteous Fury, Shield Specialization, Iron Creed, Sacred Duty, Holy Shield,
  Reckoning, Anticipation, Toughness, Precision, Divine Intellect, Swift Judgement, and Shieldsworn (simmed in
  `holy_strike.go`; the picker marked it not simulated, now fixed).
- **Not simmed, and worth nothing on a boss:** Stoicism (shorter stuns and charms), Improved Hammer of Justice,
  Guardian's Favor (Blessing of Protection and Freedom).
- **Worth something in game, nothing in the score:** Templar's Bulwark (an absorb of the paladin's whole health for 8
  s, 5 min cooldown, Forbearance), an emergency button like Shield Wall that a scoring run can't follow; Eye for an
  Eye, which needs the boss's crits (0.6% under Forever).
- **Fixed: the bench's rotation.** It cast Holy Shield only while Redoubt was up, and never Holy Strike, which Iron
  Creed and Shieldsworn are about. It now keeps Holy Shield up and casts Holy Strike on cooldown (6 s with
  Shieldsworn), then the seal, Judgement and Consecration as before. On the seven Anniversary bosses its TPS goes up
  about half (611 to 929 at Chromaggus), its damage taken down 4 to 7%, and its healing needed down 6 to 47%
  (Broodlord 2,541 to 1,344, Ragnaros 2,961 to 2,273). Holy Shield's 4 charges go in 4 blocks, so it still takes
  12% crushing blows. The UI preset's rotation is the rotations step's.

**Feral tank** (2026-11-03): **brought into the build.** Its code was WotLK's (Maul 48480, Savage Defense, Mangle)
and left out, and Bear Form itself was commented out. It's rebuilt for Forever (`sim/druid/bear.go`,
`bear_attacks.go`, `sim/druid/tank`, its test `TestForeverBear`), from client 70707 with its hotfixes and, where the
client is silent, wowsims/forever's bear (forever-wiki/classes/druid.md, The bear, has every value): Dire Bear Form
(+360% armor from items, +1,240 health, +180 attack power, 1.5x threat, the weapon's DPS at 2.5 s with a
two-hander's Rage), Maul, Swipe, Demoralizing Roar, Enrage, Frenzied Regeneration, Lacerate and Primal Bite, and the
bear's talents (Thick Hide, Heart of the Wild, Natural Reaction, Blood Frenzy, Feral Instinct, Savage Fury, Rend and
Tear).

- **Assumed until a log of a bear tank:** none of its attacks has threat beyond the form's 1.5x (2.15x under the November 2 notes; Classic's Maul and
  Swipe had 1.75), except, from Dec 7 under Forever (Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7), Maul x1.2, Lacerate x1.5 (hit) and x2.3 (ticks), Primal Bite x2.1;
  Enrage's armor cut is the tooltip's 16% (the client's 25503 says 26%); Thick Hide's Defense part
  (0.67 a point, 1 from Dec 7) is the tooltip's.
- **The bench's bear** (then `druid_bear.json`; since 2026-11-04 the three presets
  `druid_bear_{max_threat,balanced,max_survival}.json` on the bear's own synthetic set, `docs/tank_druid.md`) wore the Feral cat's synthetic set, so 507 Agility, 35% dodge and 8,900
  health; a bear set is the gear step's. It keeps its own Demoralizing Roar up (`tankscore.OwnDebuffs` drops the
  raid's Roar and Shout), then Primal Bite, Lacerate to 5 stacks and Maul at 30 Rage. That was the 2026-11-03
  rotation; the presets since add Enrage in the fight under a Rage threshold, Barkskin on a timer, Frenzied
  Regeneration at 100 Rage (Balanced and Max survival) and Maul at 20 or 10 Rage (`docs/tank_druid.md`,
  Presets). Swipe stays out (single target).
- **On the seven Anniversary bosses** it makes about 900 TPS (the paladin's level, the warrior's 1,150), takes 5 to
  15% more damage than the plate tanks (no block or parry, 15% crushing blows) and the biggest hits (2,000 to 4,000),
  and has the lowest death floor at Broodlord (0.9%, 8,900 health):

| Encounter | Bear TPS | DTPS | Healing needed | Death | Warrior healing needed | Paladin |
|---|---|---|---|---|---|---|
| Magmadar | 899 | 452 | 448 | 0% | 382 | 378 |
| Golemagg | 902 | 490 | 496 | 0% | 432 | 442 |
| Ragnaros | 898 | 1,381 | 2,654 | 36% | 2,717 | 2,273 |
| Onyxia | 901 | 583 | 567 | 0% | 556 | 528 |
| Broodlord | 897 | 649 | 1,251 | 1.2% | 1,751 | 1,344 |
| Vaelastrasz | 879 | 1,301 | 1,605 | 0% | 1,503 | 1,530 |
| Chromaggus | 912 | 779 | 997 | 0% | 925 | 930 |

## Next steps

Done since the 2026-11-03 list: the Feral tank is in the build, the four tanks' rotations, the three presets'
searches and the tank gear searches (rounds 2 and 3, and round 4's warrior and paladin consumables).

1. Forever's boss crit: settled for raid bosses (2026-12-21, Classic's 5.6%). Elites and dungeon bosses are still to
   measure, from the logs' dungeon kills and trash.
2. **Encounters**: Patchwerk, threat drops, armor cuts and stacking DoTs in the engine.
3. **The report**: a tank section with TPS next to damage taken, healing needed and the sheet's thresholds.
4. **The raid sim**: the simmed tank's threat in place of the 700 TPS stand-in, then the comp search.

## Audits

Four auditors checked the work on 2026-11-02, each starting cold, and their findings are fixed:

- **Engine:** the tank sheet matches the rolled outcomes within noise over 60,000 swings a case, the armor
  cap moves no existing result, and `classic_crit` works end to end. Fixed: a boss ability's blocked crit was
  booked twice, its miss took the white swing's dual wield 19%, a dual wielding boss crashed the sim (no off
  hand attack table for enemies, older than this work), a ticking event dropped its debuff, and the biggest
  hit left out flat damage and damage taken. Open: the cores may roll a melee ability's block after the
  avoidance, not on the same roll.
- **Bench and log miner:** the bisection is valid (the chance of death moves only with the HPS, checked over
  sweeps). Fixed: the death floor at 20 times DTPS didn't always top the tank off (now 1,000), "none works"
  at a reachable target, an HPS of 0 starting the engine's presim healer, the encounter dropping the
  request's execute phases, half-set healer flags, and in the miner the boss's events needing
  `hostilityType: Enemies`, results lost when the budget ran out mid-sample, and absorbs left out of the
  healing ratio.
- **Encounter data:** every spell value matches the Classic Era client's spell tables, and the timers the
  vmangos scripts. Fixed: Broodlord's weapon damage (above), Vaelastrasz's stacking breath, Double Attack's
  and Elemental Fire's rates, Demoralizing Shout on weapon damage abilities, first casts, Onyxia's notes.
- **This doc** against the code: every number matched. Fixed: the resistance formula, the swing range of the
  report's boss, the biggest hit's scope, the uncrushable test's crit, aura 20134, stale lines.

## Sources

- Attack table and Defense: https://github.com/magey/classic-warrior/wiki/Attack-table,
  https://warcraft.wiki.gg/wiki/Attack_table, https://warcraft.wiki.gg/wiki/Defense,
  https://warcraft.wiki.gg/wiki/Crushing_blow
- Armor and resistance: https://warcraft.wiki.gg/wiki/Armor, https://warcraft.wiki.gg/wiki/Resistance
- Shield Block and Holy Shield: https://warcraft.wiki.gg/wiki/Shield_Block,
  https://www.wowhead.com/classic/spell=20925
- Uncrushable and TBC caps: https://warcrafttavern.com/tbc/guides/pve-protection-paladin-tank-stat-priority,
  https://www.curseforge.com/wow/addons/tankcaps
- Classic practice: https://almarsguides.com/wow/gettingstarted/Classes/Classic/Warrior/Tanking
- Season of Discovery: https://www.warcrafttavern.com/wow-classic-sod/guides/protection-warrior-tank/
- wowsims/sod's tank metrics: `sim/core/health.go` and `calculateTMI` in `sim/core/metrics_aggregator.go`
  (the same code is in ours)
