#!/bin/sh
# Regenerates the Level 60 warrior rotations in ui/warrior/apls from the warrior_fury and
# warrior_arms templates, with the knobs the searches settled on (2026-10-13 with Forever's normalized Rage at s = 0.5, 180 sec,
# re-searched and kept on 2026-10-23 with the 8% hit sets, the natural flasks and the Charge opener,
# and re-searched on 2026-10-25 with flat Rage (s = 0, the user's ruling; standards 21): Rage-starved,
# Fury queues Heroic Strike from 80 Rage (55 before) and in the execute phase too, Bloodrages under
# 20, holds Death Wish for the last 33 sec and the trinket's last use for the last 30; two-hand Fury
# takes Berserker Rage under 30 for its Rage (Improved Berserker Rage 2) and Slams from 45; Arms
# Bloodrages under 20 and Hamstrings from 30 (10 since 2026-10-30, below);
# the synthetic Phase 1 sets and the Level 60 talents, see ui/warrior/presets.ts).
#
#   tools/rotopt/warrior_presets.sh
#
# Since 2026-12-30 each rotation is written against the DPS Report request that plays it (the ids after its
# knobs, tools/dps_report/req/<id>.json, the first as the settings), so the template casts that build's own
# on-use trinkets, and is then copied into those requests with its talents (tools/dps_report/req_apl.py sync).
# The report's warrior rotations are these files, and tools/dps_report/tests/test_req_apl.py checks it. Before,
# one settings file served every rotation: Fury DW's showed a Blackhand's Breadth line with Fury 2H's none, and
# the requests were left on the rotations before the 2026-12-16 re-tune below.
#
# Round 70753 phase 5 (2026-11-04, hit trade, orchestration/round_70753/hit_trade/warrior.md): dual wield Fury and its
# duties moved to level60_phase1_synthetic_fury_hit+2 (12% gear hit, was 10%; talents and knobs unchanged). Arms, Fury 2H and Dragonkin stay on +0.
#
# mineSync=0 since 2026-10-24: the presets take no Goblin Land Mine (standards 11, explosives only
# when they gain), so the Sapper goes with the other cooldowns (within 0.6 of mineSync=1 without the
# Land Mine at 180 sec on every build).
#
# 2026-10-28 (standards 31, rotation lines state their intent; no knob changed): recklessness=3 casts
# Recklessness with the fight's last Death Wish, so in fights where two Death Wishes fit (210 sec or
# more) it no longer goes with the first at the pull; and Elune's Light (every preset) goes on
# cooldown but never during Recklessness or in the 15 sec before it, read from the Recklessness
# knobs (reckDue in warrior_common.go), instead of waiting for Death Wish (Fury, two-hand Fury) or
# going on cooldown (Arms). Identical for the presets' own races at 180 +- 20 sec.
#
# 2026-10-30 (rotation audit, after extra attacks kept the swing timer): Arms and two-hand Fury
# Hamstring for the procs from 10 Rage, not 30 and 20: +4.3 Arms, +3.1 two-hand Fury at 180 sec
# (+5.7 / +2.0 at 120, +4.9 / +2.1 at 300). 15 ties 10 on Arms; Heroic Strike's gates still hold.
#
# 2026-11-02 (after the two-hand Rage crit fix: a two-hand white crit doubles the swing's whole
# Rage): the knob search over 120, 180 and 300 sec together (-combined -durs 120,180,300 -iters
# 4000, from these knobs; each duty preset searched the same way on its own request), each change
# kept only where it beat the old by 2 standard errors at 20,000 iterations on seeds 1 and 1000003.
# Two-hand Fury takes Berserker Rage only under 10 Rage (was 30) and Slams from 60 (was 45):
# +5.6 / +5.5 / +3.8 at 120 / 180 / 300 sec (seed 1000003 +5.0 / +5.2 / +5.0; Berserker Rage
# alone +3.8 and Slam alone +1.3 at 180 sec). Berserker Rage takes a GCD a Hamstring would use, and
# with the crits' Rage it and the swing-delaying Slam are needed less often. Dual wield Fury drinks
# no potion in the first 3 sec of its own (potionPull=0): in a fight under about 135 sec the pull
# potion's 2 min cooldown runs past the end and costs the potion with Death Wish and Recklessness,
# and the hold already drinks at the pull whenever waiting would cost a use. +2.4 / +1.3 at 120 sec
# (seeds 1 / 1000003, 3.5 and 1.9 paired standard errors, 3.8 over both), identical at 180 and 300.
# Arms and every other knob kept, but for the Arms Sunder duty (below).
#
# 2026-11-03 (the November 2 development notes: Slam 15 sec, Improved Slam 2.5 sec a point, Reckless
# Swings, Improved Whirlwind, the re-ranked talents; the talents re-searched first): the knob search
# over 120, 180 and 300 sec together (-combined -iters 4000) on each build, each change kept only
# where it won at 120, 160, 180, 200 and 300 sec on seeds 1 and 1000003 at 20,000 iterations. Every
# build casts Reckless Swings on cooldown (recklessSwingsRage=100; never casting it costs Fury 29 at
# 180 sec). Arms, its Sunder duty and Dragonkin Slam only right after a main hand swing
# (slamAfterSwing=1): +3.1 / +3.1 Arms, +4.7 / +5.8 Dragonkin at 180 sec (seeds 1 / 1000003), +2.0
# to +7.0 at the other lengths. Arms on Battle Shout duty instead puts Slam ahead of Mortal Strike
# (msFirst=0) with Slam any time: +3.7 / +4.0 at 180 sec, +2.8 to +5.1 elsewhere. Fury on Sunder duty
# queues Heroic Strike from 70 Rage and puts Bloodthirst ahead of Whirlwind: +7.3 / +6.5 at 180 sec,
# +2.0 to +7.1 elsewhere. Two-hand Fury on Sunder duty keeps Heroic Strike and Hamstring for when
# Bloodthirst and Whirlwind are 1 sec away or more (fillerGap=1): +2.6 / +3.4 at 180 sec, +0.7 to +4.0
# elsewhere. The other builds kept their knobs.
# Then Arms and Dragonkin take the Battle Shout duty's rotation (msFirst=0, slamAfterSwing=0: Slam
# ahead of Mortal Strike, any time), a two-knob move the search's one-knob steps missed: Arms +3.8 /
# +3.2 at 180 sec (seeds 1 / 1000003), +1.6 to +4.4 elsewhere; Dragonkin +3.6 / +3.5, +1.9 to +5.4.
# Arms on Sunder duty keeps Mortal Strike first with Slam after a swing (the move loses 2.0 at 120
# sec on seed 1000003).
#
# 2026-11-04 (follow-up, each change kept only where it won at 120, 160, 180, 200 and 300 sec on seeds
# 1 and 1000003 at 20,000 iterations): two-hand Fury and its duty presets take Unbridled Wrath 5 (was
# 3) for Furious Precision's 3 points, which do nothing with a two-hander, and the spare point in Blood
# Craze (30313113032-250500150122100231): +2.8 / +3.4 / +1.9 at 120 / 180 / 300 sec (seed 1000003
# +2.3 / +1.4 / +1.5); Sunder duty +2.0 / +1.5 and Battle Shout duty +3.4 / +2.1 at 180 sec. Dual
# wield Fury (not its duty presets) puts Bloodthirst ahead of Whirlwind (wwFirst=0), queues Heroic
# Strike from 60 Rage (was 80) and Hamstrings from 20 (was 10), both only when Bloodthirst and
# Whirlwind are 1 sec away or more (fillerGap=1), and Bloodrages under 50 (was 20): +2.0 / +0.4 / +3.9 at 120 / 180 /
# 300 sec (seed 1000003 +0.9 / +1.2 / +3.0), +1.2 / +3.5 at 160 / 200 sec.
#
# 2026-11-04 (hotfix push 113539: Raging Blows gone, so Cleave 20 and Whirlwind 25 Rage; Reckless
# Swings on a 1 sec GCD; the Fury tree 18 talents), the talent search at 180 sec and the knob search
# (-combined 120,180,300) alternated on the report requests, each change kept only where it won at
# 120, 160, 180, 200 and 300 sec on seeds 1 and 1000003 at 20,000 iterations. Every build casts
# Reckless Swings below its main strikes, just ahead of Heroic Strike (rsLate=1, new), so its GCD
# only goes when no strike is ready: Fury +5.7, two-hand Fury (with the knob below) +16.7, Arms +10.2,
# Dragonkin +13.3 at 180 sec. Two-hand Fury, its duties, Arms and its Battle Shout duty cast it only
# under 20 Rage (recklessSwingsRage=20): Arms +2.0 at 180 sec over rsLate=1 alone; Arms on Sunder
# duty and Dragonkin keep it on cooldown (20 loses there). Talents: the remapped Fury presets had a
# point unspent. Dual wield Fury puts it in Improved Bloodrage (30313113002-050530055120100231-1,
# +1.3 at 180 sec); two-hand Fury's remapped string left Bloodthirst one point short of its row (29),
# so it is not legal, and no point in reach adds damage there: Booming Voice 3/5 for the Battle
# Shout duty's shout (30313113032-350500150122100231). Arms and Dragonkin keep theirs, Reckless
# Swings included (no move of its point gains once it waits for the strikes).
#
# 2026-11-15 (Windfury Totem rolls on every landed main hand hit, Bloodthirst, Mortal Strike and
# Whirlwind's main hand strike included; standards 17): the knob search over 120, 180 and 300 sec
# together (-combined -iters 4000, the cooldown timing knobs held) on Fury, two-hand Fury and Arms moved
# nothing. New knob wfGate (warrior_common.go): 1 keeps the instant main hand strikes out of the 0.1 sec
# after a main hand swing, whose Windfury proc's 100 ms cooldown would take their roll; 2 also out of the
# 0.1 sec before the next swing. Kept only where it won at 120, 180 and 300 sec on seeds 1 and 1000003
# (20,000 iterations): Arms wfGate=1 +0.8 / +0.8 / +0.4 (seed 1000003 +0.7 / +2.0 / +1.9), its Sunder
# duty +1.4 / +0.5 / +1.2 (+1.2 / +1.8 / +2.0), its Battle Shout duty +0.2 / +1.3 / +0.2 (+0.3 / +1.2 /
# +0.7). Not kept: Dragonkin (-0.6 / -0.1 / +0.1, -1.5 / +0.4 / +0.3), dual wield Fury (-1.5 / -0.4 /
# -0.7, -0.7 / +0.1 / -0.1), two-hand Fury (+1.5 / -0.8 / +0.4, +1.7 / +0.9 / +1.3); wfGate=2 loses or
# ties everywhere (Fury -1.4 to -4.2).
#
# 2026-11-24 (Phase 0 step 4, orchestration/round_notes_2026-11-11/phase0_step4_warrior.md): on the Phase 0 sets
# (dual wield Fury at 8% hit, was 12% on the synthetic +2 step) the talent search keeps the talents and the knob
# search moves dual wield Fury to executeFirst=1 (Execute before Bloodthirst and Whirlwind in the execute phase).
# 20,000 iterations, seed 1, 120 / 180 / 300 sec: Fury +5.6 / +4.1 / +4.5, its Sunder duty +4.1 / +3.1 / +3.8,
# its Battle Shout duty +5.6 / +4.3 / +4.2. recklessSwingsRage=70 (the search's other move) adds nothing past noise.
#
# 2026-12-16 (the December 15 tuning, core.ForeverDec15Tuning: Spearing Strike gives 15 Rage instead of costing 15, on
# a 15 sec cooldown, and Mortal Strike does 150% weapon damage + 160, was 100%): the knob search over 120, 180 and 300
# sec together (-combined -iters 4000; on the duty and Dragonkin presets with the cooldown timing knobs held) and the
# talent search at 180 sec, each change kept only where it beat the old by 2 paired standard errors at 20,000
# iterations at 120, 180 and 300 sec (seeds 1 and 1000003 pooled). Arms and both its duties take Spearing Strike for
# the point in Improved Bloodrage (the Dragonkin preset's talents, 30303213132215201-05050005012-1) and cast it on
# cooldown after Mortal Strike and Slam, ahead of Overpower (spearPrio=2, new; spearPrio=1, first of the strikes,
# loses 7 at 180 sec): about +45 at 180 sec. Mortal Strike's place doesn't move: Slam stays ahead of it (msFirst=1 loses
# 7). All three take the Sapper on cooldown (mineSync=1): +4.4 / +3.0 / +3.7 at 120 / 180 / 300 sec on Arms over
# seeds 1 and 1000003, +3 to +6 on the duties. Arms and its Battle Shout duty queue Heroic Strike from 80 Rage (was
# 90): +1.9 / +2.7 / +2.8 on Arms, +1.6 / +2.5 / +3.2 on the duty. Dragonkin casts Spearing Strike the same way
# (spearPrio=2, +5.6 at 180 sec over spearingRage=15) and takes Reckless Swings below 30 Rage (was on cooldown),
# Heroic Strike from 70 and mineSync=1: +9.2 / +10.4 / +10.9 more. Fury and two-hand Fury don't take Spearing
# Strike: the stance dance for it (spearDance, with the new spearDanceMin=0 Rage floor) and its point lose 15 on
# Fury and 2 to 3 on two-hand Fury after their own knob and talent searches. Their knobs don't move with the tuning,
# but mineSync=1 wins there too, in the old game as well: Fury +2.5 / +3.0 / +3.4, two-hand Fury +2.7 / +1.3 / +2.6,
# their Battle Shout duties +1.5 / +1.4 / +2.0 and +2.9 / +1.8 / +1.7. Both Sunder duties keep mineSync=0 (it loses
# about 1 at 120 sec there).
#
# 2026-12-30 (long cooldowns): the DPS Report's main presets take no cooldown of 30 min or more, since a
# raider gets it on one boss a night. Every preset above has recklessness=4 (a line that never casts it, so
# the other cooldowns line doesn't either; Elune's Light then goes on cooldown, and Arms' Berserker Stance
# swap for it is gone), its other knobs kept. The base presets' long-cooldown variants (the report's
# "with Recklessness" rows, req/<id>-cd-recklessness) keep the rotation as it was, as level60_<name>_reck.
# A knob search on these presets must hold recklessness=4.
#
# 2026-12-30 (the report's requests on these rotations, each written against its own request): the requests had kept
# the rotations from before the 2026-12-16 re-tune. On them (Phase 1 sets, 170 +- 20 sec, Recklessness off, 20,000
# iterations, seeds 1 / 1000003) the re-tune gains Arms +50.0 / +49.6 (Spearing Strike +49, the Sapper on cooldown
# +2.1, Heroic Strike from 80 +2.0), Dragonkin +20.0 / +20.4 and the Sapper on cooldown Fury +1.5 / +1.7 and two-hand
# Fury +1.9 / +1.7. The trinket hold now writes Blackhand's Breadth held for the last 30 sec (34 on two-hand Fury) for
# both Fury builds, which beats it on cooldown by +2.3 / +2.3 on Fury and +3.9 / +3.8 on two-hand Fury at 170 sec
# (at 120 sec +3.5 / +3.3 and +3.8 / +3.8, at 300 +0.2 / +0.1 and +0.9 / +0.8). Fury DW's line had been edited to on cooldown on 2026-11-25, when
# that won 3.4 on the Phase 0 set at 180 sec; two-hand Fury had no line, since its file was written with settings
# whose trinkets have no use.
#
# 2027-01-01 (user ruling 2027-01-01, the rotations played against Forever's Warcraft Logs; gains at 120 / 170 / 300
# sec, 10,000 iterations on the reports' requests, paired):
# - bloodrageExecute=1 on every Fury preset: the fight's last Bloodrage waits for the execute phase. Fury +1.5 / +1.1 /
#   +0.0, two-hand Fury +1.8 / +0.8 / +0.0, their duties +1.1 to +2.0 / +0.4 to +1.1 / +0.0, with Recklessness +2.4 /
#   +1.3 / +0.0 and +3.2 / +0.7 / +0.0.
# - eluneHoldForDw=1 on the ones without Recklessness: the Night Elf's Elune's Light goes with Death Wish. Night Elf,
#   with the Bloodrage line: Fury +3.7 / +2.2 / +2.7, two-hand Fury +2.2 / +2.7 / +2.7, the duties +1.0 to +4.7. Its line
#   reads the fight's end from dwEnd, Death Wish's own knob. The Recklessness variants keep Elune's Light out of
#   Recklessness instead.
# - bloodFuryForReck=1 on Arms' Recklessness variants: Blood Fury goes with Recklessness. +1.3 / +1.8 / +1.2, vs
#   Dragonkin +1.5 / +2.3 / +1.3.
#
# The searches: tools/rotopt -talent-search and the knob search, one after the other until
# neither moved, from these talents and knobs.
set -e
req=tools/dps_report/req
gen() {
	template=$1
	name=$2
	talents=$3
	knobs=$4
	shift 4
	go run --tags=with_db ./tools/rotopt -template "$template" -settings "$req/$1.json" -durs 180 -combined \
		-eval -confirm-iters 100 -out ui/warrior/apls -name "$name" -talents "$talents" -knobs "$knobs" >/dev/null
	echo "wrote ui/warrior/apls/$name.apl.json ($knobs)"
	python3 tools/dps_report/req_apl.py sync --talents "$talents" "$@"
}
gen warrior_fury level60_fury 30313113002-050530055120100231-1 \
	battleShout=0,berserkerRageRage=0,bloodrageExecute=1,bloodrageRage=50,deathWish=2,dwEnd=33,eluneHoldForDw=1,executeFirst=1,fillerGap=1,hamstringRage=20,hsExecute=1,hsRage=60,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=1,recklessAt=25,recklessSwingsRage=100,recklessness=4,rsLate=1,slamAfterSwing=0,slamRage=0,spearDance=0,trinketAt=30,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury
# level60_fury on Sunder Armor duty (docs/raid_sim.md, Sunder upkeep): 5 stacks from the pull,
# refreshed in their last 3 sec, for a raid with no warrior tank (its request has no raid Sunder Armor).
gen warrior_fury level60_fury_sunder 30313113002-050530055120100231-1 \
	battleShout=0,berserkerRageRage=0,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=33,eluneHoldForDw=1,executeFirst=1,fillerGap=0,hamstringRage=10,hsExecute=1,hsRage=70,mineSync=0,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=1,recklessAt=25,recklessSwingsRage=100,recklessness=4,rsLate=1,slamAfterSwing=0,slamRage=0,spearDance=0,sunderDuty=1,trinketAt=30,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury-duty-sunder
# level60_fury on Battle Shout duty (standards 23): shouts before the pull and refreshes it.
# Since Windfury Totem rolls on Heroic Strike (standards 17, 2026-11-11) its duty search (2026-11-12, the
# Rage knobs, the rest held) keeps a global cooldown free for Bloodthirst and Whirlwind (fillerGap=1) and
# queues Heroic Strike from 60 Rage in Reckless Swings (rsHsRage=60): +5.4 / +5.3 at 180 sec, +4.7 / +5.2
# at 120 and +6.5 / +7.1 at 300 on seeds 1 and 1000003 (20000 iterations).
gen warrior_fury level60_fury_battle_shout 30313113002-050530055120100231-1 \
	battleShout=1,berserkerRageRage=0,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=33,eluneHoldForDw=1,executeFirst=1,fillerGap=1,hamstringRage=10,hsExecute=1,hsRage=80,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=1,recklessAt=25,recklessSwingsRage=100,recklessness=4,rsHsRage=60,rsLate=1,slamAfterSwing=0,slamRage=0,spearDance=0,trinketAt=30,wwBtGap=0,wwFirst=1,wwRage=25 warrior__fury-duty-battle-shout
gen warrior_fury level60_fury_2h 30313113032-350500150122100231 \
	battleShout=0,berserkerRageRage=10,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=36,eluneHoldForDw=1,executeFirst=0,fillerGap=0,hamstringRage=10,hsExecute=0,hsRage=90,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=30,racialHoldForDw=2,recklessAt=30,recklessSwingsRage=20,recklessness=4,rsLate=1,slamAfterSwing=1,slamRage=60,spearDance=0,trinketAt=34,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury_2h
# level60_fury_2h on Sunder Armor duty (docs/raid_sim.md, Sunder upkeep): 5 stacks from the pull,
# refreshed in their last 3 sec, for a raid with no warrior tank (its request has no raid Sunder Armor).
gen warrior_fury level60_fury_2h_sunder 30313113032-350500150122100231 \
	battleShout=0,berserkerRageRage=10,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=36,eluneHoldForDw=1,executeFirst=0,fillerGap=1,hamstringRage=10,hsExecute=0,hsRage=90,mineSync=0,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=30,racialHoldForDw=2,recklessAt=30,recklessSwingsRage=20,recklessness=4,rsLate=1,slamAfterSwing=1,slamRage=60,spearDance=0,sunderDuty=1,trinketAt=34,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury_2h-duty-sunder
# level60_fury_2h on Battle Shout duty (standards 23): shouts before the pull and refreshes it. The duty
# search takes Bloodrage below 20 Rage (+1.6 at 180 sec), since the pull's Bloodrage goes before the shout.
gen warrior_fury level60_fury_2h_battle_shout 30313113032-350500150122100231 \
	battleShout=1,berserkerRageRage=10,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=36,eluneHoldForDw=1,executeFirst=0,fillerGap=0,hamstringRage=10,hsExecute=0,hsRage=90,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=30,racialHoldForDw=2,recklessAt=30,recklessSwingsRage=20,recklessness=4,rsLate=1,slamAfterSwing=1,slamRage=60,spearDance=0,trinketAt=34,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury_2h-duty-battle-shout
gen warrior_arms level60_arms 30303213132215201-05050005012-1 \
	battleShout=0,berserkerRageRage=0,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=80,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=20,recklessness=4,rend=1,rsLate=1,slamAfterSwing=0,slamRage=20,spearPrio=2,spearingRage=0,stance=1,trinketAt=0,wfGate=1,wwRage=25 warrior__arms
# level60_arms on Sunder Armor duty (docs/raid_sim.md, Sunder upkeep): 5 stacks from the pull,
# refreshed in their last 3 sec, for a raid with no warrior tank (its request has no raid Sunder Armor).
# Its own search (2026-11-02) puts Slam ahead of Mortal Strike (msFirst=0): with the duty's Sunders
# taking GCDs, Slam's 15 sec cooldown loses more to a wait than Mortal Strike's 6 sec. +2.1 / +2.3 / +1.6
# at 120 / 180 / 300 sec (seed 1000003 +3.0 / +2.7 / +1.5); on the base build it is not 2 standard errors.
gen warrior_arms level60_arms_sunder 30303213132215201-05050005012-1 \
	battleShout=0,berserkerRageRage=0,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=90,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=100,recklessness=4,rend=1,rsLate=1,slamAfterSwing=1,slamRage=20,spearPrio=2,spearingRage=0,stance=1,sunderDuty=1,trinketAt=0,wfGate=1,wwRage=25 warrior__arms-duty-sunder
# level60_arms on Battle Shout duty (standards 23): shouts before the pull and refreshes it.
gen warrior_arms level60_arms_battle_shout 30303213132215201-05050005012-1 \
	battleShout=1,berserkerRageRage=0,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=80,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=20,recklessness=4,rend=1,rsLate=1,slamAfterSwing=0,slamRage=20,spearPrio=2,spearingRage=0,stance=1,trinketAt=0,wfGate=1,wwRage=25 warrior__arms-duty-battle-shout
# Arms against a Giant or Dragonkin boss (Onyxia), where Spearing Strike does 75% more weapon damage:
# the talent and knob searches on a Dragonkin boss take Spearing Strike and Improved Bloodrage for two
# points of Booming Voice and one of Improved Execute. Since the December 15 tuning Arms takes the same
# talents; this preset's knobs differ (Reckless Swings below 30 Rage, Heroic Strike from 70).
gen warrior_arms level60_arms_dragonkin 30303213132215201-05050005012-1 \
	battleShout=0,berserkerRageRage=0,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=70,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=30,recklessness=4,rend=1,rsLate=1,slamAfterSwing=0,slamRage=20,spearPrio=2,spearingRage=0,stance=1,trinketAt=0,wwRage=25 warrior__arms_dragonkin
# The long-cooldown variants: each base preset as it was, Recklessness included.
gen warrior_fury level60_fury_reck 30313113002-050530055120100231-1 \
	battleShout=0,berserkerRageRage=0,bloodrageExecute=1,bloodrageRage=50,deathWish=2,dwEnd=33,executeFirst=1,fillerGap=1,hamstringRage=20,hsExecute=1,hsRage=60,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=1,recklessAt=25,recklessSwingsRage=100,recklessness=3,rsLate=1,slamAfterSwing=0,slamRage=0,spearDance=0,trinketAt=30,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury-cd-recklessness
gen warrior_fury level60_fury_2h_reck 30313113032-350500150122100231 \
	battleShout=0,berserkerRageRage=10,bloodrageExecute=1,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,fillerGap=0,hamstringRage=10,hsExecute=0,hsRage=90,mineSync=1,potionAt=20,potionHoldForDw=2,potionPull=0,racialAt=30,racialHoldForDw=2,recklessAt=30,recklessSwingsRage=20,recklessness=2,rsLate=1,slamAfterSwing=1,slamRage=60,spearDance=0,trinketAt=34,wwBtGap=0,wwFirst=0,wwRage=25 warrior__fury_2h-cd-recklessness
gen warrior_arms level60_arms_reck 30303213132215201-05050005012-1 \
	battleShout=0,berserkerRageRage=0,bloodFuryForReck=1,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=80,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=20,recklessness=2,rend=1,rsLate=1,slamAfterSwing=0,slamRage=20,spearPrio=2,spearingRage=0,stance=1,trinketAt=0,wfGate=1,wwRage=25 warrior__arms-cd-recklessness
gen warrior_arms level60_arms_dragonkin_reck 30303213132215201-05050005012-1 \
	battleShout=0,berserkerRageRage=0,bloodFuryForReck=1,bloodrageRage=20,deathWish=2,dwEnd=36,executeFirst=0,hamstringRage=10,hsExecute=0,hsRage=70,mineSync=1,msFirst=0,overpowerRage=5,potionAt=15,potionHoldForDw=2,potionPull=0,racialAt=25,racialHoldForDw=0,reckSwap=2,recklessAt=25,recklessSwingsRage=30,recklessness=2,rend=1,rsLate=1,slamAfterSwing=0,slamRage=20,spearPrio=2,spearingRage=0,stance=1,trinketAt=0,wwRage=25 warrior__arms_dragonkin-cd-recklessness
