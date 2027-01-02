#!/bin/sh
# Regenerates a level 60 Phase 0 BiS list (docs/bis_lists.md), Enhancement's
# (ui/enhancement_shaman/bis/level60_phase0.bis.json) by default. Run from the repo root:
#
#   tools/rotopt/bis_phase0.sh
#   SPEC=rogue_combat_swords tools/rotopt/bis_phase0.sh
#   TALENTS=053303102-055030110051012151-03 tools/rotopt/bis_phase0.sh
#   RANK_ONLY=1 tools/rotopt/bis_phase0.sh
#
# RANK_ONLY=1 skips the gear search and ranks the picks of the list we
# have (FROM, the list itself by default) again, enchants included. It is for a rerun after a sim
# or item data change that shouldn't move the picks much, since the ranking still follows an item
# that beats its pick (docs/bis_lists.md). OUT writes the list somewhere else, and any arguments go
# on to rotopt after ours, so they win: a quick check can run at fewer iterations with
#
#   RANK_ONLY=1 OUT=/tmp/check.bis.json tools/rotopt/bis_phase0.sh -iters 300 -gear-rank-confirm-iters 2000 -gear-rank-enchant-iters 1000
#
# SLOTS (with RANK_ONLY) ranks only those lists, with their enchants, and copies every other list
# from FROM (-gear-rank-slots). The list's dps is the final set's, measured in the run, and each
# copied entry keeps its loss but gets its dps from that measure. The lists are head, neck,
# shoulder, back, chest, wrist, hands, waist, legs, feet, finger, trinket, mainhand, offhand and
# ranged:
#
#   RANK_ONLY=1 SLOTS=trinket tools/rotopt/bis_phase0.sh
#
# EFFECTS_ONLY=1 skips the search and the ranking and only writes the effects file (EFFECTS_OUT,
# ui/enhancement_shaman/bis/level60_phase0.effects.json by default) for the picks of FROM: what
# each item's effects add on the set, for BayovCore's stat score, and what each set bonus without
# plain stats adds (docs/bis_lists.md, Effect values). A full run and a RANK_ONLY run write it too, after the list, and a SLOTS run only when
# EFFECTS_OUT is set. EFFECTS_OUT=none skips it.
#
#   EFFECTS_ONLY=1 tools/rotopt/bis_phase0.sh
#
# USE_READY_ONLY=1 skips the search and the ranking too. It ranks the main hand items of FROM that
# have a use as pull openers on its picks, and writes their "use ready" lines into OUT (FROM by
# default), for a list ranked before the opener lines existed (bis_use_ready.go). A full run and
# a RANK_ONLY run rank them with the rest.
#
#   USE_READY_ONLY=1 tools/rotopt/bis_phase0.sh
#
# SPEC picks the spec from tools/rotopt/phase0_specs.json, one entry per DPS spec of the DPS
# Report: the report build the fight comes from, the talents, the starting gear, the weapon
# setup and where the lists go. Most specs start with no gear, and the search fills each slot.
# A hunter can't: with no ranged weapon its DPS is NaN, nothing beats NaN, so the search swapped
# nothing (2026-11-23). The hunters start from the set Beast Mastery's first search found from
# timesaver.gg's Forever list (2026-11-20, open items, Eaglehorn Long Bow for its Core Marksman
# Rifle), with the report's enchants. Its shoulders (Theramore Pauldrons, Alliance only) and second
# ring (a random suffix) are now the ones Beast Mastery's search settled on (2026-11-24), so a
# container restart costs a search one round less. What follows on talents, starting gear and
# weapons is Enhancement's entry.
#
# GEAR_ONLY=1 sims nothing either. It writes each spec's gear set (the table's gearOut, GEAR_OUT
# to write it elsewhere) from the picks of its list (FROM, the list itself by default), with
# their enchants, the way a full or RANK_ONLY run writes it after the list. A pick the phase
# doesn't have now gives its place to the best entry it has (see picks below). SPEC
# is one spec or a comma separated list, every spec in the table by default:
#
#   GEAR_ONLY=1 SPEC=affliction tools/rotopt/bis_phase0.sh
#
# RACE (a proto race, RaceHuman) runs the spec at another race than its report build's, for a row
# of the other faction: its pool drops the build's faction rewards and takes its own (faction.go).
# With RANK_ONLY, SLOTS, FROM and OUT it ranks the build's faction slots for that faction, and
# GEAR_ONLY with that list and GEAR_OUT writes the set's faction copy, <gearOut minus .gear.json>_<horde|alliance>.gear.json,
# which tools/dps_report/race_gear.py gives the other faction's races (2026-11-24).
# A run stops when its race is of another faction than the list it starts from (FROM) or the one it
# would write over (OUT): a forgotten RACE once ranked an Alliance list again as Horde. A faction
# copy, with RACE set and an OUT of its own, may start from the other faction's FROM. MIX_FACTIONS=1
# goes on anyway, to move a list to the other faction.
#
# MH_IMBUE and OH_IMBUE (a proto weapon imbue, DenseWeightstone) put another imbue on a hand. The
# whole pool is ranked with the request's imbue, and a stone only fits its weapon type (a
# Sharpening Stone edged, a Weightstone blunt, consumes.go ImbueFitsWeapon), so a dual wield list
# that mixes edged and blunt weapons ranks the other type again with its own stone.
#
# DRY_RUN=1 sims nothing. For each spec of SPEC (every spec in the table by default, or a comma
# separated list) it writes what the search's pool would hold (-gear-pool-report) to
# DRY_RUN_DIR (orchestration/round_notes_2026-11-11/phase0_pool by default): the pool's size and
# item IDs at PHASE, the items with use or proc effects the sim doesn't model, the items whose
# stats Forever still hides, and the items the content check doesn't list. That is the hand
# check's input before a spec's first search.
#
#   DRY_RUN=1 tools/rotopt/bis_phase0.sh
#
# It also lists what the faction check leaves out of each pool (below).
#
# Phase 0 is what Forever has now, before its raids open on 2026-12-09 (the item pool, below). The fight
# is the spec's DPS Report build, for Enhancement the default one (tools/dps_report/req/shaman__enhancement-level60.json):
# Orc, Engineering and Leatherworking, its rotation, enchants, buffs and consumes.
#
# A set is scored in two parts (user, 2026-11-20, -use-dur in use_values.go). Everything but
# the uses counts on a DUR second fight (170 by default) with every use off, because between
# fights there's little or no time to regen mana. Each use counts for what it adds on a USE_DUR
# second fight, pressed at the pull. A DPS list's USE_DUR is the DPS Report's own fight, the
# spec's request's encounter.duration (170s), since the list's picks are the report's gear and
# BayovCore's Auto Swap values each use for the next fight's length in game (user, 2027-01-01).
# A dungeon list (OUT is <list>.dungeon.bis.json, Enhancement's) takes 90s: the user's level 60
# dungeon fights are short (the logs of 2026-11-20: trash fights over 20s had a median of 32 to
# 38s, bosses 42s), and swapping a usable item in puts it on a 30s equip cooldown, so sometimes
# its use never gets pressed. 90s takes that into account roughly (user, 2026-11-20). Every DPS
# list ranked before 2027-01-01 took 90s, and says so in its use_dur. USE_DUR overrides both.
#
# DUR is 170 since 2026-12-21 (user), about how long a Hyjal boss lasts after the nerf of
# 2026-12-16. The median kill on Warcraft Logs is 2:47. Every list ranked before that used 180,
# or 240 for Enhancement in Phase 1, and says so in its durations.
#
# Each item with a use also gets an "on cooldown" rank, without its use value
# (-gear-rank-cooldowns): the swap addon takes it off while its use is on cooldown.
#
# And a "vs 4 mobs" conditional rank (user, 2026-11-20, -use-aoe-targets in bis_aoe.go), because
# a dungeon pull is often several mobs and some uses hit them all, like Smokey's Lighter's fire
# cone. Only the use counts against the mobs: its value on USE_DUR is measured against AOE_TARGETS
# copies of the boss (4 by default), while the DUR part stays on the one boss. An item gets the
# line, and its effect value with it, only when its use is worth more than 1 DPS more against the
# mobs. AOE_TARGETS=0 leaves it out.
#
# USE_BOSS_DUR adds a "vs boss" conditional rank (user, 2026-12-11, -use-boss-dur in bis_aoe.go).
# A dungeon list's use counts on 90s for short pulls and swaps, but on a boss we wear the item from the pull
# and the fight is long. So with USE_BOSS_DUR=170 each use is also valued on a 170s fight against
# the one boss, while the DUR part stays as it is. An item gets the line, and its effect value with
# it, only when its use is worth more than 1 DPS more on that fight. A long cooldown use can be
# worth less there (Manual Crowd Pummeler's 30s haste is a third of 90s but under a fifth of 170s),
# so it gets no line. It is 0 (off) by default, so the other lists don't change, and tanks and healers
# never get it.
#
# The talents are the ones the user plays (2026-11-14), not the report's: TALENTS sets them, and
# the default is 053303102-055030110051012251-02. Next to the report's build it takes Improved
# Ghost Wolf 2 for Spirit Weapons and one Maelstrom Weapon point (4). Since 2026-12-06 it is the Level 60 row's Spirit Weapons string. The user's string had
# Ancestral Knowledge 4 and Spirit Weapons 1, 14 points above Flurry's row, so it broke the tree
# rule (2026-11-25).
#
# The report's gear is the synthetic Phase 1 set, and the search keeps a slot's starting item
# until something beats it, so we start from a real pre-raid set instead: timesaver.gg's level
# 60 Horde Enhancement list (data of 2026-11-06), with the report's enchants on it. Two of its
# items aren't out before the raids (Tranquil Wristguards and Forest Defender's Axe), so we
# start with Wildheart Bracers and Treant's Bane there. A starting item the phase lacks can't survive
# anyway, because rotopt takes it off before the search.
#
# The item pool and PHASE (user rulings 2026-12-06). The candidates are the rows of
# tools/rotopt/item_pool.json whose phase is PHASE or earlier (0 by default), filtered by what the
# build can use: slot, armor and weapon type, class, the professions it has and its faction
# (-gear-pool, -gear-pool-phase, item_pool.go). The next phase adds items by raising PHASE, with no
# rebuild:
#
#   PHASE=1 SPEC=fury DRY_RUN=1 tools/rotopt/bis_phase0.sh
#
# PHASE N above 0 writes its own files: every list, effects, shortlist, gear set and faction copy path
# takes level60_phase<N> for level60_phase0 (out and gearOut too), and Phase 0's files stay. FROM is
# the phase N list, or the Phase 0 list while there is none, and a full search starts from its picks.
# SHORTLIST_CHECK at PHASE N checks FROM's picks and the guide items. tools/dps_report/phase_gear.py
# points the report's requests at the phase N sets (its header).
#
# ARTISAN_TIER_CAP (2 by default) is how many Artisan's Tier pieces a set may wear: Phase 1's 72
# crafted Tier 1 pieces (legs, hands, shoulders and feet of 18 class sets, Malleable Essence of
# Nature) are Unique-Equipped: Artisan's Tier (client ItemLimitCategory 708, quantity 1), and
# Rousing Seed Pod (Rhylin Stonethorn, Guardians of Hyjal Revered) raises it to 2. Every spec gets
# the Seed Pod (fair access), so 2. The search keeps every unique-equip limit on each swap and
# set start (rotopt -artisan-tier-cap, gear.go uniqueLimit), the picks keep them (picks below),
# and tools/audit/gear/phase0_check.py checks them.
#
# The phases: 0 is Forever now (dungeons, quests, crafting, reputation at every standing, Exalted
# too, PvP reputation, world drops, vendors and the auction house), 1 the raids opening 2026-12-09
# (Barrow Deeps, Hyjal Summit, Onyxia's Lair, their quest rewards, the crafts of their
# materials and PvP rank gear), 2 Molten Core (no date yet) and 3 later content (Blackwing Lair, Zul'Gurub,
# Ahn'Qiraj, Naxxramas, the world bosses, Classic phase 3 and later; no date). The pool's
# "excluded" list holds what Forever doesn't have at all, with the reason (the Scourge Invasion's
# rewards, the Armaments of Battle quests, items the client lacks, Classic's own PvP rank gear).
# Every run writes the pool again first (rotopt -item-pool-write), from db.json and
# the hand check, so it follows the data. docs/bis_lists.md (The item pool) has the rules.
#
# There is no acquisition budget (user ruling 2026-12-06): any item obtainable in the phase is
# fair, whatever it costs in gold or reputation grind. No gold line, no "infeasible", and so no
# exception for items we already hold. Enchants are the one exception: an enchant the user rules too
# dear for what it gives is "infeasible" in phase0_enchants.json (Spellblasting, 2026-12-20), ranked
# but never picked.
#
# The hand check, tools/rotopt/phase0_content.json, keeps what our data can't say: a note per item
# ("Drop: Zul'Farrak trash"), "doubtful" when we don't know a way to get it yet (it stays in, its
# note says what is unsure, orchestration/standards.md item 42), "include" for an item our Classic
# data puts after Classic phase 2 that Forever has now (the Darkmoon cards, Totem of Rage), a
# "faction" for a reward our data gives no side, a "phase" for raid loot or later content our data
# can't place (the Hyjal Summit tier sets, the Malleable Essence crafts), "out" for what
# Forever doesn't have, "skipped" for what the user leaves out of their own character for now
# (ranked, never picked, and only on a spec with "character": true in the spec table: the report's
# lists count it as available, user 2026-12-07), and "pin" for the user's picks, which stay on their slot. An item it doesn't list
# hasn't been checked: when a pick or one of a list's top 5 is one, the run prints them all and
# fails (below).
#
# What the build can't get comes off the starting set too: an item of a later phase, one the pool
# excludes, and one only the other faction can get (2026-11-23, faction.go: an item our data gives
# a faction, one whose every source is one faction's reputation, quest or vendor, and one the hand
# check tags with a "faction"). phase0_enchants.json tags enchants the same way. The dry run lists
# what the faction check leaves out (factionDropped).
#
# Each list is in order of loss, and only the "bis" flag marks the picks (user, 2026-11-20).
#
# The pick is a two hander, so the main hand list has only two handers and the off hand list
# is empty (-gear-rank-two-hand-only). We don't list a one hand setup next to it. That is the
# table's "two-hand" weapons. It leaves the search's pool as it was (one handers and off hands
# in), so Enhancement's search is the same as before the table. The other setups hold the pool
# to them (-gear-weapons, applyWeaponRules in gear.go): "dual-wield" for the rogues and Fury
# dual wield, with daggers only where the rotation needs them (mhTypes, ohTypes), and "any" for
# the casters and hunters, which weigh a staff or a two hander against one hand and off hand.
#
# Then every enchant goes on the set, slot by slot, and the best one stays (bis_enchants.go). The
# items are ranked on the set with those enchants, so the list's DPS has them. The enchants are a
# few DPS apart, so they're ranked at 10000 iterations. tools/rotopt/phase0_enchants.json is the
# hand check of what's open, by spell ID: "out" leaves an enchant out (raid formulas), "faction"
# leaves it out of the other faction's builds (an Alliance quest's), and its avail and note go on
# the list's entries. Each slot keeps its 10 best enchants.
#
# Items whose effect grows under a condition (Blackhand's Breadth vs Orcs and Ogres, Seal of the Dawn
# vs Undead, Golden Banana in forest or grassland) are ranked again with it met, and an item that
# makes the list only that way joins it (-gear-rank-conditions, docs/bis_lists.md).
#
# Each slot keeps its 25 best items. After the search we copy each item's `avail` (doubtful) and
# its note and doubt from the item pool onto its entry of the list, so a rerun keeps them.
#
# Then the unchecked items: every pick and every item in the top 5 of a slot's list that
# phase0_content.json doesn't list, and every pick and top 5 enchant phase0_enchants.json
# doesn't list. The run prints them and fails, after writing the list, so the hand check knows
# what to look at. ALLOW_UNLISTED=1 prints them and goes on. The Enhancement list's items and
# enchants that the 2026-11-12 check left open by not listing them are listed now, with only
# their name (2026-11-22).
#
# Tanks and healers (2026-11-25): a spec with bench in the table is one of the Tanking and
# Healing report's presets (its reqFile in tools/tankbench/req or tools/healbench/req), and its
# sets are scored by the score that report publishes, not DPS:
#   - tank: the preset's tank score (tools/tankscore, rotopt -tank with its tankPreset weight),
#     the mean over the report's bosses (tankheal.py BOSSES: the four Hyjal Summit files in
#     tools/encounters since 2026-12-13, all scored), each at its own length and healing. The synthetic tank sets differ by preset, so each preset has
#     its own list (Balanced, Max threat, Max survival).
#   - heal: the damage carried (tools/healscore, rotopt -heal-roles) x heal_scale.json, the mean over
#     the same four bosses in each of its roles (healRoles), the roles weighed alike. The raid role
#     sims the raid preset (raidReqFile) under the set. The synthetic healer sets are one a spec,
#     so a healer has one list. docs/healing_sim.md has the search's quicker carry estimate.
# The bosses' index takes the fight length's place (DUR 0), and the uses count inside the boss
# fights (USE_DUR 0, no "vs 4 mobs" lines). There's no effects file, since BayovCore's stat
# score is DPS. A score is six or fourteen boss runs, so the search runs 1000 iterations (the
# report's), screens at 300 and keeps 15 for the full sims, and confirms at 5000. Before that the
# pool keeps each slot's best 25 by the score's own stat weights, measured on the preset's
# synthetic set (-gear-ep-keep, docs/bis_lists.md), with every item with an effect or of a set.
# The tanks start from real sets of their armor: Valor for the warrior, and the Phase 0 sets of
# Retribution, Feral and Enhancement for the paladin, bear and Warden, with a one hander and
# Draconian Deflector for the shield tanks (Vilerend Slicer, Annihilator for the Warden). With no
# weapon a tank dies past what healing saves on some bosses, and the score is the reject value.
# The bear wears Blackmist Armguards, its lists' pick, since Feral's Bracers of Subterfuge went
# out (2026-11-26). The healers start from the Phase 0 sets of Smite (priests), Elemental (paladin
# and shaman) and Balance (druid).
#
# Each round of the search screens a slot's items at 300 iterations and keeps the best 40 for the
# full sims. It used to be 100 and 20, but on 2026-11-14 that kept Devilsaur Gauntlets (the
# starting item) while Bloodmail Gauntlets were 3.9 DPS better at 20000 iterations: a 100
# iteration screen is several DPS off, so the better gloves never got past it.
#
# On 2026-11-13 the whole script took 16 min on 16 cores (two rounds, then the ranking of 25 a slot).
# The use values (2026-11-20) add their runs to it, so expect about 20 to 25 min. A
# RANK_ONLY SLOTS=trinket run took 2 min, and EFFECTS_ONLY 1.5 min. The uses against 4 mobs
# (2026-11-20) made a RANK_ONLY SLOTS=trinket,mainhand run 3 min, and EFFECTS_ONLY 2.5 min.
#
# USABLES_ONLY=1 measures the spec's usables file instead (docs/usables.md): what each trinket and
# consumable is worth, once, for any fight length and enemy count, on the list's picks. A run that
# writes the spec's list or its dungeon list measures the file again when the spec has one.
# USABLES=0 leaves it. USABLES_OUT is another path. Arguments after ours go to rotopt.
#
#   PHASE=1 USABLES_ONLY=1 tools/rotopt/bis_phase0.sh
#   PHASE=1 USABLES_ONLY=1 tools/rotopt/bis_phase0.sh -usables-only 19337 -usables-se 0.2
#   PHASE=1 USABLES_ONLY=1 tools/rotopt/bis_phase0.sh -usables-check /tmp/check.json
set -e

# The sim the list comes from: the last commit, with a + when the files differ from it.
sim="$(git rev-parse --short=12 HEAD)$(if [ -n "$(git status --porcelain)" ]; then echo +; fi)"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

specs=tools/rotopt/phase0_specs.json
spec="${SPEC:-enh}"
if [ -n "$DRY_RUN" ] || [ -n "$GEAR_ONLY" ]; then
	spec="${SPEC:-$(jq -r '.specs | keys_unsorted | join(",")' "$specs")}"
fi
# One field of a spec's entry, empty when it has none.
field() {
	jq -r --arg spec "$1" --arg f "$2" '.specs[$spec][$f] // empty' "$specs"
}
for s in $(echo "$spec" | tr , ' '); do
	if [ "$(jq --arg spec "$s" '.specs | has($spec)' "$specs")" != true ]; then
		echo "SPEC $s isn't in $specs: $(jq -r '.specs | keys_unsorted | join(", ")' "$specs")" >&2
		exit 1
	fi
done
# The fight length of everything but the uses (user, 2026-11-20 and 2026-12-21, see above): 170s,
# because there's little or no time to regen mana between fights. The uses' length (use_dur) is
# set once the list's request and path are known, below.
dur="${DUR:-170}"
# A tank or healer spec (bench in the table, 2026-11-25, see Tanks and healers below) scores its
# sets on the report's bosses, each at its own length, so the bosses' index takes the fight
# length's place (0), and the uses count inside those fights (USE_DUR 0, no mobs).
bench="$(field "$(echo "$spec" | cut -d, -f1)" bench)"
if [ -n "$bench" ]; then
	dur="${DUR:-0}"
	use_dur="${USE_DUR:-0}"
	AOE_TARGETS="${AOE_TARGETS:-0}"
	USE_BOSS_DUR=0
fi
# How many mobs the uses are also valued against, for the "vs 4 mobs" lines (see above).
aoe_targets="${AOE_TARGETS:-4}"
# The boss fight the uses are also valued on, for the "vs boss" lines (see above), 0 for none.
use_boss_dur="${USE_BOSS_DUR:-0}"
# The weapon flags of a spec (see above).
weapon_flags() {
	weapons="$(field "$1" weapons)"
	if [ "$weapons" = two-hand ]; then
		echo -gear-rank-two-hand-only
	else
		echo -gear-weapons "$weapons"
	fi
	mh="$(field "$1" mhTypes)"
	oh="$(field "$1" ohTypes)"
	if [ -n "$mh" ]; then
		echo -gear-mh-types "$mh"
	fi
	if [ -n "$oh" ]; then
		echo -gear-oh-types "$oh"
	fi
}
# The list's spec field: the table's rankSpec, or the spec's key.
rank_spec() {
	r="$(field "$1" rankSpec)"
	echo "${r:-$1}"
}
# The request a spec's fight comes from: the table's reqFile (a tank or healer spec's preset,
# tools/tankbench/req or tools/healbench/req), or its report build tools/dps_report/req/<req>.json.
req_file() {
	r="$(field "$1" reqFile)"
	echo "${r:-tools/dps_report/req/$(field "$1" req).json}"
}
# The spec's class, lower case, from its request (spec_weapon_slots).
class_of() {
	jq -r '.raid.parties[0].players[0].class | ltrimstr("Class") | ascii_downcase' "$(req_file "$1")"
}
# The scoring flags of a tank or healer spec (see Tanks and healers above), none for a DPS spec.
# A tank's score is the tank report's: its preset (tankPreset) on the report's bosses, the mean.
# A healer's is the healer report's damage carried, in its roles (healRoles), on the same bosses,
# the raid role simmed with the raid preset's request (raidReqFile) under the search's gear.
# tankheal.py BOSSES, every one scored in both modes
tank_bosses="$(for b in gharalis kathris dusksong anara; do printf 'tools/encounters/%s.json,' "$b"; done | sed 's/,$//')"
heal_bosses="$tank_bosses"
bench_flags() {
	case "$(field "$1" bench)" in
	tank) echo -tank "$(field "$1" tankPreset)" -tank-encounter "$tank_bosses" ;;
	heal)
		echo -heal-roles "$(field "$1" healRoles)" -heal-encounter "$heal_bosses"
		r="$(field "$1" raidReqFile)"
		if [ -n "$r" ]; then
			settings "$1" "$r" >"$tmp/$1.raid.json"
			echo -heal-raid-settings "$tmp/$1.raid.json"
		fi
		;;
	esac
}
# The settings a spec starts from: its report build with the table's talents and starting gear.
# "professions" in the table ("Enchanting,Tailoring") replaces the report build's two, for a list made
# for the user's own character. They open its bind on pickup crafts and close the other ones.
# A "req" slot keeps the report's item, and startEnchants keeps the report's enchant on every
# filled slot but the off hand. TALENTS wins over the table.
settings() {
	t="${TALENTS:-$(field "$1" talents)}"
	jq --arg talents "$t" --arg race "${RACE:-}" --arg profs "$(field "$1" professions)" --arg mhi "${MH_IMBUE:-}" --arg ohi "${OH_IMBUE:-}" --argjson start "$(jq -c --arg spec "$1" '.specs[$spec].start // [range(17) | null]' "$specs")" \
		--argjson ench "$(jq --arg spec "$1" '.specs[$spec].startEnchants // false' "$specs")" \
		'(if $talents != "" then .raid.parties[0].players[0].talentsString = $talents else . end)
	| (if $race != "" then .raid.parties[0].players[0].race = $race else . end)
	| (if $profs != "" then ($profs | split(",")) as $p | .raid.parties[0].players[0] |= (.profession1 = $p[0] | .profession2 = $p[1]) else . end)
	| (if $mhi != "" then .raid.parties[0].players[0].consumes.mainHandImbue = $mhi else . end)
	| (if $ohi != "" then .raid.parties[0].players[0].consumes.offHandImbue = $ohi else . end)
	| .raid.parties[0].players[0].equipment.items as $old
	| [range(17) as $i | if $start[$i] == "req" then $old[$i].id else $start[$i] end] as $ids
	| .raid.parties[0].players[0].equipment.items = [range(17) as $i
		| if $ids[$i] == null then {} else {id: $ids[$i]} + (if $ench and $old[$i].enchant and $i != 15 then {enchant: $old[$i].enchant} else {} end) end]' \
		"${2:-$(req_file "$1")}"
}

req="$(req_file "$spec")"
dir="$(field "$spec" dir)"
phase="${PHASE:-0}"
# How many Artisan's Tier pieces a set may wear (see The item pool and PHASE above).
artisan_cap="${ARTISAN_TIER_CAP:-2}"
# A path at PHASE: level60_phase<PHASE> for level60_phase0 (see The item pool and PHASE above).
at_phase() {
	echo "$1" | sed "s/level60_phase0/level60_phase$phase/"
}
# Where a spec's Phase 0 list goes: the table's out, or ui/<dir>/bis/level60_phase0_<spec>.bis.json.
list_path0() {
	o="$(field "$1" out)"
	echo "${o:-ui/$(field "$1" dir)/bis/level60_phase0_$1.bis.json}"
}
# And its list at PHASE.
list_path() {
	at_phase "$(list_path0 "$1")"
}
# The list a spec's run starts from: FROM, or its list at PHASE, or the Phase 0 list while a later
# phase has none yet.
from_path() {
	f="${FROM:-$(list_path "$1")}"
	if [ -z "$FROM" ] && [ ! -f "$f" ]; then
		f="$(list_path0 "$1")"
	fi
	echo "$f"
}
# The spec's gear set at PHASE (GEAR_OUT wins), none when it has no gearOut.
gear_path() {
	g="${GEAR_OUT:-$(at_phase "$(field "$1" gearOut)")}"
	echo "${g:-none}"
}
def_out="$(list_path "$spec")"
def_effects="$(field "$spec" effectsOut)"
def_effects="$(at_phase "${def_effects:-ui/$dir/bis/level60_phase0_$spec.effects.json}")"
effects_out="${EFFECTS_OUT:-$def_effects}"
# The effects file values items in DPS for BayovCore's stat score, which has no tank or healer side.
if [ -n "$bench" ] && [ -z "$EFFECTS_OUT" ]; then
	effects_out=none
fi
# A SLOTS run is a quick rerun of a few lists, so it writes the effects file only when asked.
if [ -n "$SLOTS" ] && [ -z "$EFFECTS_OUT" ]; then
	effects_out=none
fi
content=tools/rotopt/phase0_content.json
enchants=tools/rotopt/phase0_enchants.json
out="${OUT:-$def_out}"
from="$(from_path "$spec")"
# The faction guard (RACE above). DRY_RUN and GEAR_ONLY rank nothing, so they skip it.
if [ -z "$DRY_RUN$GEAR_ONLY$MIX_FACTIONS" ]; then
	race="${RACE:-$(jq -r '.raid.parties[0].players[0].race' "$req")}"
	faction="$(go run --tags=with_db ./tools/rotopt -race-faction "$race")"
	guard="$from $out"
	if [ -n "$USABLES_ONLY" ]; then
		guard="$def_out"
	elif [ -n "$RACE" ] && [ "$out" != "$from" ]; then
		guard="$out"
	fi
	for f in $guard; do
		if [ ! -f "$f" ]; then
			continue
		fi
		list_faction="$(jq -r '.faction // empty' "$f")"
		if [ -n "$list_faction" ] && [ "$list_faction" != "$faction" ]; then
			echo "$f is a $list_faction list ($(jq -r .race "$f")), but this run's race is $race ($faction)." >&2
			echo "Set RACE to a $list_faction race, or MIX_FACTIONS=1 to run it anyway." >&2
			exit 1
		fi
	done
fi
# The item pool (see above). Every run writes it again first, so it follows db.json and the hand
# check. exclude is what the phase doesn't have: the later phases' items and the excluded ones.
# rotopt leaves them out of the search and takes them off the starting set (-gear-pool), and the
# list's picks give their place up (picks below).
pool=tools/rotopt/item_pool.json
# Written to a temporary file and renamed, so runs started together (one per spec, up to nproc)
# never read a half-written pool (2026-12-17: four of six parallel runs died on a jq parse error).
# USABLES_ONLY searches nothing, so it takes the pool as it is.
if [ -z "$USABLES_ONLY" ]; then
	pool_tmp="$pool.$$.tmp"
	go run --tags=with_db ./tools/rotopt -item-pool-write "$pool_tmp" -gear-content "$content"
	mv -f "$pool_tmp" "$pool"
fi
exclude="$(jq -r --argjson p "$phase" '[(.items[] | select(.phase > $p) | .id), .excluded[].id] | join(",")' "$pool")"
# skipped is what the user leaves out of their own character for now (avail "skipped" in the hand
# check). Only a character list ("character": true in the spec table) honours it: the search
# never picks it (-gear-no-pick), but the list still ranks it with its real loss. The report's
# lists give every spec all of the phase's gear (user, 2026-12-07), so they skip nothing.
# not_picks is what a pick gives its place up for (picks below).
#
# The character's choices (skipped above, pinned below) are the user's for now, in Phase 0. A later
# phase's character list is the final list of that phase, with every unlock done (all reputations,
# recipes and raids, user 2026-12-10), so it honours neither: CHOICES=1 brings them back, and
# CHOICES=0 drops them at Phase 0 too.
choices="${CHOICES:-$([ "$phase" = 0 ] && echo 1 || echo 0)}"
skipped=""
if [ "$(field "$spec" character)" = true ] && [ "$choices" = 1 ]; then
	skipped="$(jq -r '[.items[] | select(.avail == "skipped") | .id] | join(",")' "$pool")"
fi
# swap_only is the items the user only swaps in when a condition holds ("noPick" in the hand check,
# with the reason), like Chained Essence of Eranikus (user, 2027-01-01). No list picks one, the user's own
# character lists included, and no DPS Report build wears one (tools/dps_report/no_pick.py). The
# lists still rank it with its real loss, and its conditional ranks ("vs 4 mobs") still say bis
# when it beats the picks (-gear-swap-only), so Auto Swap and the usables keep it.
swap_only="$(jq -r '[to_entries[] | select(.value.noPick) | .key] | join(",")' "$content")"
not_picks="$exclude${skipped:+,$skipped}${swap_only:+,$swap_only}"
# The pool's unique-equip categories by item, for the picks' limits (ARTISAN_TIER_CAP above).
cats="$(jq -c '[.items[] | select(.uniqueCategory) | {key: (.id | tostring), value: .uniqueCategory}] | from_entries' "$pool")"
# pinned is what the user has settled on ("pin" in the hand check, Brain Hacker and Five Thunders
# 7 since 2026-12-06): it stays on its slot (-gear-pin), every other item of that slot is ranked
# but never picked, and the run ranks the other slots around it.
# A pin with "pinFor" (spec keys) holds only for those specs: the user picked Brain Hacker for
# Enhancement, not for every spec that can wield it, and the Five Thunders 7 are the user's character
# only too (user, 2026-12-07: the report's lists don't take the character's choices). pinned_for gives one spec's pins.
pinned=""
if [ "$choices" = 1 ]; then
	pinned="$(jq -r '[.items[] | select(.pin) | .id] | join(",")' "$pool")"
fi
pinned_for() {
	jq -nr --arg s "$1" --arg ids "$pinned" --slurpfile c "$content" '
		[$ids | split(",")[] | select(. != "") | select(($c[0][.].pinFor // [$s]) | index($s))] | join(",")'
}
pool_flags="-gear-pool $pool -gear-pool-phase $phase -artisan-tier-cap $artisan_cap"
# The gear search's pool, without the search: DRY_RUN=1 (see above).
if [ -n "$DRY_RUN" ]; then
	dry_dir="${DRY_RUN_DIR:-orchestration/round_notes_2026-11-11/phase${phase}_pool}"
	mkdir -p "$dry_dir"
	go build --tags=with_db -o "$tmp/rotopt" ./tools/rotopt
	for s in $(echo "$spec" | tr , ' '); do
		jq '.raid.parties[0].players[0].rotation' "$(req_file "$s")" >"$tmp/$s.apl.json"
		settings "$s" >"$tmp/$s.json"
		# shellcheck disable=SC2046
		"$tmp/rotopt" -apl "$tmp/$s.apl.json" -settings "$tmp/$s.json" -durs "$dur" \
			-gear-search $pool_flags \
			$(weapon_flags "$s") $(bench_flags "$s") -gear-pool-spec "$s" \
			-gear-content "$content" -gear-pool-report "$dry_dir/$s.json" "$@" >/dev/null
		echo "$s at phase $phase: list $(list_path "$s"), from $(from_path "$s"), gear set $(gear_path "$s")"
		jq -r --arg phase "$phase" '"\(.spec): \(.items) items at phase \($phase), \(.unmodelled | length) unmodelled, \(.hiddenStats | length) hidden stats, \(.unlisted) unlisted, \(.factionDropped | length) left out as \(if .faction == "Horde" then "Alliance" else "Horde" end) only"' "$dry_dir/$s.json"
	done
	exit 0
fi

# The list's picks, with their suffix and enchant, in the order of the equipment list, as a jq
# expression on $list[0]. An empty slot (the off hand next to a two hander) has no pick.
#
# A pick the phase doesn't have now ($gone: $not_picks, a later phase's item, an excluded one or
# a skipped one) gives its place to the best entry of its list that the phase has, and isn't the
# slot's other pick for rings and trinkets. It keeps the pick's enchant when it has none of its
# own. rotopt takes such an item off the starting set, so without this a RANK_ONLY run started
# with the slot empty: on 2026-11-26 the Armaments of Battle rewards went out (the Argent Dawn quests aren't in
# Forever), and Talisman of Ascendance was a pick on six lists.
#
# The filter is in parentheses: the callers add "as $items | ..." after it, and that body must see
# the settings, not the reduce's state (2026-12-10, every PHASE 1 search wrote {out, n} into them).
#
# The picks keep the unique-equip limits too (ARTISAN_TIER_CAP above): a pick past its category's
# limit, a third Artisan's Tier piece of a list made before the cap, gives its place to the best
# entry of its list that keeps them, the earlier slots first.
picks='($list[0].slots as $s
	| ($gone | split(",") | map(select(. != "") | tonumber)) as $np
	| def start($k): [$s[$k][]? | select(.bis)] as $p
		| reduce ($p[] | select(.id as $i | $np | index($i))) as $gone ([$p[] | select(.id as $i | $np | index($i) | not)];
			[.[].id] as $have
			| . + [first($s[$k][] | select(.id as $i | ($np | index($i) | not) and ($have | index($i) | not)))
				| if .enchant == null and $gone.enchant then .enchant = $gone.enchant else . end]);
	def pick($k; $i): (start($k)[$i]) as $p
		| if $p == null then {} else {id: $p.id} + (if $p.suffix then {randomSuffix: $p.suffix} else {} end)
			+ (if $p.enchant then {enchant: $p.enchant} else {} end) end;
	def lim($c): if $c == 708 then $artisan else 1 end;
	def room($n; $id): $cats[$id | tostring] as $c | $c == null or (($n[$c | tostring] // 0) < lim($c));
	def worn($n; $id): $cats[$id | tostring] as $c
		| if $c == null then $n else $n + {($c | tostring): (($n[$c | tostring] // 0) + 1)} end;
	reduce ([["head", 0], ["neck", 0], ["shoulder", 0], ["back", 0], ["chest", 0], ["wrist", 0], ["hands", 0],
		["waist", 0], ["legs", 0], ["feet", 0], ["finger", 0], ["finger", 1], ["trinket", 0], ["trinket", 1],
		["mainhand", 0], ["offhand", 0], ["ranged", 0]][]) as $o ({out: [], n: {}};
		pick($o[0]; $o[1]) as $p
		| (if $p.id == null or room(.n; $p.id) then $p
			else [.out[].id] as $have | .n as $n
				| first(($s[$o[0]][]? | select(.id as $i | ($np | index($i) | not) and ($have | index($i) | not) and room($n; $i))
					| {id} + (if .suffix then {randomSuffix: .suffix} else {} end)
					+ (if .enchant then {enchant: .enchant} elif $p.enchant then {enchant: $p.enchant} else {} end)), {})
			end) as $q
		| .out += [$q] | .n = (if $q.id == null then .n else worn(.n; $q.id) end))
	| .out)'
# The gear set of a list's picks, without a search or a ranking: GEAR_ONLY=1 (see above).
if [ -n "$GEAR_ONLY" ]; then
	for s in $(echo "$spec" | tr , ' '); do
		g="$(gear_path "$s")"
		if [ "$g" = none ]; then
			echo "SPEC $s has no gearOut in $specs" >&2
			exit 1
		fi
		# A set at PHASE comes from that phase's list, never from the Phase 0 fallback.
		f="${FROM:-$(list_path "$s")}"
		if [ ! -f "$f" ]; then
			echo "SPEC $s has no list at $f" >&2
			exit 1
		fi
		mkdir -p "$(dirname "$g")"
		jq -n --slurpfile list "$f" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' | {items: .}' >"$g"
		echo "wrote $g from $f"
	done
	exit 0
fi

# From here on there's one spec.

jq '.raid.parties[0].players[0].rotation' "$req" >"$tmp/enh.apl.json"
settings "$spec" >"$tmp/enh.json"

# The usables file of the spec's list at PHASE (docs/usables.md), measured on that list's picks.
# USABLES_ONLY=1 runs only this. It covers the trinkets of the list and of its dungeon list.
usables_out="${USABLES_OUT:-${def_out%.bis.json}.usables.json}"
dungeon_list="${def_out%.bis.json}.dungeon.bis.json"
# The uses' fight length (USE_DUR, see above). A tank or healer list counts them inside its boss
# fights (0, set above). A dungeon list values each on 90s (user, 2026-11-20), and every other DPS
# list on the report's own fight, its request's encounter.duration (user, 2027-01-01).
if [ -z "$bench" ]; then
	if [ "$out" = "$dungeon_list" ]; then
		use_dur="${USE_DUR:-90}"
	else
		use_dur="${USE_DUR:-$(jq -r '.encounter.duration // empty' "$req")}"
	fi
	if [ -z "$use_dur" ]; then
		echo "$req has no encounter.duration for USE_DUR, so set USE_DUR." >&2
		exit 1
	fi
fi
measure_usables() {
	lists="$def_out"
	if [ -f "$dungeon_list" ]; then
		lists="$lists,$dungeon_list"
	fi
	jq --slurpfile list "$def_out" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' as $items | .raid.parties[0].players[0].equipment.items = $items' \
		"$tmp/enh.json" >"$tmp/usables.json"
	effects=""
	if [ -f "$def_effects" ]; then
		effects="-usables-effects $def_effects"
	fi
	# What the numbers depend on, for the file's stale check. Without node the file has none, and
	# the check says so.
	inputs=""
	if node tools/dps_report/stale.mjs --usables-fingerprint "${def_out%.bis.json}.usables.json" --usables-spec "$spec" >"$tmp/inputs.json"; then
		inputs="-usables-inputs $tmp/inputs.json"
	else
		echo "No fingerprint for $usables_out, so stale.mjs --usables will call it stale." >&2
	fi
	# shellcheck disable=SC2086
	go run --tags=with_db ./tools/rotopt -apl "$tmp/enh.apl.json" -settings "$tmp/usables.json" -durs "$dur" \
		-usables-out "$usables_out" -usables-lists "$lists" $effects $inputs \
		-gear-rank-spec "$(rank_spec "$spec")" -gear-rank-sim "$sim" "$@"
}
if [ -n "$USABLES_ONLY" ]; then
	if [ -n "$bench" ] || [ ! -f "$def_out" ]; then
		echo "USABLES_ONLY needs a DPS spec with a list at $def_out" >&2
		exit 1
	fi
	measure_usables "$@"
	exit 0
fi

rank_only=""
if [ -n "$USE_READY_ONLY" ]; then
	EFFECTS_ONLY=1
	effects_out=none
fi
if [ -n "$EFFECTS_ONLY" ]; then
	RANK_ONLY=1
	if [ -n "$SLOTS" ]; then
		echo "SLOTS doesn't go with EFFECTS_ONLY" >&2
		exit 1
	fi
fi
if [ -n "$RANK_ONLY" ]; then
	# A SLOTS run copies the other slots' lists from FROM, and an EFFECTS_ONLY or USE_READY_ONLY
	# run writes values that go next to them, so FROM must have been ranked on the same fight
	# lengths. A 180s list with 170s ranks in a few slots reads as one list but isn't. MIX_DURS=1
	# goes on anyway. A run that ranks every slot takes only FROM's picks as its start and no
	# numbers, so it can move a list to a new length. A list whose use_dur alone moves (the DPS
	# lists of 2027-01-01, 90 to 170) can take MIX_DURS=1 with SLOTS naming every slot that has an
	# item with a use (an entry with a cooldown line): a slot without one shares the base's use
	# values with every item it ranks (prepareUses in use_values.go), so its losses don't move.
	from_durs="$(jq -r '"\(.durations[0] // "none")/\(.use_dur // "none")"' "$from")"
	# Tank and healer lists rank on encounters, not fight lengths, so the check skips them.
	if [ -n "$SLOTS$EFFECTS_ONLY" ] && [ "$from_durs" != "$dur/$use_dur" ] && [ -z "$MIX_DURS" ] && [ -z "$bench" ]; then
		echo "$from was ranked at durations[0]/use_dur $from_durs, not DUR/USE_DUR $dur/$use_dur." >&2
		echo "Rank every slot of it again first (RANK_ONLY=1 without SLOTS), or set MIX_DURS=1 to rerun on it anyway." >&2
		exit 1
	fi
	jq --slurpfile list "$from" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' as $items | .raid.parties[0].players[0].equipment.items = $items' \
		"$tmp/enh.json" >"$tmp/picks.json"
	mv "$tmp/picks.json" "$tmp/enh.json"
	rank_only=-gear-rank-only
	if [ -n "$SLOTS" ]; then
		rank_only="$rank_only -gear-rank-slots $SLOTS -gear-rank-from $from"
	fi
elif [ -n "$SLOTS" ]; then
	echo "SLOTS needs RANK_ONLY=1" >&2
	exit 1
elif [ "$phase" != 0 ] && [ -f "$from" ]; then
	# A later phase's search starts from FROM's picks (the Phase 0 list at first), a sound set.
	jq --slurpfile list "$from" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' as $items | .raid.parties[0].players[0].equipment.items = $items' \
		"$tmp/enh.json" >"$tmp/picks.json"
	mv "$tmp/picks.json" "$tmp/enh.json"
fi

# What we write: the list (not with EFFECTS_ONLY) and the effects file (not with EFFECTS_OUT=none).
mkdir -p "$(dirname "$out")"
outputs="-gear-rank-out $out"
if [ -n "$EFFECTS_ONLY" ]; then
	# The sets the effects file values are the ones with a piece on FROM.
	outputs="-gear-effects-list $from"
fi
if [ "$effects_out" != none ]; then
	outputs="$outputs -gear-effects-out $effects_out"
fi
if [ -n "$USE_READY_ONLY" ]; then
	outputs="-gear-use-ready-out $tmp/use_ready.json -gear-rank-from $from"
fi

# A tank or healer set's score is many sims (six or fourteen boss runs), each at the report's 1000
# iterations or more, so it runs fewer iterations and keeps fewer items for the full sims
# (Tanks and healers above). Arguments after ours still win.
iters="-iters 2000 -gear-screen-iters 300 -gear-screen-keep 40"
confirm="-gear-rank-confirm-iters 20000 -gear-rank-enchant-iters 10000"
if [ -n "$bench" ]; then
	iters="-iters 1000 -gear-screen-iters 300 -gear-screen-keep 15"
	if [ -n "$OLD_SCREEN" ]; then
		iters="$iters -gear-ep-keep 25 -gear-ep-settings $req"
	fi
	confirm="-gear-rank-confirm-iters 5000 -gear-rank-enchant-iters 3000"
fi

# The scored shortlist (tools/rotopt/shortlist.go, gear pick rework 2026-12-06): before the search,
# each slot's pool becomes its best SHORTLIST_N items (the table's shortlistN, 20 by default) by a
# score the sim measures once on the current set (stat weights below and above each cap, effects,
# weapons, set bonuses), plus the guide items (tools/rotopt/bis_guides.json), the current picks,
# the items with an effect the score can't value and the other pieces of a valued set. The full
# sims then pick from it as before. The measured values are cached in .cache/rotopt_shortlist,
# keyed by the sim's sources and the spec's settings. The table of scores goes next to the list
# (<list>.shortlist.md and .json). OLD_SCREEN=1 runs the old screen of the whole pool (and the
# tanks' and healers' EP trim) instead.
#
# SHORTLIST_CHECK=1 builds the shortlist only and checks it against the current list: every pick,
# every entry above a pick (the gear auditor's open items) and REQUIRE (more item ids, comma
# separated) must be on it. It prints the recall of each and fails when one is missing. The table
# goes to SHORTLIST_OUT (a temporary file by default, so the list's own table stays).
#
#   SHORTLIST_CHECK=1 SPEC=fury_dw tools/rotopt/bis_phase0.sh
#
# The caps whose sides get their own stat weights (the table's caps, or by role): 8% hit for
# melee, hunters and tanks, 17% spell hit for casters, 440 Defense for tanks and uncrushable for shield tanks, none for healers.
spec_caps() {
	c="$(field "$1" caps)"
	if [ -n "$c" ]; then
		[ "$c" = none ] || echo "$c"
		return
	fi
	case "$(field "$1" bench)" in
	tank)
		# Shield tanks (Protection Warrior and Paladin, Warden) also have uncrushable: miss +
		# dodge + parry + block at 102.4% on the character sheet against a level 63 boss.
		case "$1" in
		druid_*) echo melee:8,defense:440 ;;
		*) echo melee:8,defense:440,uncrushable:102.4 ;;
		esac
		;;
	heal) ;;
	*)
		case "$1" in
		ele | balance | mage_* | shadow | smite | affliction | affliction_* | demonology | destruction | destruction_*) echo spell:17 ;;
		*) echo melee:8 ;;
		esac
		;;
	esac
}
# The slots whose weapons get a measured weapon value: none where weapon damage does nothing
# (casters, healers, druids in forms), the ranged slot too for hunters.
spec_weapon_slots() {
	case "$(class_of "$1")" in
	hunter) echo mainhand,offhand,ranged ;;
	druid) ;;
	*)
		if [ "$(field "$1" bench)" = heal ] || [ "$(spec_caps "$1")" = spell:17 ]; then
			echo ""
		else
			echo mainhand,offhand
		fi
		;;
	esac
}
shortlist=""
if [ -z "$OLD_SCREEN" ] && [ -z "$EFFECTS_ONLY" ]; then
	# The current set the values are measured on: the current list's picks, or the report's
	# request when there's no list yet.
	ref="$req"
	if [ -f "$from" ]; then
		jq --slurpfile list "$from" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' as $items | .raid.parties[0].players[0].equipment.items = $items' \
			"$tmp/enh.json" >"$tmp/ref.json"
		ref="$tmp/ref.json"
	fi
	# N: 20, 45 for healers, whose scores sit near the noise (their effects are mostly 0 and
	# the totals of a slot's top 40 lie within a point of each other).
	sl_n="${SHORTLIST_N:-$(field "$spec" shortlistN)}"
	if [ -z "$sl_n" ] && [ "$bench" = heal ]; then
		sl_n=45
	fi
	sl_iters=1000
	# The check's "above a pick" counts an entry only past the gear auditor's noise: 1 DPS, or
	# 0.5% (tanks) and 1.5% (healers) of the table's scoreRef.
	sl_noise=1
	if [ -n "$bench" ]; then
		sl_iters=500
		pct=0.5
		if [ "$bench" = heal ]; then
			pct=1.5
		fi
		sl_noise="$(jq -n --argjson p "$pct" --argjson r "$(field "$spec" scoreRef)" '$p * $r / 100')"
	fi
	sl_out="${SHORTLIST_OUT:-${out%.bis.json}.shortlist}"
	if [ -n "$SHORTLIST_CHECK" ]; then
		sl_out="${SHORTLIST_OUT:-$tmp/check.shortlist}"
	fi
	shortlist="-gear-shortlist -gear-shortlist-n ${sl_n:-20} -gear-shortlist-settings $ref -gear-shortlist-iters $sl_iters
		-gear-shortlist-caps=$(spec_caps "$spec") -gear-shortlist-weapon-slots=$(spec_weapon_slots "$spec")
		-gear-shortlist-guides tools/rotopt/bis_guides.json -gear-shortlist-spec $spec -gear-shortlist-current $from
		-gear-shortlist-out $sl_out"
	if [ -n "$SHORTLIST_CHECK" ]; then
		# At a later phase the spec's guide items are required too, so one the pool lacks shows.
		require="$REQUIRE"
		if [ "$phase" != 0 ]; then
			guides="$(jq -r --arg s "$spec" '(.[$s] // []) | join(",")' tools/rotopt/bis_guides.json)"
			require="$(echo "$require,$guides" | sed 's/^,//; s/,$//')"
		fi
		shortlist="$shortlist -gear-shortlist-check -gear-shortlist-require ${require:-none} -gear-shortlist-noise $sl_noise"
	fi
fi
# The conditional and cooldown ranks need the uses valued on their own (USE_DUR), and a boss file
# sets the fight a condition would change, so a tank or healer list has neither.
rank_extra="-gear-rank-conditions -gear-rank-cooldowns -gear-rank-use-ready"
if [ -n "$bench" ]; then
	rank_extra=""
fi
# shellcheck disable=SC2046,SC2086
go run --tags=with_db ./tools/rotopt -apl "$tmp/enh.apl.json" -settings "$tmp/enh.json" -durs "$dur" $iters \
	-gear-search $pool_flags \
	-gear-exclude "$exclude" -gear-no-pick "$skipped" -gear-swap-only "$swap_only" -gear-pin "$(pinned_for "$spec")" -gear-content "$content" \
	-gear-rank-name "Phase $phase" -gear-rank-keep 25 $(weapon_flags "$spec") $(bench_flags "$spec") \
	-gear-rank-spec "$(rank_spec "$spec")" -gear-rank-sim "$sim" \
	-gear-rank-enchants tools/rotopt/phase0_enchants.json $confirm \
	$rank_extra -gear-effects-iters 10000 \
	-use-dur "$use_dur" -use-iters 20000 -use-aoe-targets "$aoe_targets" -use-boss-dur "$use_boss_dur" $outputs $rank_only $shortlist "$@"
if [ -n "$SHORTLIST_CHECK" ]; then
	exit 0
fi

if [ -n "$USE_READY_ONLY" ]; then
	# Each main hand entry's "use ready" line takes the place of its old one.
	jq --slurpfile lines "$tmp/use_ready.json" '.slots.mainhand |= map(. as $e
		| ([$lines[0][] | select(.id == $e.id and (.suffix // 0) == ($e.suffix // 0))] | first) as $l
		| if $l then .conditional = ([(.conditional // [])[] | select(.label != "use ready")] + [$l.conditional]) else . end)' \
		"$from" >"$tmp/list.json"
	mv "$tmp/list.json" "$out"
	echo "wrote the use ready lines into $out"
	exit 0
fi
if [ -n "$EFFECTS_ONLY" ]; then
	exit 0
fi

# The pool's status on every entry: avail "doubtful" when we don't know a way to get it yet, and
# its note and doubt (item_pool.json).
#
# An item the phase lacks never joins the search, but a SLOTS run copies the other lists from
# FROM as they were, so an item that went out since stays on them. We drop it there. A pick that
# went out stays and we warn, since its slot needs a ranking of its own (name it in SLOTS).
jq --arg gone "$exclude" '($gone | split(",") | map(select(. != "") | tonumber)) as $np
	| .slots |= map_values(map(select(.bis or (.id as $i | $np | index($i) | not))))' "$out" >"$tmp/list.json"
mv "$tmp/list.json" "$out"
out_picks="$(jq -r --arg gone "$exclude,$swap_only" '($gone | split(",") | map(select(. != "") | tonumber)) as $np
	| .slots | to_entries[] | .key as $slot | .value[]
	| select(.bis and (.id as $i | $np | index($i))) | "\(.id) \(.name) (\($slot))"' "$out")"
if [ -n "$out_picks" ]; then
	echo "Picks phase $phase doesn't have now, or that is only a swap, so rank their slots again (SLOTS):" >&2
	echo "$out_picks" >&2
fi
# A list that honours no character choices (CHOICES above) drops the "skipped" tag too.
jq --slurpfile pool "$pool" --arg choices "$choices" '([$pool[0].items[] | {key: (.id | tostring), value: .}] | from_entries) as $rows
	| .slots |= map_values(map(
	. as $e | ($rows[$e.id | tostring] // {}) as $r
	| ([$r.note // empty, $r.doubt // empty] | join(" · ")) as $note
	| del($e.avail, $e.note) + (if $r.avail and ($r.avail != "skipped" or $choices == "1") then {avail: $r.avail} else {} end)
		+ (if $note != "" then {note: $note} else {} end)))' \
	"$out" >"$tmp/list.json"
mv "$tmp/list.json" "$out"
# The short lines the BiS views show for each entry (source, caveat, detail), cut out of its
# note (tools/rotopt/bis_source.py).
python3 tools/rotopt/bis_source.py "$out"

# The unchecked items and enchants: picks and top 5s the content checks don't list (see above).
# PvP rank gear needs no check of its own: pvp_rank.go decides what counts, by rule.
unlisted="$(jq -r --slurpfile content "$content" --slurpfile enchants "$enchants" --slurpfile pool "$pool" '
	([$pool[0].items[] | select(any(.sources[]?; .kind == "pvp rank")) | {key: (.id | tostring), value: true}] | from_entries) as $rank
	| [.slots | to_entries[] | .key as $slot | .value | to_entries[]
		| select(.key < 5 or .value.bis) | .value | select($content[0][.id | tostring] == null and ($rank[.id | tostring] | not))
		| "item \(.id) \(.name) (\($slot)\(if .bis then ", pick" else "" end))"]
	+ [(.enchants // {}) | to_entries[] | .key as $slot | .value | to_entries[]
		| select(.key < 5 or .value.bis) | .value | select($enchants[0][.spell | tostring] == null)
		| "enchant \(.spell) \(.name) (\($slot)\(if .bis then ", pick" else "" end))"]
	| unique[]' "$out")"
if [ -n "$unlisted" ]; then
	echo "Not in $content or $enchants, so not checked for Phase $phase:" >&2
	echo "$unlisted" >&2
	if [ -z "$ALLOW_UNLISTED" ]; then
		echo "Check them and add them, or set ALLOW_UNLISTED=1. $out is written." >&2
		exit 1
	fi
fi

# The picks as the spec's Phase 0 gear set (gearOut), when we wrote the real list: the sim UI's
# "Phase 0" gear preset (ui/enhancement_shaman/presets.ts) and the DPS Report's gear for the
# spec. GEAR_OUT=none skips it.
gear_out="$(gear_path "$spec")"
if [ -z "$OUT" ] && [ "$gear_out" != none ]; then
	jq -n --slurpfile list "$out" --arg gone "$not_picks" --argjson cats "$cats" --argjson artisan "$artisan_cap" "$picks"' | {items: .}' >"$gear_out"
fi

# The spec's usables file, when it has one: a new list can have a new set, whose trinkets are worth
# something else, and new trinkets. USABLES=0 skips it.
if [ -f "$usables_out" ] && [ "${USABLES:-1}" != 0 ] && { [ "$out" = "$def_out" ] || [ "$out" = "$dungeon_list" ]; }; then
	measure_usables
fi
