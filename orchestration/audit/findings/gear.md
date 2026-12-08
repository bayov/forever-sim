# Findings: Synthetic gear

Format and rules: `orchestration/audit/PASS.md`. Newest first.

## Open

### gear-20261207-3: Horde melee lists predate today's Windfury Totem and item-proc sim changes; the report now sits 2 to 4.4% above them
- severity: medium (estimate; picks not re-measured. Fury DW 1003.9 list vs 1048.1 report, +4.4%)
- affects: Fury DW, Fury 2H, Arms, Combat Swords, Seal Fate Swords (and Hunter SV, gear-20261207-1)
- found: 2026-12-07, 15b2f29f (work tree publish run 20261207-15b2f29)
- evidence: list `dps` vs ui/dps_report/data/builds.json: fury_dw 1003.9 (sim 687b60726) vs 1048.1; fury 1017.0 (c47466044) vs 1038.5; arms 991.8 (5f96c4bb5) vs 1013.3; combat swords 1012.0 (e569ac5f1) vs 1037.1; SF swords 1042.2 vs 1061.9. Casters sit 0.5-1.6% under their lists (the usual fight difference), so the sign flip is the sim: 10554587 (Windfury Totem strike is a special, never glances) and 65cedfe2 (item strikes roll no chili) are after every one of these lists' sim commits. Pass doc step 7: stale.
- 2026-12-08 (pass 104, master a557c7f2e): Fury 1054.4 (report 1060.9), Fury 2H/Arms 1025.0 (1021.6), Combat Swords 1048.3 (1049.2), SF Swords 1078.4 (1073.5) re-ranked and now within noise of the shared run. Still under: Combat Daggers 956.0 vs 977.1, Assassination 962.3 vs 979.9, SF Daggers 1002.1 vs 1016.4, Subtlety 1028.0 vs 1048.0 (1.4 to 2.1%), Hunter SV 989.5 vs 1022.3 (gear-20261207-1).
- proposed fix: RANK_ONLY re-rank of the weapon, hit and trinket slots of these lists on current master; regenerate requests if a pick moves.
- needs: orchestrator fix

### gear-20261207-1: Hunter Survival list (989.5, sim 8158e1880+) sits 2.9% under its report request (1018.1)
- severity: medium (about 29 DPS; the other three hunter lists are 1.2-1.4% over their requests on sim f8bae4308)
- affects: Hunter SV (Orc Horde list, three requests)
- found: 2026-12-07, master 86100bc47
- evidence: `jq .dps,.sim ui/hunter/bis/level60_phase0_hunter_sv.bis.json` = 989.51, 8158e1880012+; shared run `runs/master/summary.tsv` hunter__survival 1018.12 (hunter__survival-wolf 994.3). BM/MM/LW lists were made on f8bae4308 and sit 11-14 DPS over their requests. The SV list's sim commit is older and carries a dirty-tree marker. Not measured further; the gap may be talents or the sim, not picks.
- 2026-12-07 (15b2f29f publish): unchanged, 989.5 vs 1018.3. See gear-20261207-3 (same sim changes).
- proposed fix: re-run the SV list on current master (bis_phase0.sh) or confirm the request's talents match the list's.
- needs: orchestrator fix

### gear-20261206-3: 40+ DPS lists are not yet re-ranked on the no-budget pool; 17 still pick the now-out Watchers signets
- severity: high (open items sit 5 to 15 DPS above picks on many specs; the picks of the lists below may change)
- affects: Affliction, Demonology, Destruction, Shadow, Smite, Arms, Fury 2H/DW, Retribution, Hunter BM/MM/LW/SV, all five rogue lists, Balance, Elemental, Feral; and the 12-06 Mage Frostfire list (Warden's Signet of Brilliance 275982 picked)
- found: 2026-12-06, master 6069ef8be
- evidence: `python3 tools/audit/gear/phase0_check.py` (259 flags: 158 "open item above pick", 97 "excluded"). 7b1165f5b ruled the Watchers, Warden's and Tracker's signets out (user, 2026-12-06); lists made 12-03/04 still pick Watcher's Signet of Brilliance/Ferocity (275977, 275976) and, for Frostfire, 275982. Largest gaps: Destruction Mindfang 20214 +15.0 (main hand), Elemental Mindfang +13.4, Subtlety Felstriker 12590 +13.3, Balance Hand of Edward the Odd 2243 +10.9, Combat Swords Teebu's Blazing Longsword 1728 +13.0, Hunter SV Teebu's +10.2, Smite +10.5. Cause: only Enhancement (12-06) and Mage were re-ranked on the new pool; 9a9c8f97e is the brief for the per-class re-rank, so this is the pass-doc case "a re-rank in progress", tracked here so none is forgotten. Tank lists (up to 88) are the tank pass's.
- 2026-12-06 (pass 99, master ba4bd132d): flags 259 -> 184. Re-ranked and clean of Watchers signets: Affliction, Demonology, Destruction, Arms, Fury 2H/DW, Elemental, Enhancement, Marksmanship, the four Mage lists (remaining flags there: Arms Darkmoon Maelstrom +2.0, Demonology Bonecreeper Stylus +1.4, Enhancement Unstoppable Force +3.9 and Dryad's Wrist Bindings +1.4, and user-skipped picks). Still not re-ranked: Shadow, Smite, Retribution, Hunter BM/SV/LW, five rogue lists, Balance, Feral (all 12-03/04 lists). Druid Bear x3 and Restoration still pick the out signets (tank/healer passes).
- 2026-12-07 (pass 100): flags 184 -> 146 (67 open-above-pick, rest excluded or skipped). Rogue lists clean but Subtlety ranged Deep Jungle Rifle 1.21 over the pick (noise level). Ret still names the excluded Watcher's signet (275977).
- 2026-12-07 (pass 101, master d20ea619b): flags 146 -> 80 (about 40 are DPS). Re-ranked and clean: Hunter BM/MM/SV/LW (faction copies too), Balance (both), Feral (both). Still not re-ranked: Shadow (Mindfang +6.2, Tome of Shadow Force +4.2, Watcher's signet 275977 picked), Smite (Hand of Edward +10.5, signet picked), Retribution (signet 275977; Heart of Wyrmthalak +2.8). Small leftovers: MM Mark of Fordring +1.26.
- 2026-12-07 (pass 102, master aae89c250): flags 80 -> 53 (98 lines incl. tank/healer). Retribution (3 sets), Affliction (both factions), Balance/Balance Horde re-ranked, clean of flags, no excluded signet. Still not re-ranked: Shadow (Mindfang +6.2, Tome of Shadow Force +4.2, signet 275977) and Smite (Hand of Edward +10.5, Mindfang +9.3, signet 275977). Lists vs shared run (180s): Ret 983.9 vs 971.2, Affliction 960.3 vs 949.3, Balance 888.5 vs 869.9; no sim change since the lists' sim 8158e1880 (1-2%, the standing fight difference; noted).
- 2026-12-07 (pass 103, master 86100bc47): flags 53 -> 20 (about 7 DPS: Arms Darkmoon Maelstrom +2.0, Demonology Stylus +1.4, Enhancement Unstoppable Force +3.9 and Dryad's +1.4, Subtlety rifle +1.2; the rest tank/healer). Hunter BM/MM/SV/LW re-ranked on every slot (7% hit), requests and race rows regenerated; Shadow and Smite lists (12-06) no longer flagged, but still dated 12-06 (Shadow 963.5 vs report 949.0, Smite 708.4 vs 699.2, 1-1.5%, noted).
- 2026-12-08 (pass 104, master a557c7f2e): DPS flags 8 (tank/healer lines belong to their passes): Enhancement base list main hand Unstoppable Force 19323 +6.50 (was +3.9; level60_phase0_report is clean), Fury trinket Hand of Justice 11815 +2.14 (new, list re-made 12-07), Demonology ranged Bonecreeper Stylus +1.42, Subtlety ranged Deep Jungle Rifle +1.21 (noise).
- proposed fix: re-rank each class on the item pool (bis_phase0.sh), then regenerate its requests; start with those already named in gear-20261206-1 (rogues, Marksmanship, Lone Wolf) since they are stale on the sim too. Re-run Mage Frostfire without the Warden signet.
- needs: orchestrator fix


### gear-20261206-1: 8 Phase 0 lists were searched before the Dec 4/5 class tuning and are 4 to 26% off the report
- severity: high (the lists' picks may shift; Rogue lists sit 5 to 26% under the report, Enhancement 9% under)
- affects: Rogue Assassination, Subtlety, Combat Swords, Combat Daggers; Hunter MM (list 5% over), Lone Wolf (10% over); Enhancement; Shadow (4% under)
- found: 2026-12-06, master d7ac19d25
- evidence: list `dps` (sim commit) vs shared run 180s DPS: Assassination 831 (5f088bfe2) vs 957; Subtlety 804 (185c0b6f2) vs 1013; Combat Swords 872 vs 946; Combat Daggers 860 vs 901; Enhancement 951 vs 1038; Shadow 864 vs 900; Hunter MM 1067 vs 1012; Lone Wolf 1104 vs 995. `git log 5f088bfe2..origin/master -- sim/rogue sim/hunter sim/shaman sim/priest` shows the Dec 4/5 class tuning (aab9b8573 rogue, 001f66d79 hunter, 12c6d44ac shaman, 22419e204 priest). Rogue Seal Fate Swords (re-ran Dec 5, 998 vs 984) and the other specs (within about 2%) are fine. Estimate; the pick changes themselves are not measured.
- 2026-12-07 (pass 100, master 3d9be5f2b): all six rogue lists re-ranked on Undead Horde (Assassination 962.3, Combat Daggers 956.0, Combat Swords 1012.0, SF Daggers 1002.1, SF Swords 1042.2, Subtlety 1028.0); gear sets equal the lists. Report vs list within 0.3 to 8 DPS (Mutilate 954.4 vs 962.3, SFD 994.5 vs 1002.1, Subtlety 1020.1 vs 1028.0), no sim/rogue or sim/core commit since the lists' sims. Rogue part done; Lone Wolf and Shadow still open.
- proposed fix: re-run the eight lists (tools/rotopt/bis_phase0.sh) on current master, then regenerate their requests.
- 2026-12-06: Enhancement re-ranked (list 1060.9, report 1055.2 at 180 s, set equals the list; phase0_check.py). Open for the four rogue lists, Marksmanship, Lone Wolf and Shadow.
- 2026-12-06 (pass 99, master ba4bd132d): Enhancement 1050.8 vs 1044.0 report; Marksmanship re-ranked (list 1061.9 on sim c4746604 vs report 1045.5, list predates hunter 61e81e82d); Warlock/Warrior/Mage lists sit 7-18 DPS (about 1%) over their reports with no sim change between (Fury 1017 vs 999, Arcane 865.8 vs 851.0, Fire 939 vs 924.4, Affliction 958.8 vs 947.8): noted, not flagged. Rogues, Lone Wolf, Shadow still unrefreshed.
- 2026-12-06 (pass 98, master 6069ef8be): unchanged for the four rogue lists, Marksmanship (1067 vs 1012) and Lone Wolf (1104 vs 995); Shadow 864 vs 900 too. Balance (855 vs 837), Demonology (909 vs 891), Feral (1053 vs 1035) and Fury (1000 vs 979) lists are 2 to 3% above the report; Mage lists (re-ranked 12-06) 1.5% above their requests; under the standing 1% fight difference, noted only.
- needs: orchestrator fix

## Resolved

### gear-20261207-2: enh_report waist stops 1.47 DPS short: Girdle of The Five Thunders over the picked Cord
- severity: low (1.47 DPS, 0.14%; same Five Thunders piece count, so no set bonus is lost)
- affects: enh_report (level60_phase0_report) and the four Enhancement report requests
- found: 2026-12-07, 15b2f29f
- evidence: `python3 tools/audit/gear/phase0_check.py`: "! enh_report waist: open Girdle of The Five Thunders (227018) sits 1.47 above the pick"; list waist pick 227008 (the character's pin), 227018 at 1064.89 vs 1063.42. The list is a RANK_ONLY from the earlier rank-only set (round notes gear_rerank_shaman_1206.md "Five Thunders pins for Enhancement only"), which kept the character's Cord; not explained in the notes.
- proposed fix: swap waist 227008 -> 227018 in the report set, confirm at 20000 iterations, regenerate the four requests.
- needs: orchestrator fix
- resolved: 2026-12-08, b047ebe95 (report list waist is Girdle of The Five Thunders; no flag)

### gear-20261206-4: Enhancement imp-gw request wears the pre-Dec 6 gear set
- severity: low (5 slots, 1043.9 vs 1058.5 for the main build; the talents differ so the gap is not all gear)
- affects: shaman__enhancement-imp-gw
- found: 2026-12-06, master 6069ef8be
- evidence: `python3 tools/audit/gear/phase0_check.py` prints "its equipment is not level60_phase0". Request has neck 15411, hands 20133, waist 227008, legs 227005, ring 19325; the gear set (7b1165f5b, 68e86a240 re-rank, 1067.4) has 22403, 227006, 227018, 252486, 22433. The other three Enhancement requests match.
- 2026-12-06 (pass 99): still open; the Enhancement list moved again (pins, 1050.8) and the imp-gw request still has the older set. Report 1029.2 vs main build 1044.0.
- proposed fix: regenerate the request from the gear set (or note it deliberately differs).
- needs: orchestrator fix
- resolved: 2026-12-07, 15b2f29f. All four Enhancement requests wear level60_phase0_report (imp-gw 1051.2 in the publish); phase0_check.py has no equipment flag.


### gear-20261206-2: Subtlety's request is Undead (Horde) but wears its Night Elf (Alliance) list, with an Alliance-only pick
- severity: medium (one slot; the list's dps 803.7 is also a different race's)
- affects: rogue__subtlety (request, list `level60_phase0_rogue_subtlety`)
- found: 2026-12-06, master fec6eefac
- evidence: e34528f99 switched the request to RaceUndead; the list and gear set are still NightElf Alliance (phase0_check.py lists the list as "NightElf Alliance, 803.73, sim 185c0b6f2"). The gear set holds item 19100 (Stormpike Guard Revered reward) (content check: Alliance only, Stormpike Revered, AV unconfirmed), which a Horde rogue can't get (standards 29). phase0_check.py did not flag it because it reads the list's faction, not the request's race. The request sims 1023.2 at 180s.
- proposed fix: re-run the Subtlety list as Undead Horde (faction.go then swaps 19100), regenerate the request; fold into gear-20261206-1. Teach phase0_check.py to check picks against the request's race.
- needs: orchestrator fix
- resolved: 2026-12-07, master 3d9be5f2b. Subtlety list is now Undead Horde (1027.95, sim 7682bf9f6), no faction flag.

### gear-20261204-1: six items picked or top 5 in a slot were missing from phase0_content.json, so their ranks exited 1
- severity: medium (the ranks that met them stopped; no list moved)
- affects: Ring of Demonic Guile 18314, Magni's Will 12548, Calm Air Band 286597, Wand of Eternal Light 22254, Earthenweave Leggings 254125, Grovekeeper Handguards 273893
- found: 2026-12-04, ring re-rank (f430903bd)
- evidence: bis_phase0.sh fails a run when a pick or a slot's top 5 isn't in the content check (standards 43). Sources: db.json and Wowhead Forever (dataEnv 16, tier 3): Alzzin the Wildshaper (Dire Maul East); quest The Princess's Surprise, factionRestriction 1 (Alliance); Watchman Doomgrip and the Secret Safe (Blackrock Depths); Tailoring recipe 1257488 (Bolt of Runecloth 6, Essence of Earth 2, Rune Thread; pattern source unknown); Calm Air Band has no source (BoE green, ilvl 60); Grovekeeper Handguards' recipe 1292930 needs 3 Malleable Essence of Nature, a raid disenchant.
- resolved: 2026-12-04, 984ba9d81. Added with notes; Earthenweave Leggings in with "unsure, standards 42", Calm Air Band doubtful, Magni's Will Alliance only, Grovekeeper Handguards out. Its set-mates Grovekeeper Trousers 273884 and Legguards 273892 (recipes 1292920 / 1292929, 5 essence each) were doubtful and are now out too.

### gear-20261202-2: the "already owned" pick rule (2026-12-02) isn't in standards.md and phase0_check.py flags its picks
- severity: low
- affects: Enhancement list (Bloodmail Boots 203.8g/DPS over the 30g line; Don Julio's Band, Frostwolf Exalted, infeasible)
- found: 2026-12-02, master 1a6cd9c6e
- evidence: the rule is only in the `bis_phase0.sh` header comment ("user, 2026-12-02", `owned` field in `phase0_content.json`). `grep -in owned orchestration/standards.md` finds nothing. phase0_check.py prints both picks as gold-line and infeasible breaks. Items are within the ruling, and the list's note says "owned Dec 2".
- proposed fix: add the ruling to standards 43, and teach phase0_check.py to skip picks whose content entry has `owned` for the build's class.
- needs: orchestrator fix
- resolved: 2026-12-04, 81efb0692. phase0_check.py skips the infeasible and gold-line flags on a pick whose content entry is `owned` by the list's class (the Enhancement Bloodmail Boots and Don Julio's Band flags are gone). The ruling is in standards 43.

### gear-20261202-1: 4 Enhancement requests wear the pre-Dec 2 gear set
- severity: low (two slots, feet and one ring; size not measured)
- affects: shaman__enhancement-level60, -imp-gw, -mana-tide, -water-shield
- found: 2026-12-02, master 1a6cd9c6e
- evidence: `python3 tools/audit/gear/phase0_check.py` prints "its equipment is not level60_phase0" for all four. The gear set now has Bloodmail Boots 14616 and Don Julio's Band 19325; the requests have 22240 and 275977.
- proposed fix: regenerate the four requests from the new gear set.
- still open at master a80418a23 (pass 91): same 4 requests flagged.
- needs: orchestrator fix
- resolved: 2026-12-04, bd534ba0b (the four Enhancement requests wear the Phase 0 set's Bloodmail Boots and Don Julio's Band); phase0_check.py no longer flags them.

### gear-20261127-1: 29 DPS requests still wear pre-6bd2d60a2 gear, with Armaments of Battle items now marked out
- severity: medium (the report sims gear the lists no longer pick; size not measured, items are trinkets, wrists, rings and heads)
- affects: Balance (4 builds), Feral cat (2), Elemental (2), Enhancement (4), Smite, Affliction/Demonology/Destruction warlock (12), Fury 2H (3)
- found: 2026-11-27, master 34994816e7
- still open at master 5ab589d858 (pass 85): same 29 requests flagged.
- evidence: `python3 tools/audit/gear/phase0_check.py` prints 29 "its equipment is not level60_phase0_<spec>" lines. Commit 6bd2d60a2 (Nov 26) re-ran the lists without the Armaments of Battle rewards (Talisman of Ascendance 22678, Verimonde's Last Resort 22688, Bracers of Subterfuge 22668) and rewrote the gear sets (`grep -c 22678 ui/warlock/gear_sets/level60_phase0_affliction*.json` is 0), but tools/dps_report/req/*.json were not regenerated; the race overrides (Gnome, Human, Tauren, Dwarf, Skyborne) flag the same items as out. Shared run builds sim the old gear. List dps vs shared run is ~1% lower for every spec incl. unchanged ones (fight difference, not flagged).
- proposed fix: regenerate the report requests and race overrides from the new gear sets (regenerate-dps-report).
- needs: orchestrator fix
- resolved: 2026-11-27, 313069ce (branch phase0-regear; requests and race rows regenerated in 48cc3aed and 313069ce). Evidence: `python3 tools/audit/gear/phase0_check.py` now prints no 'equipment is not level60_phase0_*' line and no `_hit` or non-Phase 0 gearSet line for any DPS request or race row (31 findings, all tank/healer builds or the three known DPS close calls). Re-sim at 5000 iterations: Smite 678.9 vs list 687.3, Destruction 866.4 vs list 874.8 (both about 1% low, the known fight difference).
