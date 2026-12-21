# T-CMP findings (TB1 + TR3), 2026-12-21

Inputs: /tmp/claude-0/s/770519810663/scratchpad/tankheal/tank/ (avoid.json 149 tank-kills / 6,466 swings, adump/ own-gear
sheets, areq/manifest.json, stats.json, log_tanks.json, simdump/, logsimdump/ + treq/manifest.json).
Outputs here: sheet.md (the full `wcltanks sheet` tables), rows.json (every swing with its expected tables),
log_tanks.json (re-measured from cache, + own_white_tanking), sim_tanks.json / logsim_tanks.json (glances counted),
compare_logsim.md / compare_presets.md, debuffs_all.json (Insect Swarm uptimes, 81 of 89 kills; the other 8 use the
median), an.py (the checks below).

WCL points: ~231 this hour (2 test query, 128 for 54 tanks' Buffs events, 101 for 52 kills' Debuffs tables). The
per-swing set is now complete (148 of 149 tank-kills; one has no sheet).

## TB1: the tank's own white swings (glances counted as hits on both sides)

| Class | Source | Swings | miss | dodge | parry | block | crit | hit (incl. glance) |
|---|---|---|---|---|---|---|---|---|
| Warrior | logs, whole kill | 1,235 | 1.7 | 2.6 | 6.2 | 2.9 | 17.7 | 68.8 |
| Warrior | logs, while tanking | 425 | 2.4 | 3.1 | 11.8 | 4.9 | 15.8 | 62.1 |
| Warrior | own-gear sim, old (no glances) | | 2.4 | 1.4 | 14.7 | 6.9 | 28.0 | 46.5 |
| Warrior | own-gear sim, fixed | | 1.7 | 1.0 | 10.1 | 4.8 | 19.4 | 63.1 |
| Warrior | presets sim | | 0.2 | 0.0 | 6.8 | 4.7 | 22.0 | 66.3 |
| Paladin | logs, kill / tanking | 1,019 / 517 | 2.4 / 1.7 | 5.4 / 5.8 | 7.5 / 9.1 | 3.0 / 4.1 | 14.7 / 15.9 | 67.0 / 63.4 |
| Paladin | own-gear sim, fixed | | 2.2 | 3.7 | 13.1 | 4.9 | 17.0 | 59.1 |
| Druid | logs, kill / tanking | 430 / 86 | 0.9 / 1.2 | 2.1 / 3.5 | 2.8 / 5.8 | 1.6 / 0 | 24.0 / 27.9 | 68.6 / 61.6 |
| Druid | own-gear sim, fixed | | 0.9 | 0.8 | 9.9 | 4.5 | 25.3 | 58.6 |

- Verify met: warrior own-gear sim crit share of all swings 19.4% (was 28.0%) against the logs' 17.7% (kill) /
  15.8% (tanking); the spec's 20-22% band is the presets' 22.0%.
- Parry while tanking: warrior 11.8% (n=425, ±1.6) against the own-gear sheets' bossParry 10.3% and the sim's 10.1%:
  matches. Paladin 9.1% (n=517, ±1.3) against sheet 13.1%: 3 SE low (open, for TB2). Druid n=86, too few.
- New: the boss dodges the tanks' swings 2.6-3.1% (warrior), 5.4-5.8% (paladin), 2.1-3.5% (druid) in the logs,
  against 1.0 / 3.7 / 0.8% in the own-gear sims (warrior z ~3.5). For TB2 (expertise/weapon skill, or Forever's boss
  dodge).

## TR3: the boss's swings against the sheet

Odd bosses (flagged automatically, left out of the class totals): Tracker Stillwind (miss 26.9% vs 7.2% expected,
over 2x) and Time-Lost Battalion (13.9% vs 7.9%, z 7.8; it is under 2x, so the flag also takes z > 4).

By class, observed/expected % (z), the bench bosses plus the other Hyjal bosses:

| Class | Model | n | miss | dodge | block | crit | crush | hit |
|---|---|---|---|---|---|---|---|---|
| Warrior | sheet (IS 100%) | 2,469 | 7.6/9.2 | 14.2/16.7 | 54.2/12.3 | 0.5/2.8 | 3.4/15.0 | 9.3/33.3 |
| Warrior | sheet, logs' IS uptime | 2,469 | 7.6/7.7 (-0.1) | | | | | |
| Warrior | snapshot (pull Agility) | 2,336 | 7.7/7.7 | 14.5/14.2 (+0.4) | | | | |
| Warrior | **per swing** | 2,336 | 7.7/7.7 (-0.1) | 14.5/14.2 (+0.5) | 54.2/54.5 (-0.3) | 0.5/0.7 (-0.9) | 3.3/3.5 (-0.5) | 9.3/8.7 (+1.1) |
| Druid | snapshot | 1,196 | 6.9/7.5 (-0.8) | 26.0/26.4 (-0.3) | | 3.3/2.9 | | |
| Druid | **per swing** | 1,196 | 6.9/7.5 (-0.8) | 26.0/26.3 (-0.2) | 0/0 | 3.3/2.9 (+0.8) | 15.0/15.0 | 48.8/48.3 (+0.4) |
| Paladin | snapshot | 1,141 | 12.7/9.5 (+3.8) | 11.0/12.6 (-1.6) | | | | |
| Paladin | **per swing** | 1,141 | 12.7/9.5 (+3.8) | 11.0/12.6 (-1.6) | 31.5/37.6 (-4.6) | 1.8/0.9 (+3.4) | 14.0/12.4 (+1.7) | 16.0/13.4 (+2.8) |
| Paladin | per swing, no block from Defense | 1,141 | | | 31.5/33.8 (-1.8) | | | 16.0/17.1 (-1.2) |

- **The pull-snapshot result holds**: warrior 14.5 vs 14.2 (n=2,336 with stats; the design's 2,469 counts swings
  without stats too), druid 26.0 vs 26.4, reproduced from the cache with no API calls. Per swing it barely moves
  (warrior 14.5/14.2, druid 26.0/26.3): the tanks' Agility hardly changes during a kill. Mongoose has fallen off
  on only 30 swings in all.
- **Method check passes**: the per-swing model with every buff held at its pull state gives the snapshot's miss,
  dodge and parry to the third decimal on the same swings (an.py). Paladins' block differs only because Holy Shield
  is often up at the pull, which the snapshot ignores.
- **Warriors are now explained swing by swing**: with Shield Block's spans the table fills and block 54.2/54.5,
  crit 0.5/0.7, crush 3.3/3.5, hit 9.3/8.7. Classic's crit fits (Forever's predicts 0, there are 12 crits).
  Shield Block up 1,787 swings: block 67.6/67.4, crit 0.1/0, crush 0.1/0; down 549: block 10.6/12.3 (-1.2),
  crit 2.0/2.8, crush 13.8/15.0.
- **Grace of Air (unknown)**: the combatantinfo's Agility splits the tanks in two groups ~85 apart (77 x Kings), so
  it does show whether Grace of Air was up at the pull (~53-58% of swings). With it held as at the pull every class
  fits (above); always up: warrior dodge 14.5/16.2 (-2.2), druid 26.0/28.1 (-1.6), paladin 11.0/14.8 (-3.5); never:
  14.5/11.9 (+3.9), 26.0/23.9 (+1.8), 11.0/10.5 (+0.6). The uptime that fits dodge best: warrior 0.61 ± 0.17,
  druid 0.51 ± 0.30, paladin 0.13 ± 0.23, so the bench's "always" (the 2.2-2.7 dodge points tank_rules found)
  is the raid assumption, not a rule gap (ruling 3 keeps it).
- **By buff state** (per swing): Mongoose up / no Mongoose: warrior dodge 16.2/14.5 (+1.8) and 12.4/13.8 (-1.3),
  druid 29.6/28.5 (+0.7) and 20.5/23.1 (-1.3), paladin 9.7/12.7 (-2.2) and 12.6/12.5 (+0.1). Opposite signs across
  classes and no within-tank test (Mongoose fell off on 30 swings): no sign Mongoose gives more than its 25
  Agility. Grace of Air at the pull vs not: warrior 14.6/15.9 vs 14.4/12.3, druid 23.0/25.7 vs 30.2/27.2 (players
  without it at the pull dodge more than expected, those with it less: a partial uptime both ways).
  Per tank-kill dodge residuals show no overdispersion for warriors (chi2/dof 0.98) and paladins (1.25); druids
  1.36 (one player +3.4 on 173 swings).
- **Crits by Defense** (per swing, logs vs Classic's expected; Forever's is 0 in every bucket): druid 350-399 3.33%
  (37/1,110) vs 2.86%; warrior with Shield Block down 1.90% (8/422) vs 2.90% at 350-399 and 0.08% (1/1,293) vs 0
  with it up; paladin 350-399 3.91% (10/256) with Holy Shield up vs 1.75% and 4.92% (9/183) down vs 2.16%,
  400-439 2/324 vs ~0.6%, 440+ 0/378. One paladin (10 crits on 281 swings, expected 4.1; the same player blocks 83
  vs 103 expected) drives the low-Defense paladin excess; without that player paladin crit is 1.2/0.7.
- **Paladin block is ~5 points under the model in every state** (most players negative, not one outlier): neither
  aura 5.7/10.2 (n=265), Holy Shield only 35.5/40.5 (550), Redoubt only 31.0/40.6 (126), both 55.0/64.0 (200).
  Holy Shield's +30% fits (35.5 - 5.7); Redoubt's +30% at 5/5 looks like ~+25 (noisy). With no aura up the block
  is flat in Defense (paladin 5.1/5.5/6.0% at Defense 371/396/439; warrior Shield Block down 10.4/10.1/13.0% at
  357/389/426), which is what the sheet gives without Defense's 0.04% a point of block. That model takes the paladin
  block z from -4.6 to -1.8 and leaves warriors fine (+0.4). **Candidate rule for tank_rules / TR4: on Forever,
  Defense may add no block chance.** Needs more paladin swings with no aura up (TR4's data).
- **Paladin miss/dodge split** (per swing): miss 12.7/9.5 (+3.8), dodge 11.0/12.6 (-1.6); miss + dodge 23.8 vs 22.1
  (+1.3) with Grace of Air as at the pull, 24.2 with it always up (-0.3). The split stands at the logs' Insect Swarm
  uptime; the sum fits. No aura explains it (scan below). Moves nothing scored (tank_rules' DOCUMENT stands).
- **Aura scan** (every aura on the tanks, up-minus-down residual, |z| >= 2.5): ~20 hits out of several hundred
  tests, none consistent across outcomes or classes (e.g. druid Wild Heart dodge -2.8 on 60 swings, Moonkin Aura
  +3.4 miss / -3.2 dodge on 87). Nothing to model; the table is in sheet.md.

## Left open

- TB2: the boss's dodge on the tanks' swings (2.6% vs 1.0% warrior) and paladin parry while tanking 9.1% vs 13.1%.
- tank_rules / TR4: paladin block -5 points (Defense's block on Forever?), Redoubt's size, the paladin miss excess.
- 8 kills' Insect Swarm uptimes are the median (`debuffs` run stopped at its budget); refetch after the hour resets:
  `wcltanks.py --budget 30 debuffs avoid.json -o debuffs_all.json`.
