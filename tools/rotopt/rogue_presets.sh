#!/bin/sh
# Regenerates the rogue rotations in ui/rogue/apls from the rotopt templates. Run from the
# repo root with the settings file the optimizer should sim against (a RaidSimRequest or a UI
# settings export). The rotation itself does not depend on the settings, only the one sanity
# sim does.
#
#   tools/rotopt/rogue_presets.sh path/to/settings.json
set -e
settings=$1
gen() {
	template=$1
	name=$2
	knobs=$3
	shift 3
	go run --tags=with_db ./tools/rotopt -template "$template" -settings "$settings" -durs 300 \
		-eval -confirm-iters 100 -out ui/rogue/apls -name "$name" -knobs "$knobs" "$@" >/dev/null
	mv "ui/rogue/apls/${name}_300s.apl.json" "ui/rogue/apls/$name.apl.json"
	echo "wrote ui/rogue/apls/$name.apl.json ($knobs)"
}
# The plain Sinister Strike and Backstab rotations, which the rogue Go tests run. The UI dropped
# them, their variants and the level 30 rotations on 2026-10-31.
gen rogue_ss combat_sinister_strike ""
# The Backstab build the talent search settled on has no Subtlety talents, so the
# Ghostly Strike line is left out (it would only warn).
# Blade Flurry no longer waits for Slice and Dice. Under Forever's continuous energy that
# is worth 2 DPS at 300 sec, with ticks it was a tie.
gen rogue_bs combat_backstab "ghostly=0,bfSnd=0"

# The Level 60 rotations, searched at 180 sec on the generic boss (mksettings' Level 60 target, no
# creature type) and the synthetic Phase 1 sets with the
# mksettings rogue_combat, rogue_assassination and rogue_subtlety setups (knob search,
# talent search, knob search again). These need no settings argument, each builds its own.
# Seal Fate Swords is the Combat Swords one with 4 point Eviscerates.
#
# Searched again on 2026-11-02 (the knob search over 120, 180 and 300 sec together, -combined, 3000
# iterations, on each build's report request tools/dps_report/req/rogue__<id>.json, seeded from the
# knobs below as they were with the builder change applied; the race knobs and the cooldown alignment
# knobs held, since the swing rule does not touch them). Each change was kept only when it beat the old
# knobs by 2 standard errors at 20000 iterations on seeds 1 and 1000003 (the mean of the three lengths)
# and lost at no length. Since 2026-10-30 an extra attack keeps the swing timer (standards 28), so timing
# the builder right after a main hand swing only delays it: every builder now goes out whenever it is
# affordable (ssAfterSwing=0 and ssEnergy=0, bsAfterSwing=0 and bsEnergy=0, the rogue_bs defaults). At
# 120 / 180 / 300 sec, seed 1 (seed 1000003 within 0.8 of the same gain, the same sign everywhere):
# Combat Swords +6.2 / +5.1 / +5.3, Seal Fate Swords +4.0 / +3.9 / +4.0, Seal Fate Daggers +1.7 / +1.5 /
# +1.7, Mutilate +1.0 / +1.1 / +1.1, Subtlety +0.4 / +0.8 / +1.1. Combat Daggers needed its 100 energy
# pool off too (the swing timing off alone lost 1.2) and then also gained from no Vanish and a Slice and
# Dice refresh with 1 sec left (sndRefresh=1; each alone passed on seed 1 only, the pair on both): +2.1 /
# +1.9 / +1.9 in all. Those two cost Seal Fate Daggers 0.3, so it has its own
# rotation again, the Combat Daggers one with the Vanish and the 3 sec refresh. The searches kept every
# other knob: Hemorrhage before Rupture ties when off (-0.1 to -0.3 on both seeds; Rupture's ticks read
# Hemorrhage as they land since 2026-10-23, and the Hemorrhage builder keeps it up anyway), Subtlety's
# Hemorrhage at 40 energy and Seal Fate Daggers' Backstab at 90 won at 3000 iterations and lost at 20000.
gen60() {
	spec=$1
	gear=$2
	template=$3
	name=$4
	talents=$5
	knobs=$6
	settings=$(mktemp)
	go run --tags=with_db ./tools/rotopt/mksettings -spec "$spec" -gear "$gear" -apl level60_combat_daggers \
		-talents "$talents" -race Undead -duration 180 -out "$settings"
	go run --tags=with_db ./tools/rotopt -template "$template" -settings "$settings" -durs 180 \
		-eval -confirm-iters 100 -out ui/rogue/apls -name "$name" -knobs "$knobs" >/dev/null
	mv "ui/rogue/apls/${name}_180s.apl.json" "ui/rogue/apls/$name.apl.json"
	rm "$settings"
	echo "wrote ui/rogue/apls/$name.apl.json ($knobs)"
}
# Round 70753 phase 5 (2026-11-04, hit trade, orchestration/round_70753/hit_trade/rogue.md): the six builds moved onto hit steps of
# their sets (talents and knobs unchanged): Combat Swords level60_phase1_synthetic_swords_hit+2, Combat Daggers
# level60_phase1_synthetic_combat_daggers_hit+2, Seal Fate Swords level60_phase1_synthetic_seal_fate_swords_hit+3, Seal Fate Daggers
# level60_phase1_synthetic_daggers_hit+3, Subtlety level60_phase1_synthetic_subtlety_hit+2, Mutilate level60_phase1_synthetic_mutilate_hit+3;
# use those as -gear in the gen60 lines below for them.
# Round 70753 (2026-11-03, the November 2 notes' rework; the tree is server hotfix push 113483's (1.60.1.70707+hf) since 2026-11-04, strings remapped to its order):
# talents searched again in batches of 1 to 5 point moves (scratch script, 150 valid neighbours a round at
# 3000 iterations, the best checked at 10000 and kept for 2 standard errors), alternated with the knob
# search over 120, 180 and 300 sec together (-combined) until neither moved. The knobs below are the whole
# set the search left, so the file regenerates exactly what the presets carry. Numbers in ui/rogue/presets.ts.
# Searched again on 2026-11-15 for the Windfury Totem rule (standards 17: Sinister Strike, Backstab, Mutilate's
# main hand strike, Hemorrhage and Eviscerate roll the totem; Hack and Slash's extra attacks and off-hand strikes
# don't). Knob search over 120, 180 and 300 sec together (-combined, 2000 iterations) on the Slice and Dice,
# combo point, energy pooling, Shank and swing timing knobs, then the best near miss of each build at 20000
# iterations on seeds 1 and 1000003: nothing won all six cells by 1 DPS, so the knobs below stay. The new swing
# timing knobs stay off: mhGap=0.1 (main hand abilities 0.1 sec clear of a white swing) is +0.1 to +1.1 on seed 1
# and -0.1 to +0.3 on seed 1000003; preSwing (builders in the last 0.25 or 0.5 sec before a swing) loses up to
# 10.2 (Combat Swords) and evisPreSwing=0.5 up to 12.5. Combat Swords keeps Hack and Slash 5/5: each point moved
# to Improved or Vile Poisons costs about 6 DPS (945.0 against 938.9 at 4/5 and 911 at 0/5, combined, seed 1).
# Seal Fate Swords loses 22 to 70 taking Hack and Slash from Dual Wield Specialization or Venom.
# Searched again on 2026-12-05 for the Blizzard 2026-12-04 class tuning (t/2438971, live Dec 7), on each build's
# report request: the knob search (-combined over 120, 180 and 300 sec, 2000 iterations, race-only knobs frozen),
# then each changed knob put back alone at 20000 iterations (kept when it lost by 2 standard errors). Combined
# DPS before -> after: Subtlety 985.8 -> 1027.1 (vanishGarrote=1, new: Garrote out of Vanish and Shadowmeld when
# it isn't ticking, +20; ruptureCp=3, sndCp=4, preSwing=0.25, evisPreSwing=0.25; deathMarkCp=4 lost 1.3 put back),
# Seal Fate Daggers 939.8 -> 947.1 (vanishCp=9, evisCp=3, teaEnergy=20), Mutilate 957.3 -> 960.2 (vanishCp=9).
# Combat Swords (arSnd=6, +0.2 on two seeds) and Seal Fate Swords keep theirs. Talents: one point moves into
# Aggression, Vile Poisons, Improved Poisons and Serrated Blades from every talent, 3000 iterations at 180 sec:
# only Combat Daggers moved, Aggression 3/3 for a Weapon Expertise point (+3.0, its knobs then held).
# Searched again on 2026-12-10 on the Phase 1 requests (hit 12 to 15%, Grimstitch 5P), same method, kept when it
# won the mean by 2 standard errors on seeds 1 and 1000003 and lost at no length: Combat Swords arSnd=6 (+1.6 at
# 180 sec), Combat Daggers shankEnergy=65 (+0.5), Mutilate shankEnergy=85 (+0.5). The synthetic gear now gives a
# placeholder trinket (994202), so the on-use trinket id in the regenerated APLs was put back by hand.
# 2027-01-01 (user ruling 2027-01-01, the rotations played against Forever's Warcraft Logs; gains at 120 / 170 / 300 sec,
# 10,000 iterations on the report's requests, paired):
# - Combat Swords and Daggers: the Orc's Blood Fury waits for Blade Flurry, not Adrenaline Rush (bloodFuryHoldForBf=1).
#   Orc +3.1 / +0.8 / +0.7 and +2.8 / +1.0 / +0.7.
# - Seal Fate Daggers: Cold Blood from 4 combo points, not 5 (cbCp=4). +2.7 / +1.4 / +2.3: at 5 points it was ready and
#   unused in most fights (0.6 -> 1.0 uses at 170 sec).
# - Subtlety: Thistle Tea at 10 energy or less once Death Mark is ready within 6 sec (teaDeathMark=6, teaEnergy=10),
#   not at 0. +3.1 / +2.1 / +1.1.
gen60 rogue_combat level60_phase1_synthetic_swords rogue_ss level60_combat_swords 00530320201-3210032202012321551 "arEnergy=39,arSnd=6,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=1,bfSnd=1,bloodFuryHoldForAr=0,bloodFuryHoldForBf=1,bloodFurySnd=0,cbPool=0,cbSnd=6,eluneHoldForAr=1,eurekaCp=5,eurekaSnd=8,evisCp=5,evisEnergy=79,ruptureCp=0,ruptureSnd=6,shankEnergy=75,sndCp=1,sndRefresh=3,sndRefreshCp=5,ssAfterSwing=0,ssEnergy=0,teaEnergy=10,trinketHoldForAr=0,trinketSnd=0"
gen60 rogue_combat level60_phase1_synthetic_combat_daggers rogue_bs level60_combat_daggers 005203002-3203030202011321551-005 "arEnergy=49,arSnd=1,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=1,bfSnd=0,bloodFuryHoldForAr=0,bloodFuryHoldForBf=1,bloodFurySnd=0,bsAfterSwing=0,bsEnergy=0,cbPool=0,cbSnd=6,deathMarkCp=0,eluneHoldForAr=1,eurekaCp=0,eurekaSnd=8,evisCp=4,evisEnergy=79,ghostly=0,ghostlyAmbush=0,ghostlyGarrote=0,hemoFiller=0,hemoForRupture=1,mutilate=0,premedCp=9,ruptureCp=0,ruptureSnd=6,shankEnergy=65,sndCp=1,sndRefresh=1,sndRefreshCp=5,teaEnergy=10,trinketHoldForAr=0,trinketSnd=0,vanishCp=9,vanishPool=0"
gen60 rogue_combat level60_phase1_synthetic_daggers rogue_bs level60_seal_fate_daggers 0053032024105103-320303020201132 "arEnergy=59,arSnd=1,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=0,bfSnd=0,bloodFuryHoldForAr=1,bloodFurySnd=0,bsAfterSwing=0,bsEnergy=0,cbCp=4,cbPool=0,cbSnd=6,deathMarkCp=0,eluneHoldForAr=1,eurekaCp=0,eurekaSnd=8,evisCp=3,evisEnergy=79,evisPreSwing=0,ghostly=0,ghostlyAmbush=0,ghostlyGarrote=0,hemoFiller=0,hemoForRupture=1,mhGap=0,mutilate=0,preSwing=0,preSwingEnergy=80,premedCp=9,ruptureCp=0,ruptureSnd=6,shankEnergy=75,sndCp=1,sndRefresh=3,sndRefreshCp=5,teaEnergy=20,trinketHoldForAr=0,trinketSnd=0,vanishCp=9,vanishGarrote=0,vanishPool=0"
gen60 rogue_assassination level60_phase1_synthetic_mutilate rogue_mut level60_mutilate 00530320251451031-320303-005 "arEnergy=59,arSnd=0,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=0,bfSnd=0,bloodFuryHoldForAr=1,bloodFurySnd=0,bsAfterSwing=0,bsEnergy=0,cbPool=0,cbSnd=6,deathMarkCp=0,eluneHoldForAr=1,eurekaCp=5,eurekaSnd=8,evisCp=4,evisEnergy=79,evisPreSwing=0,ghostly=0,ghostlyAmbush=0,ghostlyGarrote=0,hemoFiller=0,hemoForRupture=1,mhGap=0,mutilate=1,preSwing=0,preSwingEnergy=80,premedCp=9,ruptureCp=0,ruptureSnd=6,shankEnergy=85,sndCp=3,sndRefresh=1,sndRefreshCp=3,teaEnergy=10,trinketHoldForAr=0,trinketSnd=0,vanishCp=9,vanishGarrote=0,vanishPool=0"
# Subtlety moved to Ghostly Strike on 2026-12-20, the way the top Subtlety logs play it (29 rogues with a 95+ parse on
# Hyjal's Ancient of Decay: every one takes Ghostly Strike and Dirty Deeds 2/2 and keeps Garrote up out of Ghostly Strike's
# window, 2.2 Garrotes a minute). Talents from the logs' most common build, then put to the sim on the report request
# (180 s, 20000 iterations, seeds 1 and 1000003): Improved Ambush 3/3 in place of Master of Deception 2/2 and Camouflage
# 1/3 (+2.7, the sim scores neither), and Improved Slice and Dice 3/3 in place of the logs' 2/3 (or Improved Expose Armor
# 2/2) and Lethality 1/2 (+9.9 over 2/3 and Lethality with Slice and Dice up; Lethality 1/2 for a Precision point ties, -0.1). New knobs: ghostlyWait (Ghostly Strike only
# once Garrote has stopped ticking, +29 over Ghostly Strike on cooldown), snd (no Slice and Dice) and deathMarkFirst. Knob
# search over 120, 180 and 300 sec (-combined, 2000 then 3000 iterations) from the old knobs with the Ghostly Strike lines on,
# once with Slice and Dice and once without: with it 1250.0 / 1250.3 on the two seeds, without it 1239.4 (its best talents,
# Improved Expose Armor 2/2 and Lethality 1/2 in Assassination; the Rupture and Death Mark thresholds also checked on a
# grid), so Slice and Dice stays. Most of the logs skip it (8 of 28 cast it, at about 17% uptime). DPS on the report request,
# old build -> new: 1184.0 -> 1272.7 at 120 sec, 1159.3 -> 1250.0 at 180, 1144.3 -> 1230.4 at 300.
gen60 rogue_subtlety level60_phase1_synthetic_subtlety rogue_sub level60_subtlety 00530301-320003-005203231321101151 "arEnergy=59,arSnd=0,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=0,bfSnd=0,bloodFuryHoldForAr=1,bloodFurySnd=0,bsAfterSwing=0,bsEnergy=40,cbPool=0,cbSnd=6,deathMarkCp=4,deathMarkFirst=1,eluneHoldForAr=1,eurekaCp=5,eurekaSnd=8,evisCp=5,evisEnergy=79,evisPreSwing=0.25,ghostly=1,ghostlyAmbush=0,ghostlyGarrote=1,ghostlyWait=1,hemoFiller=1,hemoForRupture=1,mhGap=0,mutilate=0,preSwing=0.5,preSwingEnergy=80,premedCp=1,ruptureCp=4,ruptureSnd=0,shankEnergy=65,snd=1,sndCp=1,sndRefresh=1,sndRefreshCp=4,teaDeathMark=6,teaEnergy=10,trinketHoldForAr=0,trinketSnd=0,vanishCp=3,vanishGarrote=1,vanishPool=1"
gen60 rogue_combat level60_phase1_synthetic_seal_fate_swords rogue_ss level60_seal_fate_swords 0053032024105103-321003220201132 "arEnergy=39,arSnd=1,berserkingHoldForBf=0,bfHoldForAr=0,bfPrepull=1,bfSnd=1,bloodFuryHoldForAr=1,bloodFurySnd=0,cbPool=0,cbSnd=6,eluneHoldForAr=1,eurekaCp=5,eurekaSnd=8,evisCp=4,evisEnergy=79,ruptureCp=0,ruptureSnd=6,shankEnergy=75,sndCp=1,sndRefresh=3,sndRefreshCp=5,ssAfterSwing=0,ssEnergy=0,teaEnergy=10,trinketHoldForAr=0,trinketSnd=0"
