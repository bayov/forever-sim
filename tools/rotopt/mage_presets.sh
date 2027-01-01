#!/bin/sh
# Regenerates the mage's Level 60 rotations in ui/mage/apls from the mage_arcane, mage_fire,
# mage_frost and mage_frostfire templates, with the knobs the searches over 120, 180 and 300 sec together settled on. Run
# from the repo root with a settings file for the spec (tools/rotopt/mksettings -spec mage_<spec>).
# The rotation itself does not depend on the settings, only the one sanity sim does.
#
#   tools/rotopt/mage_presets.sh path/to/settings.json
set -e
settings=$1
gen() {
	template=$1
	name=$2
	knobs=$3
	go run --tags=with_db ./tools/rotopt -template "$template" -settings "$settings" -durs 180 \
		-eval -confirm-iters 100 -out ui/mage/apls -name "$name" -knobs "$knobs" >/dev/null
	mv "ui/mage/apls/${name}_180s.apl.json" "ui/mage/apls/$name.apl.json"
	echo "wrote ui/mage/apls/$name.apl.json ($knobs)"
}
# Client 1.60.1.70425. Arcane Blast's stacks are spell damage, so Arcane keeps all 4 up: four
# Arcane Blasts at the start of each buff. Since the 2026-10-31 update a stack is 12% of Intellect
# for 18 sec and costs 100% more on the next (the fourth costs 4 times the first; 15%, 15 sec and
# 175% before). Until client 70707 it fell back to a single Arcane Blast below 20% mana; since
# Precision covers Arcane, keeping all four is +1.6 at 120 / 180 / 300 sec together. Arcane
# Missiles on a Missile Barrage proc (free and twice as fast) goes ahead of the Arcane Blasts, so a
# proc during the ramp isn't rolled over (+40.5 at 180 sec, the rotation auditor's pass 23).
# The cheaper stacks leave the mana for Arcane Wrath on cooldown (the 2026-11-01 search, with the
# talent and Accelerant: +35 at 120 / 180 / 300 sec together). Frostbolt is the filler (it beats Arcane Missiles once the missiles aren't
# free). No Evocation. The mana gems need no line: the sim gives the cooldown they share to the biggest restore,
# the Demonic Rune (since 2027-01-01, and so for every mage here; before, each had lines that kept the
# gems from going first). An Arcane Blast
# precast lands at the pull. When a Frostbolt would not land before the end (its cast plus 0.75
# sec), Fire Blast instead. Arcane stands at Fire Blast's 20 yd (standards 33), where Arcane
# Explosion (10 yd around the mage) would not reach, so the finisher no longer casts it (it was
# +2.3 at 180 sec in a sim that doesn't hold it to its radius).
# Round 70753 (2026-11-03): the build ended its fights with about 5000 mana, so Arcane Blast goes
# ahead of the Frostbolt filler while the mana is more than 75 a second of the fight left (mana the
# fight can't otherwise spend), and the talent search then took Arcane Meditation 3 and Incineration
# 5 for Ice Shards: +36.4 / +16.6 / +6.3 at 120 / 180 / 300 sec on two seed sets.
# Exploratory search (2026-11-03): Arcane Blast on Clearcasting (the free cast goes where four stacks
# make the cost five times the base), and Fireball as the filler in place of Frostbolt, the Frost
# points moved to Ignite 5 and Flame Throwing (talents 050205203100311531-5551-003): +4.5 / +8.3 /
# +7.5 at 120 / 180 / 300 sec on two seed sets. A knob search kept every other knob. The finisher
# pad is now Fireball's flight from 20 yd (0.85 sec, 0.75 for Frostbolt's); the same DPS either way.
# Round 70753 phase 5 (2026-11-04, hit trade): the Gnome wears the Arcane set's hit-1 step and Flame
# Throwing 1 moved to Master of Elements 1 (050205203100311531-5550000000001-003), same knobs: +7.4 /
# +7.6 / +7.6 (orchestration/round_70753/hit_trade/mage.md).
# Phase 1 gear (2026-12-10): Evocation below 10% mana once 60 sec of the fight are gone, where it had none.
# +0.0 / +0.0 / +21.1 at 120 / 180 / 300 sec (20,000 iterations). At 30 sec it was -1.3 at 180 sec.
# As the top players play it (2026-12-30, Forever's Warcraft Logs of the nine best Arcane parses on
# Ancient of Decay, all 32/16/3 with Pyroblast, Improved Fire Blast 2 and Heating Up in Fire): Fire
# Blast on cooldown (8 a minute in the logs and here) and Pyroblast at 3 Heating Up stacks, a 1.5
# sec cast (3 a minute in the logs and here; every logged Pyroblast took 1.33 to 1.54 sec). With
# talents 050205203100311531-525000012001-003 it is 1039.9 / 1164.6 at 170 / 75 sec (old build and
# rotation 963.9 / 1082.5); the knob search at 170 sec then took Arcane Blast ahead of the filler at
# 25 mana a second left, not 75, stacks only with over 6 sec left on the buff and Evocation below
# 30% mana: 1045.9 / 1165.1 / 1196.7 / 1084.0 at 170 / 75 / 60 / 120 sec (20,000 iterations, the
# report request), +82 / +83 / +76 / +85. On the first knobs (5,000 iterations) Accelerant 5 for
# Incineration 3 is 3 / 10 behind at 170 / 75 sec, Master of Elements for an Arcane Subtlety point
# 9 / 15, and Pyroblast at 2 stacks 48 / 71.
# Arcane Power goes at 3 Arcane Blast stacks and Presence of Mind in Arcane Power, each at once when the wait would cost
# a use (powerStacks=3, user ruling 2027-01-01, the rotations played against Forever's Warcraft Logs): +6.5 / +6.3 /
# +6.8 at 120 / 170 / 300 sec (10,000 iterations, paired). Before, both waited for an on-use trinket no set wears any
# more, and Presence of Mind went on an Arcane Wrath. The Skyborne High Order's own rotation
# (tools/dps_report/req/races) is this one plus prepullAt=1.47: remake it whenever these knobs change.
gen mage_arcane level60_arcane "blastFiller=25,blastClearcast=1,blastBuff=4,blastRefresh=6,barrageBeforeBlast=1,arcaneWrath=1,conserveMana=0,filler=3,missileBarrage=1,barrageFirst=0,evocationMana=30,evocationMinTime=60,prepull=1,powerStacks=3,pomWrath=1,finisher=1,finishPad=0.85,wand=1,pyroStacks=3,fireBlastMana=10"
# Scorch to 5 Fire Vulnerability stacks and again with under 9 sec left on them (5 sec until the
# 2026-11-03 knob search, round 70753: +1.4 / +0.6 / +1.5 at 120 / 180 / 300 sec on two seed sets),
# Pyroblast at 3 Heating Up
# stacks (a 1.5 sec cast), Arcane Missiles on Missile Barrage, Fire Blast above 10% mana (since
# 70425 every Fire Blast adds a Heating Up stack, two on a crit), Fireball. Evocation below 20% mana
# with 90 sec of the fight left. Combustion waits for the 5th stack, so its
# crits go on spells that take all 15%, and so does Blood Fury (Orc +2.8 / +2.2 / +1.5 at 120 / 180 /
# 300 sec, nothing for other races). When a Fireball would not land before the
# end (its cast plus 1.25 sec, the Fireball's flight from Fire's 30 yd; 1.04 from 25 yd before
# 2026-11-02, +0.6 / +0.4 / +0.3 at 120 / 180 / 300 sec), Fire Blast and Scorch instead.
# Phase 1 gear (2026-12-10): Evocation below 30% mana, not 20%: +0.0 / +0.1 / +2.0 at 120 / 180 / 300 sec.
# With the Manaflare 4P and 5P (2026-12-10, second pass): Evocation while more than 60 sec are left, not 90:
# +0.0 / +5.6 / +0.3 at 120 / 180 / 300 sec (20,000 iterations).
# Berserking no longer waits for the 5th stack (racialAfterScorch=2, user ruling 2027-01-01, the rotations played
# against Forever's Warcraft Logs): the wait cost a second use in some fights. Troll +4.0 / +2.9 / +1.8 at 120 / 170 /
# 300 sec (10,000 iterations, paired).
gen mage_fire level60_fire "scorchRefresh=9,pyroStacks=3,fireBlastMana=10,fireBlastHeating=0,missileBarrage=1,filler=1,evocationMana=30,evocationMinTime=60,cooldownsAfterScorch=1,racialAfterScorch=2,blastBuff=0,arcaneWrath=0,finisher=1,finishPad=1.25,wand=1"
# Frostbolt to Ice Barrier (the launch realms' 2026-10-30 hotfix: Frigid Power 15% Frost damage for
# a minute from each Ice Barrier, 5% more while the shield holds, Ice Lance 4 times the damage on a
# Frozen target). Ice Barrier goes up before the pull and again when Frigid Power has under 2 sec
# left (6 before 2026-11-22), so Frigid Power never drops. Ice Lance goes on the last Fingers of
# Frost charge as the Frostbolt completes (the charge is spent a spell batch after the cast, so
# the Frostbolt and the Ice Lance both read the target as Frozen): +5 at 120 / 180 / 300 sec
# together over Ice Lance on every charge, now that Ice Lance does 4 times the damage. The build
# has no Arcane Blast, so the blastBuff knob adds nothing. No Evocation (the mana lasts). When a
# Frostbolt would not land before the end (its cast plus 1 sec), Ice Lance instead. The wand only
# when nothing else can go.
# Round of 2026-11-22 (Ice Lance's spell power coefficient is 0.11 under Forever, from 0.429, so it
# hits about a quarter as hard; 834.6 at 180 sec after that change): Ice Lance stays on the last
# charge as a Frostbolt completes (over 120 / 180 / 300 sec together, on the new talents: no Ice
# Lance is -28, every charge -6, the last charge without waiting for the Frostbolt -0.1). The
# talent search over the three together moved Arcane Concentration 2 and Arcane Meditation to
# Missile Barrage 2 and Incineration 5 (050203203-5-253500230111301211), so Arcane Missiles takes
# Missile Barrage's procs; the build still ends a 180 sec fight with 5000 mana. The knob search on
# it then refreshes Ice Barrier with 2 sec of Frigid Power left, not 6 (+0.7). Together +3.9 /
# +3.9 / +4.0 at 120 / 180 / 300 sec (seed 1, 40,000 iterations; +3.5 / +3.6 / +3.9 on seed
# 7777). Fire Blast on cooldown still loses (-11 above 80% mana).
gen mage_frost level60_frost "iceLance=4,missileBarrage=1,fireBlastMana=0,evocationMana=0,evocationMinTime=90,blastBuff=3,blastRefresh=9,arcaneWrath=0,finisher=1,finishPad=1,iceBarrier=2,iceBarrierRefresh=2,iceBarrierPrepull=1,wand=1"
# Scorch to 5 Fire Vulnerability stacks and again with under 7 sec left on it, Pyroblast at 3
# Heating Up stacks, Ice Lance on the last Fingers of Frost charge (ahead of Scorch and Pyroblast;
# the first charge goes on a Frostfire Bolt, which the charge makes a Shatter crit), Frostfire
# Bolt. Since 70425 every Fire Blast adds a Heating Up stack, so Fire Blast goes on cooldown above
# 40% mana (80% until 2026-11-22), and below that with the mana the fight can't use (above 70 a
# second of the fight left). Evocation below 10% with more than 75 sec of the fight left. Once
# Evocation is spent or no longer worth it (75 sec or less left, the same cutoff, so the two lines
# are one decision) and the mana is under 30 a second of the fight left, rank 2 Frostfire Bolt
# (285 mana for 9% less damage). The 2026-10-23 knob search (120, 180 and 300 sec together, after
# the Fingers of Frost batch timing) moved Ice Lance to the last charge, Evocation from 20% and 45
# sec, and the rank 2 line from 60 a second: +15 / +44 / +39 at 120 / 180 / 300 sec on both seed
# sets. The rank 2 line read 60 sec while Evocation read 90
# sec, so with 60 to 90 sec left and Evocation ready neither went (full-rank bolts drained the
# mana, the wand finished); one cutoff searched at 180 +- 20 sec (2026-10-28, 8 seeds x 2500): 70
# to 90 tie there (+0.5 to +0.9), 60 loses 3.1, and 75 gains most at 210 / 240 sec (+10.2 / +7.4,
# 0 at 120 / 150 / 300). When a
# Frostfire Bolt would not land before the end (its cast plus 1.5 sec), Ice Lance instead, and the
# wand when out of mana.
# Round of 2026-11-22 (Ice Lance's spell power coefficient is 0.11 under Forever, from 0.429;
# 1005.8 at 180 sec after that change): Ice Lance is now worth little here (no Ice Lance is -3.6
# over 120 / 180 / 300 sec together, every charge -17, as the Frostfire Bolt completes -1), but
# it stays on the last charge ahead of Scorch and Pyroblast. Fire Blast goes on cooldown above 40%
# mana, not 80%. The talent search over the three together then moved Burning Soul 3 (pushback)
# to Incineration 5 (Fire Blast and Scorch crit; -5550000103013303-0235000311203002), and the knob
# search on it kept every knob. Together +3.4 / +1.7 / +7.2 at 120 / 180 / 300 sec (seed 1,
# 40,000 iterations; +3.5 / +1.8 / +7.3 on seed 7777). Leaving Fingers of Frost, Shatter and Ice
# Lance for 12 Arcane points (Improved Channeling, Arcane Subtlety, Arcane Concentration or
# Missile Barrage) is still 83 to 133 behind. The 40% threshold loses about 14 at 480 sec, where
# the mana runs short; kept (2026-11-23), since the report is tuned at 120 / 180 / 300 sec.
# Phase 1 gear (2026-12-10): Evocation below 30% mana, not 10%: +0.0 / +4.8 / +1.0 at 120 / 180 / 300 sec
# (40% was +8.4 at 180 sec but -3.9 at 300 sec).
gen mage_frostfire level60_frostfire "scorchRefresh=7,pyroStacks=3,pyroMana=0,iceLance=2,missileBarrage=1,fireBlastMana=40,evocationMana=30,evocationMinTime=75,lowManaRank=30,fireBlastSurplus=70,iceLanceFirst=1,blastBuff=0,arcaneWrath=0,finisher=1,finishPad=1.5,wand=1"
