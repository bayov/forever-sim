#!/bin/sh
# Regenerates the enhancement shaman presets in ui/enhancement_shaman/apls that come from
# the shaman_enh template. The level 60 one is the optimizer's best on the Phase 2 gear
# and the Level 60 talents. The level 20 presets were dropped on 2026-10-05, and the level 30
# ones on 2026-10-31.
# The hand written air totem presets are not touched. Run from the repo root with the
# settings file the optimizer should sim against (a RaidSimRequest or a UI settings
# export). The rotation itself does not depend on the settings, only the one sanity sim
# does.
#
#   tools/rotopt/shaman_presets.sh path/to/settings.json
#
# The elemental rotations at the end are written the same way.
set -e
settings=$1
# Since the rotation auditor's pass 23 (2026-10-16) the Level 60 lines below write the same actions
# as the shipped Level 60 APLs in ui/*_shaman/apls (Lightning Shield before the pull and its recast
# gates, the totem recasts that stop 20 sec before the end, Searing or Magma Totem before the pull
# after the shield: totemMinTime, shield, prepullShield=2, prepullFireLead, waterTotemMinTime,
# shieldMinMana, shieldMinTime). Some shipped notes were shortened by hand and read differently. The
# templates pick each spell's top rank from the sim's tables, so the client 70425 Lava Burst and Mana
# Tide Totem top ranks (1326047, 1325256) come out right.
# Standards 23 (user ruling 2026-10-15): there is no shaman totem duty. Every shaman drops its own
# party's totems, like a warrior's Sunder: Strength of Earth, Windfury and Mana Spring for the melee
# party, Mana Spring for the caster party.
gen() {
	name=$1
	knobs=$2
	shift 2
	go run --tags=with_db ./tools/rotopt -template shaman_enh -settings "$settings" -durs 300 \
		-eval -confirm-iters 100 -out ui/enhancement_shaman/apls -name "$name" -knobs "$knobs" "$@" >/dev/null
	mv "ui/enhancement_shaman/apls/${name}_300s.apl.json" "ui/enhancement_shaman/apls/$name.apl.json"
	echo "wrote ui/enhancement_shaman/apls/$name.apl.json ($knobs $*)"
}
# Windfury Totem for the group (since the 2026-11-10 hotfixes it also procs for the shaman beside its own
# Windfury Weapon; before, Windfury Weapon turned the totem's buff off for the shaman), Fire Nova after the shocks above 20% mana and Mana Spring Totem:
# 839.2 at 180 sec on 2026-10-07, where Searing Totem was 792.0. Fire Nova is a spell with
# its own cooldown under Forever.
#
# On 2026-10-06 we gave Fire Nova the free cast from Clearcasting (Elemental Focus): a line
# right after Stormstrike, and Fire Nova below the 20% floor too while Clearcasting is up.
# We also put Flame Shock ahead of the Maelstrom Weapon Lightning Bolt. On the synthetic set
# with potions that is +0.9 at 180 sec, +4.6 at 300 and +6.8 at 600 (900.1 at 300 sec), and
# +8 to +12 without potions. Holding the bolt or Earth Shock for the next Stormstrike mark
# lost 2 to 11 at every length, because the mark already lands on about 20 of the 22
# Stormstrikes. The Water Shield and Mana Tide builds below have no Elemental Focus, and
# Flame Shock first is within noise there, so they keep the old order.
#
# From 2026-10-08 to 2026-10-16 the builds started the fight with their totems already down for
# free (the Enhancement option StartingTotems), so the rotations left them out of the prepull
# actions. The game has no such thing, so the option is gone and the totems are back in the
# prepull actions (prepullTotems=1). The apls/*.apl.json files put the shield after the totems,
# so the fire totem goes down last (Searing at -1.5 sec, Magma at -1 sec).
#
# On 2026-10-13 (the standards 1b gear round) the knob search moved the fire totem from
# Flametongue Totem to Searing Totem (with fireTotemMinTime 10): 801.8 against 795.9 at 180 sec
# with Windfury Totem kept for the group. Flametongue Totem holds the same weapon buff slot as
# Windfury Totem. Searing goes down at the pull, so the Level 60 builds have no fire starting totem.
# Rage of the Farseer goes on cooldown since 2027-01-01. From the rotation auditor's cooldown pass until
# then it waited for the on-use trinket (rageHoldForTrinket), +0.7 to +1.3 at 300 sec with the synthetic
# attack power trinket. The sets wear no such trinket, so the line's condition was dropped and it went on
# cooldown already. With Chained Essence of Eranikus worn, going at once is +1.6 / +0.4 / -0.2 / +0.5 / +0.6
# at 120 / 170 / 300 / 420 / 600 sec (batch 19 of the log audits, 2027-01-01).
# Fire Nova outside Clearcasting needs 12 mana a second left in the fight in place of the 20%
# floor (fireNovaManaPerSec=12, the rotation auditor, 2026-10-15): +0.4 / +2.2 / +1.7 on Level 60
# and +0.5 / +2.2 / +0.3 on Imp GW at 120 / 180 / 300 sec, paired at 20000 iterations.
# With the raid's Flametongue Totem (standards 25, the user's ruling 2026-10-16) Magma Totem beats
# Searing Totem on the Level 60 build (fireTotem=2, fireTotemMinTime=2: +28.5 / +19.0 / +12.7 at
# 120 / 180 / 300 sec; Trial by Fire's 20 sec on Magma Totem since client 70425 helps), and Earth Shock
# waits for the Stormstrike mark (earthShockHold=1, +0.3 to +1.5 more), paired at 20000 iterations on two
# seed sets. A knob search that could drop Windfury Totem dropped it; the builds keep it for the party.
# Lightning Bolt at 5 Maelstrom Weapon stacks after the shocks (earthShockBeforeBolt=1, rotation pass
# 2026-10-16): +0.2 to +1.2 on Level 60 and +0.1 to +1.0 on Imp GW at every length, two seed sets.
# Regear round (2026-10-23, the 8% melee cap, Totem of the Storm, Fire Nova's hits a proc): Earth Shock no
# longer waits for the Stormstrike mark (earthShockHold=0), paired at 20000 iterations on seeds 1 and 1000003:
# Level 60 +1.5 / +0.3 / +0.9 and +2.1 / +0.9 / +0.8 at 120 / 180 / 300 sec, Imp GW +1.6 / +0.6 / +0.4 and
# +2.1 / +0.9 / +1.0, both on their new talents (Improved Stormstrike 2 for Tidal Focus 1).
# Round 70753 (the November 2 notes): the bolt no longer waits for Earth Shock (earthShockBeforeBolt=0):
# Level 60 +0.9 to +1.3 / +2.8 to +3.1 / +2.6 to +2.8 and Imp GW +0.8 to +2.6 / +2.6 to +4.2 / +2.7 to
# +3.9 at 120 / 180 / 300 sec, paired at 20000 iterations on two seed sets.
# Round 70753 exploration: Earth Shock waits up to 1 sec for the Stormstrike mark again (earthShockHold=1),
# shipped on the user's call though it is under the 1 DPS bar. Paired at 20000 iterations on seeds 1 / 1000003:
# Level 60 +0.1 / -0.7, +0.2 / -0.7, 0.0 / 0.0 and Imp GW -0.4 / +0.2, +0.1 / +0.5, +0.6 / +1.3 at
# 120 / 180 / 300 sec, a wash on Level 60 and about +0.4 on Imp GW.
# Round 70753 phase 5 (2026-11-04, hit trade, orchestration/round_70753/hit_trade/shaman.md): Level 60, Water Shield and
# Mana Tide moved to new talents and a hit step (hit-3, hit-4, and hit-4 on the Burning Totem set; settings files in
# tools/dps_report/req), same knobs: +7.8 / +5.9 / +3.6, +6.4 / +6.1 / +5.3 and +3.5 / +5.2 / +8.5 at 120 / 180 / 300 sec.
# Imp GW and both Elemental builds are unchanged.
# Round 70753 re-search after the November 10 hotfixes (Stormstrike back to 8 sec, Mental Dexterity 100%, Windfury Totem
# procs beside Windfury Weapon): the bolt waits for Earth Shock again (earthShockBeforeBolt=1), Earth Shock no longer
# holds for the mark (earthShockHold=0) and Fire Nova's mana budget is 16/sec (was 12). With the new talents
# (Reverberation 3 for Convection 3) Level 60 is +21.2 / +19.0 / +15.0 and +20.6 / +18.5 / +14.9, Imp GW +20.6 / +18.4 /
# +15.0 and +22.2 / +19.5 / +14.7 at 120 / 180 / 300 sec on seeds 1 / 1000003, 20000 iterations.
# fireNovaManaPerSec=16 alone is 0.0 at 120 and +0.3 to +1.5 at 180 / 300.
# Re-search after the Nov 13 log audit (Windfury Weapon's attacks roll Windfury Totem, Flametongue Weapon rank 6 cut):
# no knob moves on Level 60 or Imp GW (none past 0.7 at 3000 iterations, none that held at 20000 iterations on both
# seeds). On Level 60 Windfury Weapon + Windfury Totem + Magma Totem leads Flametongue Weapon by 130 to 134, Rockbiter
# by 130 to 133, Searing Totem by 18 to 30 and Flametongue Totem in Windfury Totem's place by 133 to 147 at 120 / 180 /
# 300 sec (Flametongue Weapon is 119 to 133 behind on the other three builds).
# Re-search after Windfury Totem's Forever rule (every landed main hand hit rolls it, Stormstrike's strike too, 100 ms
# cooldown): Stormstrike waits for Windfury Weapon's 1.5 sec cooldown and lets the lines below it go meanwhile
# (stormstrikeWfHold=1.5, stormstrikeWfIdle=0). At 120 / 180 / 300 sec on seeds 1 / 1000003, 20000 iterations: Level 60
# +1.8 / +1.7 / +1.6 and +1.7 / +2.1 / +1.6, Imp GW +1.4 / +1.6 / +1.6 and +1.5 / +2.1 / +1.9. Idling through the hold
# instead is +0.5 to +1.7. Keeping Stormstrike off the totem's 100 ms after a swing or a proc (stormstrikeTotemGate 1 to
# 4) is -0.3 to +1.3, never a win at all six past 1 DPS: the sim seldom puts a Stormstrike there (5 of 146 in a 20 min
# fight). No other knob moves.
# Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7 (Maelstrom Weapon +3% Lightning Bolt damage per stack
# per rank and spell hit): the bolt still goes at 5 stacks (maelstromStacks=5; 4 is -15 / -17 / -21 and 3 is -40 /
# -44 / -47 at 120 / 180 / 300 sec, 5000 iterations), and a knob search on Level 60 moved nothing that held:
# stormstrikeTotemGate=2 is +2.0 / +1.6 / +0.3 and +0.8 / +1.1 / +0.7 at 20000 iterations on seeds 1 / 1000003.
# 2026-12-06 (user, paired sims by the round's parent): the Maelstrom Weapon bolt at 5 stacks goes ahead of Earth Shock
# (earthShockBeforeBolt=0). Level 60 +1.65 / +1.30 / +1.24 (+-0.17) at 120 / 180 / 300 sec, seed 1, 20000 iterations; at 180 sec Imp GW +1.57,
# Water Shield +2.41, Mana Tide +1.74 (+-0.14 to 0.17). Magma keeps Fire Nova after Earth Shock: fireNova=2 writes the same
# order as fireNova=1 did next to the old Earth Shock-first order. Bolt above Flame Shock or Stormstrike loses.
# Stormstrike hold (2026-12-27, client 71619): with casting haste (the tier two-piece's 1%) the spell GCD is under
# 1.5 sec, and a shock or Fire Nova started just before Stormstrike's cooldown is back pushed it later each time. No
# line below Stormstrike starts while its cooldown comes back within stormstrikeCdHold sec. Paired, 10 x 10000
# iterations at 170 sec (labeled rands): Level 60 +0.08 / +0.10 / -0.02 at 0.2 / 0.15 / 0.3, Imp GW +0.19 (+-0.03 to
# 0.05); without Arcanum of Rapidity -0.03 and +0.10 at 0.2. Water Shield +0.90 / +1.11 at 0.2 / 0.3, Mana Tide +0.77 /
# +0.91; without Arcanum +1.10 and +0.98 at 0.3. Holds from 0.75 sec lost 20 on Level 60 (Earth Shock misses its cooldown).
# Same pass, both losing at 6 x 10000 on Level 60 and Water Shield: keeping the mark from Earth Shock for the bolt at 3 or 4
# Maelstrom Weapon stacks (earthShockSaveMark) -26 / -20 and -10 / -6, -7 / -4 with Flame Shock refreshed up to 6 sec early
# meanwhile, Fire Nova as the filler no change; holding the 5-stack bolt for the next Stormstrike mark (maelstromHold)
# within 0.5 / 1 / 2 sec -0.5 / -0.9 / -3.0 and -0.6 / -1.2 / -4.2, about 1 / 2 / 3.5 Maelstrom Weapon stacks lost a fight.
gen optimized "shock=4,airTotem=2,fireTotem=2,fireTotemMinTime=2,earthShockHold=0,fireNova=2,fireNovaMana=20,waterTotem=1,flameShockFirst=1,fireNovaClearcast=2,prepullTotems=1,fireNovaManaPerSec=16,totemMinTime=20,shield=1,prepullShield=2,prepullFireLead=1.5,earthShockBeforeBolt=0,stormstrikeWfHold=1.5,stormstrikeWfIdle=0,stormstrikeCdHold=0.2" -level 60
# The Water Shield and Mana Tide talent builds have no Improved Fire Nova, so Magma Totem
# beats Searing Totem there (899.7 against 879.5 at 180 sec on the Water Shield build). A
# new Magma Totem goes down with as little as 10 sec left.
# Since the rotation auditor's pass 23 (2026-10-16) a new Magma Totem goes down with as little as 2 sec
# left (fireTotemMinTime=2): +1.17 / +0.88 / +0.55 at 120 / 180 / 300 sec on Water Shield and +0.63
# at 180 on Mana Tide, paired at 20000 iterations on two seed sets.
# Flame Shock ahead of the bolt (flameShockFirst=1) on the Water Shield build since the raid's
# Flametongue Totem: +3.0 to +3.5 / +2.3 to +2.9 / +1.6 to +2.3 on two seed sets.
# Since 2026-10-16 Flame Shock goes ahead of Stormstrike and the bolt after Earth Shock (flameShockFirst=2,
# earthShockBeforeBolt=1): +1.3 to +1.9 on Water Shield at every length, two seed sets.
# Round 70753: Flame Shock no longer goes ahead of Stormstrike (flameShockFirst=0) and Magma Totem goes
# down 1.5 sec before the pull (prepullFireLead=1.5): +0.5 to +0.8 / 0 to +1.3 / +0.5 to +1.1 at 120 /
# 180 / 300 sec, paired at 20000 iterations on two seed sets.
# Re-search after the Nov 13 log audit (Windfury Weapon's attacks roll Windfury Totem, Flametongue Weapon rank 6 cut):
# Flame Shock goes ahead of Stormstrike again (flameShockFirst=2): +3.0 / +1.4 / +1.2 and +2.0 / +1.4 / +0.4 at 120 / 180 /
# 300 sec on seeds 1 / 1000003, 20000 iterations.
# Windfury Totem's Forever rule re-search: the same Stormstrike hold for Windfury Weapon (stormstrikeWfHold=1.5,
# stormstrikeWfIdle=0), +1.2 / +0.9 / +1.2 and +2.2 / +2.1 / +2.4 on Water Shield at 120 / 180 / 300 sec on seeds 1 /
# 1000003, 20000 iterations.
# The Stormstrike hold as on optimized, 0.3 sec (see there).
gen magma "shock=4,airTotem=2,fireTotem=2,fireTotemMinTime=2,fireNova=2,fireNovaMana=20,waterTotem=1,earthShockFlameShockLeft=1,flameShockFirst=2,earthShockBeforeBolt=0,prepullTotems=1,totemMinTime=20,shield=1,prepullShield=2,prepullFireLead=1.5,stormstrikeWfHold=1.5,stormstrikeWfIdle=0,stormstrikeCdHold=0.3" -level 60
# On 2026-10-12, on the searched Water Shield build (050031-053030031005112151-052030001), Fire
# Nova ahead of the shocks is +2.7 here too, and holding Earth Shock while Flame Shock has 1 sec
# or less left (so the shock cooldown is back when the DoT runs out) +1.0: 762.3 as the mean of
# 120, 180 and 300 sec, from 758.6. The hold is +1.1 on the Mana Tide build. On the Level 60
# build it does nothing, and longer holds lose (4 sec is 8.5 behind), because Earth Shock spends
# the Stormstrike mark.
# Both builds pay for Water Shield, so since 2026-10-12 they put it up before the pull (1.5 sec before the first totem) and
# again whenever it is down below 50% mana (the rotation auditor's finding). It only does
# anything when something hits the shaman: with the Enhancement option of 6 raid damage hits a
# minute it is +0.0 / +0.5 / +4.1 on the Water Shield build at 120 / 180 / 300 sec, and a wash
# on the Mana Tide build. Recast at any mana it is 1.4 behind at 120 sec. These two builds start
# with Magma Totem 1 sec before the pull: mksettings -spec enh writes Flametongue Totem, so set
# the starting fire totem to Magma Totem in the settings file to reproduce their numbers.
# Magma Totem with Mana Tide Totem at 20% mana, for the Mana Tide talent build. Fire Nova
# goes ahead of the shocks here (fireNova=1): +4.4 at 180 sec and +1.7 at 300 on 2026-10-08.
# On the Water Shield build that was +1.7 at 180 sec and even at 300, so magma keeps it after.
# Fire Nova after the shocks (fireNova=2) on the Mana Tide build since the raid's Flametongue Totem:
# +0.7 to +2.5 / +1.1 to +2.2 / +1.1 to +1.8 on two seed sets.
# Round 70753 re-search after the November 10 hotfixes: Flame Shock ahead of Stormstrike (flameShockFirst=2), the bolt
# after Earth Shock (earthShockBeforeBolt=1) and no Earth Shock hold for the DoT's end (earthShockFlameShockLeft=0):
# +2.8 / +1.9 / +2.0 and +2.7 / +2.4 / +2.0 at 120 / 180 / 300 sec on seeds 1 / 1000003, 20000 iterations.
# Windfury Totem's Forever rule re-search: the same Stormstrike hold for Windfury Weapon, +1.6 / +1.3 / +1.3 and +1.8 /
# +1.6 / +1.5.
# The Stormstrike hold as on optimized, 0.3 sec (see there).
gen mana_tide "shock=4,airTotem=2,fireTotem=2,fireTotemMinTime=2,fireNova=2,fireNovaMana=20,waterTotem=1,manaTideMana=20,earthShockFlameShockLeft=0,flameShockFirst=2,earthShockBeforeBolt=0,prepullTotems=1,totemMinTime=20,shield=1,prepullShield=2,prepullFireLead=1,stormstrikeWfHold=1.5,stormstrikeWfIdle=0,stormstrikeCdHold=0.3" -level 60

# The elemental presets in ui/elemental_shaman/apls, from the shaman_ele template. Mana Spring and
# Searing Totem, Flame Shock when its DoT is down, Lightning Bolt, a lower rank once the mana would not
# last the rest of the fight (lightningBoltDownrankManaPerSec, below), and Chain Lightning on cooldown
# (chainLightning=3, below). The November 2 development notes removed Lava Burst
# (its line and lavaBurstFlameShockLeft are gone). Chain Lightning under them is 1.45 times a bolt for
# 2.25 times the mana: on cooldown -80.6 and only under Lightning Mastery -35.6 at the mean of 120 /
# 180 / 300 sec (3000 iterations, round 70753). The fight opens with Mana Spring at -3.9 sec, a Lightning
# Bolt at -2.9 (it lands 0.1 sec into the fight) and Searing Totem at -0.9 (prepullBolt=1). Mana Tide
# Totem goes down at 10% mana on the Mana Tide talents (manaTideMana, below). An Earth
# Shock ends the fight once a Lightning Bolt (cast plus about 1 sec of flight) would not land in time
# (earthShockFinish=1, the rotation auditor, 2026-10-15): +5.8 / +3.4 / +1.7 at 120 / 180 / 300 sec
# on Level 60 and +5.7 / +3.4 / +1.8 on Mana Tide, paired at 20000 iterations.
gen_ele() {
	name=$1
	knobs=$2
	go run --tags=with_db ./tools/rotopt -template shaman_ele -settings "$settings" -durs 300 \
		-eval -confirm-iters 100 -out ui/elemental_shaman/apls -name "$name" -knobs "$knobs" -level 60 >/dev/null
	mv "ui/elemental_shaman/apls/${name}_300s.apl.json" "ui/elemental_shaman/apls/$name.apl.json"
	echo "wrote ui/elemental_shaman/apls/$name.apl.json ($knobs)"
}
# Lightning Shield at -5.4 sec and again in the fight with half the mana and a minute left
# (shield=1, shieldMinMana=50, shieldMinTime=60, prepullShield=1), and Mana Spring not recast in the
# last 20 sec (waterTotemMinTime=20). Since the rotation auditor's pass 23 (2026-10-16) no new Flame
# Shock with less than 9 sec left (flameShockMinTime=9), and Mana Tide Totem at 10% mana: +2.43 /
# +1.06 / +0.30 at 120 / 180 / 300 sec on Mana Tide, and the Flame Shock gate +2.50 / +0.70 / +0.71
# on Level 60, paired at 20000 iterations on two seed sets.
# Since the APL intent pass (standards 31, 2026-10-28) rank 8 goes once the mana would not last the rest
# of the fight at 30 mana a second (20 on Mana Tide, whose talents spend less), in place of below 20%
# mana, which came too late in a long fight: the pool went on rank 10 until the floor, then rank 8 could
# not stretch what was left. On Mana Tide the totem's 1160 mana counts while it is ready (with the
# pure per-second rule the bolts downranked for mana the tide would still give: -0.5 / -5.4 at 300 /
# 360 sec at 20 mana a second, -6.6 / -8.9 at 28), and neither downranks under Clearcasting (+0.1 to
# +0.3 at 240 sec and over). Searched over 120, 150 to 300 sec in 30 sec steps, 360 and 180 ± 20 (8 seeds
# x 2500 iterations, paired): Level 60 needs 28 or more to hold at 210 and 240 (24: -0.5 / -1.2) and
# loses ground at 300 above 30; Mana Tide needs 22 or less at 300 (24: +1.0, 26: -1.3).
ele60="chainLightning=3,prepullBolt=1,earthShockFinish=1,waterTotemMinTime=20,shield=1,shieldMinMana=50,shieldMinTime=60,prepullShield=1,flameShockMinTime=9"
# Round 70753: Level 60 drops one rank (rank 9) in place of two once the mana runs short
# (lightningBoltDownrank=1, the cheaper ranks 8 and 9 deal 0.78 of Era's now): 0 / 0 / +5.0 to +5.3 at
# 120 / 180 / 300 sec, paired at 20000 iterations on two seed sets. Mana Tide keeps rank 8.
# Blizzard 2026-12-04 class tuning (t/2438971), live Dec 7: Call of Thunder halves Lightning Bolt's and Chain
# Lightning's mana cost, and both builds end a 300 sec fight with about 6000 mana. Downranking only costs now
# (lightningBoltDownrank=0): Level 60 +4.1 at the mean of 120 / 180 / 300 sec (3000 iterations) and +25 / +28 at
# 480 / 600; Mana Tide never reached its downrank rule or 10% mana up to 300 sec, +25 / +38 at 480 / 600. Chain
# Lightning still loses with the mana to spare: -18 / -19 / -12 on cooldown and -30 / -31 / -26 under Lightning
# Mastery at 120 / 180 / 300 sec (5000 iterations). Lightning Mastery stays on cooldown (2 min now).
# Since 2027-01-01 both cast Chain Lightning on cooldown ahead of Lightning Bolt while Lightning Mastery isn't up
# (chainLightning=3, user ruling 2027-01-01; six top Elemental players on Forever's Warcraft Logs cast it for 12% of
# their Lightning Bolts and Chain Lightnings on one target). Level 60, with no Mana Tide, casts it only when the mana
# after it still pays for Lightning Bolts to the end, or under Clearcasting (chainLightningSpare=1): without that it runs
# dry from 420 sec. Level 60 +9.5 / +7.8 / +5.9 and Mana Tide +10.2 / +10.2 / +10.3 at 120 / 170 / 300 sec (10,000
# iterations, paired). The losses above all count its casts under
# Lightning Mastery.
gen_ele level60 "$ele60,chainLightningSpare=1,lightningBoltDownrank=0"
gen_ele level60_mana_tide "$ele60,lightningBoltDownrank=0,manaTideMana=10"
