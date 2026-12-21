# Tank sim against WoW Forever's Warcraft Logs (2026-12-21)

What real tanks on the four bench bosses do and take, against the tank bench's presets and against the same log tanks
simmed on their own gear and talents. Everything below is the tank's side; the bosses' damage is the encounter files'
(already calibrated from these logs).

Data and scripts: `/tmp/claude-0/s/770519810663/scratchpad/tankheal/tank/` (log_tanks.json, avoid.json, sim_tanks.json,
logsim_tanks.json, the bench outputs bench*_<boss>.txt, and the analysis scripts an1.py, avoid_an.py, rot.py, thr.py,
dtps.py, dodge.py). Tooling on branch `wcl-tank-compare` (below).

## How it was measured

- **Logs, full profile** (`wcltanks.py measure`): every tank (a player the boss swung at 10+ times and for 5%+ of his
  swings) of 30 kills: Gharalis 6, Kathris 12, Dusksong 6, Anara 6 (52 tank-kills: 26 warrior, 13 paladin, 13 druid;
  kills of Dec 12 to 16; Gharalis and Anara are Dec 12-13, before the Dec 15 hotfix, which only touched Boiling
  Scream's and Lunar Mark's ticks). Per tank: the boss's white swings by outcome inside its tanking stretches, normal
  hits before/after mitigation, blocked amounts, each boss ability's outcomes, damage taken a tanking second by kind and
  school, absorbs, healing, deaths; its damage done, casts a minute (over the kill and inside its stretches), its
  white swings, aura uptimes on it (over the kill and while tanking), its own debuffs on the boss, combatantinfo.
- **Logs, avoidance only** (`wcltanks.py avoid`): every tank's white swings taken on every boss kill the samples
  cover, any Hyjal boss (all level 63), with combatantinfo gear and talents: **149 tank-kills, 89 kills, 6,466 swings**
  (69 warrior, 45 paladin, 35 druid). No Warden shaman tanked any of them: the shaman tank can't be checked.
- **Sim, presets**: `tankbench -iters 1000 -labeled -dump` of the 12 shipped presets on each boss.
- **Sim, the log tanks themselves**: `wclsim -tank-requests` builds each log tank's request (its class's Balanced tank
  request with the log's gear, enchants, suffixes and talents; race unknown, so the preset's), and tankbench sims it
  on that boss (300 fights) or reads its sheet (the 149 avoidance records, against the sheet's chances).

## The gaps, ranked by how much they move tank scores

### 1. Bosses crit tanks at Classic's rate, not Forever's 0.6% (the sim's rule)

`sim/core/target.go:526` gives a Forever boss no base crit (0.6% at 300 Defense, 0 from 315). Every tank in the logs
has 330 to 445 Defense, so the sim's tanks never take a crit. The logs:

| Class | Swings | Crits taken | Log | Forever rule (sim) | Classic rule 5.6% − 0.04%/Defense over 300 |
|---|---|---|---|---|---|
| Druid (nothing pushes crits off its table) | 1,510 | 47 | **3.11% ± 0.45** | 0 | 3.03% |
| Paladin | 1,576 | 24 | 1.52% ± 0.31 | 0 | 1.22% (sheet, no Holy Shield) |
| Warrior | 3,380 | 21 | 0.62% ± 0.14 | 0 | 2.78% on the sheet; Shield Block pushes crits off the table while it's up, as the sim does |

By Defense: paladins at 350-399 took 2.96% (Classic 2.20%), at 400-439 0.61% (0.74%), at 440+ **0 of 378** (0%).
Druids at 350-399 took 3.09% (Classic 2.97%). This is the test docs/tank_sim.md ("Forever's boss crit", "Settles it")
asked for, on Forever's own raid bosses: Classic's rule fits, Forever's leveling-mob rule doesn't.

**Score impact** (the 12 presets, 4 bosses, 1,000 fights, `-classic-crit` against shipped; four-boss means at each
preset's own weight, `crit_impact.txt`): every preset loses; the Warden most (Balanced −75, Max survival −129, Max
threat −48), the bear's Max survival −63, the plate tanks −8 to −20. Gaps to the best of each setup move by up to −110
(shaman) and −44 (bear Max survival); the order doesn't change at the shipped gear. But the presets were searched with
Defense worth almost nothing past 315: with crits back, Defense is a stat again (440 for crit immunity on a bear, which
can't push crits off), so gear and talent searches would move further, most for the bear and the Warden.

**Fix**: make Classic's crit the rule for raid bosses (set `classic_crit` on the four encounter files' targets, or make
it the default for level-63 targets in `newWeaponAttackTable`), update docs/tank_sim.md's "Forever's boss crit" with
these counts, and re-run the preset searches (gear first: Defense).

### 2. The paladin's Holy Shield is up half as much in the logs: 34% of swings blocked, not 45%

| Paladin, own gear (13 tank-kills, 396 swings) | Log | Own-gear sim |
|---|---|---|
| Block | 33.8% | 44.6% |
| Crush | 12.6% | 11.0% |
| Plain hit | 13.9% | 2.9% |
| Holy Shield uptime: kill / while tanking | 44% / 64% | 96% |
| Holy Shield casts a minute while tanking | 4.2 | 5.9 |
| Consecration uptime / casts a minute | 47% / 4.9 | 88% / 6.7 |
| White damage a tanking second (Gharalis, Kathris, Dusksong, Anara) | 621, 507, 236, 359 | 434, 412, 269, 307 |

Over all 45 paladin tank-kills (1,576 swings) the block share is 31.6%. A cast lasts the same in both (log: 64% uptime at
4.2 casts/min is 9.2 s a cast; sim 9.7 s), so the charges aren't the difference: real paladins recast it every 14 s, not
10. It isn't mana either: the sim's paladin is mana-bound too (it ends a Dusksong fight at 330 mana on average, after a
Major Mana Potion), and the logs' paladins gain 2,000 to 6,400 mana a minute (Shield Specialization 1,640, Judgement of
Wisdom 960, Sanctified Judgement 560) and waste 0 to 11% of it at full mana. Their Holy Shield uptime while tanking runs
from 21% to 85% by player: it's the players' priorities (they judge 3.8 times a minute, not the sim's 8.6 Judgements
of Fury, and run Seal of Fury 81% of the kill), not a rule the sim gets wrong.

**Score impact**: the paladin leads Balanced and Max survival by 14 and 149 (bench run above); its healing needed rests on
the 96% Holy Shield. With the logs' uptime the paladin's white damage taken is 15 to 40% higher on three bosses. Not a
mechanic bug as far as the logs show, but the paladin's lead depends on a mana budget no log paladin had.
**Fix**: no mechanic to fix. docs/tank_paladin.md should say its score assumes Holy Shield at 96% (real paladins: 64%
while tanking), and the report's Method text that the presets play perfectly (gap 4). A preset scored at the logs'
uptime (Holy Shield held back to every 14 s) would show what the paladin's lead rests on.

### 3. Dodge on the sheet is 2.3 to 3.8 points above what the logs' tanks dodge, on their own gear

| Class | Swings | Log dodge | Sheet dodge (own gear) | Log miss | Sheet miss | Log parry | Sheet parry |
|---|---|---|---|---|---|---|---|
| Warrior | 3,380 | 14.2% ± 0.6 | 16.5% | 9.6% | 9.2% | 11.1% | 10.8% |
| Druid | 1,510 | 25.6% ± 1.1 | 28.3% | 9.5% | 9.0% | — | — |
| Paladin | 1,576 | 11.5% ± 0.8 | 15.2% | **14.7% ± 0.9** | 10.8% | 13.1% | 13.8% |

Miss and parry match for warriors and druids; dodge is high for all three. The gear maps: the sim's agility before
consumables equals the logs' combatantinfo agility (median difference 0, −2, −4), and the consumables the requests add
give 24 to 27 more (1.3% dodge). So about half the gap is the requests' consumables (the logs' tanks wear Elixir of the
Mongoose too, so maybe less), the rest is unexplained (agility per dodge, base dodge, or the level gap's 0.04%/skill).
The paladin's miss is 3.9 points over the sheet while its dodge is 3.75 under: miss + dodge is 26.2% in the log and
26.0% on the sheet, which looks like a paladin effect the log writes as a miss (or a dodge the sim books for the
paladin that Forever turns into a miss). Druids by talents: Feral Swiftness 2 / Natural Reaction 0 (16 tanks, 841
swings) 20.8% log vs 23.9% sheet; FS 2 / NR 5 (14, 545) 33.0% vs 35.1%: the same 2 to 3 points, so neither talent's
dodge (`sim/druid/bear.go:107`, `sim/druid/talents.go:82`) is the cause.

**Score impact** (dodge lowered by the gaps above on the 12 presets, `dodgereq/`, bench at 1,000 fights): Balanced −13
to −24, Max survival −52 to −115 (the paladin most, but its extra miss would give most of that back). No order changes.
**Fix**: find the sheet's dodge formula's extra 1 to 2 points (`sim/core/character.go:392` Defense to dodge,
`sim/core/base_stats.go:217` agility per dodge, the class base dodges in base_stats.go:120-160) with a stat audit
against a character sheet; check the paladin's miss (a Forever paladin effect: Shieldsworn, Sacred Duty, Iron Creed).

### 4. Real tanks deal 0.6 to 0.9 of the sim's damage while they hold the boss, the paladin least

Boss DPS while tanking (the log's damage done inside its stretches) against the own-gear sim's (whole fight):

| Class | Log, over the kill | Log, while tanking | Own-gear sim | Ratio (median of tanks) |
|---|---|---|---|---|
| Warrior | 195 | 372 | 408 (TPS 1,286) | 0.89 (0.70 on Dusksong and Anara) |
| Paladin | 158 | 274 | 427 (TPS 1,351) | 0.64 |
| Druid | 279 | 420 | 567 (TPS 1,818) | 0.69 |

Casts a minute while tanking, log against sim (all four bosses): warrior Shield Slam 7.6 / 9.6, Sunder 11.5 / 15.7, Heroic
Strike 12.9 / 10.9, Revenge 8.2 / 8.4 (Dusksong+Anara sim), Shield Block 8.7 / 8.1, Thunder Clap 1.4 to 4.1 / 1.8 to 2.3;
paladin Holy Strike 7.6 / 9.3, Consecration 4.9 / 6.7, Holy Shield 4.2 / 5.9, Judgement 3.8 (+1.0 Swift Judgement) / 8.6
(Judgement of Fury); bear Lacerate 19.0 / 22.8, Maul 16.6 / 22.8, Primal Bite 7.0 / 9.5. The sim plays every button
perfectly; real players get about the warrior's 90%, the bear's 70% and the paladin's 64% of it. The threat curve counts
SafeDPS up to the DPS's need (E[D] 1,552), and the presets' SafeDPS 5th percentiles sit at 1,400 to 2,500, so a 30%
cut puts the paladin and the warrior on the curve's steep part while the bear stays above it.
**Score impact**: not simmed (it's execution, not a rule), but it's the largest gap by size, and it differs by class:
at the logs' realised share the paladin would lose the most threat. **Fix**: none in the mechanics. If the report means
to rank what real tanks get, an execution factor per class (log / own-gear sim, here 0.89, 0.69, 0.64) belongs in the
Method text; at least say the sim assumes perfect play.

### 5. Rotation choices the logs contradict

- **Demoralizing Shout**: the warrior presets cast none (`demo=0`), so on the bench the boss has no attack power cut while
  a warrior tanks (OwnDebuffs takes the raid's Shout and Roar off, `tools/tankscore/tankscore.go:329`). The logs' warriors
  cast it 0.7 to 0.9 times a minute (34% uptime from their own casts). Other tanks keep the raid's Shout at 100% in the
  bench. Size: Demoralizing Shout's 204 AP is about 25 damage a swing (about 1.5% of the white damage).
- **The bear's Demoralizing Roar**: the bench's bear keeps it at 93%; the logs' bears never cast it (0.0 a minute; they
  cast Faerie Fire 1.7 a minute and Swipe instead). The bench's bear gets the cut at its own cost; the real ones got it
  from a warrior's Shout, if any.
- **Cooldowns**: Barkskin 25% uptime in the sim (on cooldown), 8% in the logs (15% while tanking); Shield Wall 4.7% sim vs
  1.5% log; Last Stand in half the logs' warrior talents (6.5% uptime) but in no preset; Frenzied Regeneration 5% in the
  logs, none in the sim. The sim's defensive cooldowns are used two to three times as often as real tanks use them.
- **Thunder Clap**: the bench's warrior keeps it at 98%, the logs' warriors 35% (median of their own); a non-warrior tank
  on the bench gets the raid's Improved Thunder Clap at 100%. The encounter files' swing timers were fitted through that
  100%, so the files are consistent; but in a real raid with no warrior the boss swings 20% faster than the bench's bear,
  paladin and shaman see. (The raid-wide uptimes on the boss: see "The raid's debuffs on the boss".)

### 6. What matches

- **Shield Block**: blocks 51.8% of swings in the logs, 54.0% in the own-gear sim; uptime while tanking 68% (log) against
  48% over the sim's fight (its tanking share). Warrior crush 4.8% vs 2.8%, plain hits 11.0% vs 6.7%: the logs' warriors
  let Shield Block lapse a little more.
- **Armor**: the log tanks' normal hits land at 0.84 to 1.03 of their own-gear sim's (warriors 0.92 to 1.03, druids 0.84
  to 0.96, paladins 0.93 to 1.27, by boss), and the combatantinfo armor matches the sim's own-gear armor within 5%.
  Block amounts match (warrior 102 log vs 96 sheet, paladin 76 vs 80).
- **Crushing blows on a bear**: 15.0% ± 0.9 (log) vs 15.0%.
- **Damage taken a tanking second** on their own gear: warriors within 0 to 13% on every boss (920/1,013, 766/881,
  619/618, 555/559); druids and paladins take more than their sims, by the crits and Holy Shield above.
- **Deaths**: 7 in 52 tank-kills (4 warriors, 1 paladin, 2 druids; Gharalis 3, Kathris 4).
- **Absorbs** on the tanks are 0 to 7% of their damage taken (paladins 24% on Gharalis, n = 2); the stand-in healer has none.

## The raid's debuffs on the boss (measured after the hour reset)

`wcltanks.py debuffs` on 29 of the 30 measured kills (boss_debuffs.json; one Debuffs table a kill, every source,
rank-named copies merged), median uptime over the kill, kills with it above 5%:

| Debuff | Logs median (mean) | Kills | Bench request |
|---|---|---|---|
| Thunder Clap | 0.52 (0.50) | 27/29 | Improved, 100% |
| Demoralizing Shout | 0.39 (0.44) | 25/29 | Improved, 100% |
| Demoralizing Roar | 0.00 (0.07) | 5/29 | Improved, 100% |
| Curse of Weakness | 0.00 (0.12) | 4/29 | Improved, 100% |
| Curse of Recklessness | 0.00 (0.46) | 14/29 | 100% |
| Insect Swarm | 0.36 (0.39) | 22/29 | 100% |
| Scorpid Sting | never seen | 0/29 | 100% |
| Sunder Armor | 0.96 (0.90) | 28/29 | ramp |
| Faerie Fire | 0.85 (0.74) | 25/29 | 100% |
| Judgement of Wisdom / Crusader / Light | 0.99 / 0.99 / 0.26 | 29 / 23 / 15 | 100% each |
| Curse of the Elements, Shadow Weaving, Hunter's Mark | 0.99 / 0.98 / 0.94 | | (DPS side) |

The bench's raid (tools/tankbench/req/*.json `raid.debuffs`, all twelve presets alike) keeps every tank-side debuff up
all fight, where the logs' raids keep Thunder Clap half the time, Demo Shout 40%, and Roar, Weakness and Scorpid Sting
almost never. This doesn't skew the bosses' average damage: each encounter file backs its melee out *through* the
bench's debuffs (e.g. kathris.json: "attack power 805 to 601, -37 a swing, attack speed 0.833 ... a 1.81 s swing"), so a
tank under the full set sees the logs' 2.17 s and hit sizes, which is why white DTPS and hit sizes match (above). What it
does skew, in a small way:
- *The tank's own debuffs are worth what they'd be on a boss that otherwise has none.* OwnDebuffs
  (tools/tankscore/tankscore.go:322-345) takes the raid's TC/Demo off for warriors and bears, and the boss's backed-out
  swing assumes them on, so a warrior who keeps no Demo Shout (gap 5: the presets cast none) takes Improved Demo Shout's
  attack power back on every swing (a percent or so of a hit), and a bear with Roar 93% gets it back. It's at most a percent or two of damage taken.
- *Spells are backed out the same way,* and Weakness/Recklessness don't touch them, so there's nothing there.
- Proposed fix, if wanted: put the logs' uptimes in the bench raid as scaled debuffs (TC 0.5, Demo 0.4, Roar and
  Weakness off) and re-fit the encounters' base swing and AP through them, so OwnDebuffs' "the tank brings its own"
  measures the real gain. Score impact is small (the white damage moves by ~1-2%), so it ranks below gap 5.

## Not measured, and why

- **The Warden shaman**: no shaman tanked any of the 89 kills.
- **Threat**: Forever logs carry no threat; the sim's TPS is given beside the log's damage, and the log's threat would be
  its damage times the sim's threat per point by ability (not done).
- **Tank swaps' timing**: already fitted from these logs (tank_sim.md, Tank swaps).
- **Healing received**: the healer agent's side; the median tank took 262 to 276 HPS of others' effective healing over the kill.
- **Ability avoidance in the sim**: not a gap as far as checked. The encounter files already fold each spell's landing
  rate in the logs into `share` (Shrouding Bolt 0.643: the logs' resists and blocks), so the sim's spells show only hits
  (Kathris warrior: 6,190 bolt hits, none avoided, by design), and the physical abilities the logs show dodged, parried
  and blocked (Rupture, Vicious Bite) are `melee: true` in the files (Gharalis 1263129, Dusksong 1272982), which rolls the
  tank's own table. The per-class avoidance of those melee abilities wasn't compared one by one.
- Race: Forever logs give none, so the own-gear sims carry the preset's race (Night Elf druid's 1% dodge is in the sheet).

## Tooling (branch `wcl-tank-compare`)

- `tools/warcraftlogs/wcltanks.py`: `measure` (full tank profiles from the logs), `avoid` (white swings on every tank of
  every boss kill with gear and talents, cheap), `debuffs` (the raid's debuffs on the boss), `sim` (tankbench `-dump`
  results in the same shape, log tanks via wclsim's manifest), `compare` (outcome and damage-taken tables).
- `tools/wclsim`: `-tank-requests DIR` (and `-tank-preset`) writes each log tank's tank bench request on its own gear and
  talents; the client's ItemModType 12 (Defense) and 48 (block value) as stats, for Forever's "Defense +4 and Stamina
  +10" armor enchant (8719), which was left off before.
- `tools/tankbench`: `-dump DIR` writes each build's sim result (metrics) as JSON.
