# Findings: Results and spec strength

Format and rules: `orchestration/audit/PASS.md`. Newest first.

## Open

### results-20261207-3: spell hit cap against the level 63 boss moved from 16% to 17% (6b12ca68), but the Enhancement and Priest lists were ranked before it
- severity: medium (estimate about 5 DPS for Enhancement Level 60 and Imp GW, under 1%; not measured)
- affects: shaman__enhancement-level60, -imp-gw (level60_phase0_report ranked in e371e6c9, 14:00 UTC); priest lists (2ea7e092); any list ranked before 6b12ca68 (18:20 UTC) that stops at 16% spell hit
- found: 2026-12-07, report run 20261207-15b2f29 (f2b608d0)
- evidence: sim/core/spell_result.go SpellChanceToMiss: Forever now returns max(0, miss), so 17% base miss against level 63 needs 17% hit, not 16%. stats.json: Enhancement Level 60 and Imp GW spell hit 16% (was 17% on the old set), so they keep a 1% spell miss (abilities.json: Lightning Bolt 0.1 of 13.1, Earth Shock 0.2 of 21.1). Spell damage (LB, Earth Shock, Flame Shock, Magma, Fire Nova, Shadow Oil) is about 540 of 1063 DPS, so 1% hit is about 5 DPS. Smite shows the effect directly: misses 0.7 -> 0.0 of 69 Smites, 699.0 -> 704.5.
- proposed fix: re-check the hit slots of lists ranked before 6b12ca68 (at least enh_report and the caster lists near 16%) against a 17% cap.
- needs: worker fix

### results-20261207-2: the miss floor Changes line says "targets up to level 62"; the report's boss is level 63 and the change moves it there
- severity: low
- affects: Changes, live update 2026-12-06-tuning-followup
- found: 2026-12-07, f2b608d0
- evidence: tools/dps_report/changes/updates.json line "Spells have no 1% miss floor: enough spell hit removes spell misses on targets up to level 62". The code drops the floor at every level; Smite +5.5 (0.8%) at level 63. Readers will take it as not touching the report.
- proposed fix: "Spells have no 1% miss floor: with enough spell hit (17% against a level 63 boss) spells never miss", keeping the log note.
- needs: orchestrator fix

### results-20261207-1: two Changes lines in the live update both say every gear list was re-ranked
- severity: low
- affects: Changes, live update 2026-12-06-tuning-followup
- found: 2026-12-07, f2b608d0
- evidence: updates.json live update lines 4 ("Level 60 gear lists re-picked for every class ... re-ranked on the new gear picker", kind sim, 99 commits) and 6 ("Every gear list re-ranked on a new pick process ...", kind gear, 19 commits). changes.py check: 0 commits uncovered, so merging loses nothing.
- proposed fix: merge into one kind "gear" line (the Watchers' signets out, plus the open Phase 0 pool) with both commit lists.
- needs: orchestrator fix

### results-20261206-1: seven metas' published.dps still hold the 12-05 numbers; builds.json (caf43ea5b) is current
- severity: low (builds.json matches my 20k seed-1 run within 1.1 on all 68; only the metas lag, so runreq.sh and verify.py flag them OFF)
- affects: tools/dps_report/req/{shaman__enhancement-imp-gw,-level60,-mana-tide,-water-shield,druid__feral-cat,druid__feral-cat-duty-ff,rogue__subtlety}.meta.json
- found: 2026-12-06, master fec6eefac
- evidence: shared run /tmp/audit-work/runs/master vs meta: Enhancement +12.9 to +15.4 (imp-gw 1043.9 vs 1028.5), Feral cat -9.9 / -11.0 (1035.1 vs 1045.0), Subtlety -3.1 (1023.2 vs 1026.3). Same run vs builds.json: Enhancement within 0.2, Feral within 0.3, Subtlety 0.3. Causes: f019dff6e/414bc139 (Enhancement gear and talents), d3a6d1874 (Shadowmeld no longer stealth, Feral), e34528f99 (Subtlety race).
- update 2026-12-06, master 6069ef8be: Enhancement's gear re-rank (68e86a240 set combo, 7b1165f5b rings) moved the four Enhancement requests again: level60 1058.5, mana-tide 948.6, water-shield 994.4 (builds.json 1055.2 / 946.2 / 992.1, +2.3 to +3.3, explained by the gear commits; metas still 12-05/06 numbers, +15 to +18). The commits quote 1069.7 and 1067.4 for Level 60; my 20k seed-1 run of the committed request on the 6069ef8be binary gives 1058.5 (reproduced twice), about -9; probably the search's own settings (fixed 180 s, other seed), not checked. The mage metas were updated with the re-rank (arcane 850.7 vs mine 851.0), but builds.json still holds the old mage numbers (arcane 831.0 vs 851.0, fire 913.1 vs 924.4, frostfire 852.4 vs 865.5, frost 724.2 vs 730.6), so the dashboard lags until the next republish.
- update 2026-12-06, master ba4bd132d: now 58 of 68 metas differ from my 20k seed-1 run by more than 0.3, and builds.json lags on 44 by over 1.2 (max +41.7 Combat Swords). Paired runs, same request, caf43ea5b binary vs ba4bd132d (20k, seed 1): Combat Swords 945.5 -> 986.8 (+41), Subtlety 1023.2 -> 1003.3 (-20), Mutilate 957.4 -> 938.8 (-19), Shadow Priest 900.4 -> 932.2 (+32), Feral 1035.1 -> 1035.1 (0), Demonology 922.5 -> 922.5 (0). So rogues and Shadow Priest move with sim commits (8240672ce client base values for Eviscerate/poisons/Garrote/Rupture, c2e84a42a Dual Wield Specialization 50/100, 8db33fb83 Improved Mind Flay 18/35); warlocks (+30), warriors (+16 to +22), hunter MM (+33), Elemental (+22), Seal Fate/other rogue gear, mage and Enhancement (-11 to -15 vs builds.json) move with the gear re-rank request edits. Feral -10 vs builds.json is the older d3a6d1874 change (the binary from caf43ea5b gives the same 1035.1). Enhancement Level 60 gives 1044.0 against the 1050.8 in ba4bd132d's message (-6.8, same unexplained gap as before). Every move has a commit; none unexplained.
- update 2026-12-07, master 3d9be5f2b: no sim/proto/mksettings change since ba4bd132d (only the gear re-rank requests and a hidden_items.json line). The six rogue metas now carry verify.dps from the re-rank (d3f25134a) and my 20k seed-1 run matches them within 0.2 to 0.8 (Combat Swords 1011.7 vs 1010.9, Seal Fate Swords 1036.2 vs 1035.7, Combat Daggers 950.4 vs 950.1, Seal Fate Daggers 994.5 vs 994.1, Mutilate 954.4 vs 954.0, Subtlety 1020.1 vs 1019.9), but their published.dps and builds.json still hold the old numbers (945.1, 983.4, 899.6, 945.3, 957.0, 1026.3/1022.9), so the dashboard under-reads the rogues by 50 to 66 (Combat Swords +66.6). 55 non-rogue metas still differ from their verify.dps by over 0.3 (same causes as above).
- update 2026-12-07, master d20ea619b: no sim/proto/mksettings change since 3d9be5f2b. Hunter re-rank landed with metas current (BM 1027.5 vs 1027.8, MM 1018.2 vs 1018.1; Survival +0.7 only). Druid Balance requests changed again (59c8c23bd legs): mine 856.8 vs verify.dps 869.0 (-12.2, verify predates the legs change; published 836.8). Still stale in metas: warlocks (+30), Shadow Priest (+31; verify 803-845 is older still), Elemental (+24), Ret/Shock/Sub Holy verify (-6 to -31 under mine), rogues' published.dps. 46 of 68 metas differ from mine by over 0.5 vs verify.dps. Same fix.
- update 2026-12-07, master aae89c250: only a comment in sim/shaman/talents.go changed in sim code (no behaviour change); paladin, Balance (0990776bb Ironfeather legs) and Affliction (54a5eb410 Don Mauricio's Band) requests changed. Shared 20k seed-1 run: Balance now 869.9 vs verify 869.0 (current). Paladins and Affliction are above their verify/commit numbers: Ret Level 60 971.2 vs 953.0 verify (commit 2f41a4da5 quotes 977.1, -5.9 from mine), Shock 927.8 vs 887.6, Sub Holy 939.1 vs 922.3, Affliction 949.3 vs 930.1 verify (commit says 960.3, -11.0 from mine; same search-vs-20k-seed-1 gap seen on Enhancement). Metas for paladin/Affliction/warlock/Balance still lag; 46 of 68 differ from verify.dps by over 0.5. Same fix.
- update 2026-12-07, master 86100bc47: sim changes since aae89c250: 105545876 (Windfury Totem's strike is a special: never glances, no DW miss penalty), 86e2e0f32 (Maelstrom Weapon x Concussion as own factor), ec95bcc0e (no Flurry from item-proc crits). Paired 20k seed 1, same request, aae89c250 vs 86100bc47 binaries: Fury 999.1 -> 1048.0 (+48.8), Arms 992.3 -> 1014.2 (+21.9), Combat Swords 1011.7 -> 1037.6 (+25.8), Enhancement Level 60 1044.0 -> 1050.9 (+6.9). Hunter, priest and paladin requests were re-ranked again (hunter Survival +30, Shadow Priest 949.0 vs verify 845.2, Shock Ret 936.1 vs 887.6). 57 of 68 metas differ from verify.dps by over 0.5. All moves have commits. Same fix.
- update 2026-12-07, report run 20261207-15b2f29 (f2b608d0): the republish brought builds.json current, but the metas were not refreshed: 61 of 68 published.dps differ from builds.json by over 0.3 (Combat Swords 945.1 vs 1037.1, Fury 977.7 vs 1048.1, Shadow 900.5 vs 949.9). Same fix, metas only.
- proposed fix: republish the report (one pass of pipeline.sh over all 68), then set the metas from the new run; refresh ref/results/req_summary.txt.
- needs: orchestrator fix

### results-20261205-2: Subtlety's rank 3 leans on two unverified Forever readings: Death Mark's cap x1.5 on the whole cap, and the Dec 7 Hemorrhage lines
- severity: medium (estimated 6% of Subtlety's DPS and its place in the ranking; not measured, since the multiplier has no switch)
- affects: rogue__subtlety (Death Mark is 19.0% of its damage, Hemorrhage 18.7%); other rogue builds far less
- found: 2026-12-05, master 001cdfc3c
- evidence: summ.py on the shared run: Death Mark's payout (spell 1325758) 184,635 hits a 20k run, 9.2 a fight at avg 3,820 = 195 DPS; Hemorrhage 16511 is 192 DPS. sim/rogue/class_tuning_1207.go:23-25 applies the post's "+50%" to the whole tooltip cap (base + per point + attack power) x crit because the post names no part; notes.md lists it under Need to Verify. If the 9 payouts all sit at the cap, x1.0 is about -65 DPS (Subtlety about 960, rank 5 behind Fury 2H, estimate). Paired 20k seed 1, current binary, same request: old APL + old poisons 985.3, new APL 1025.4, poison swap +0.7 -> the new Garrote-from-Vanish/Shadowmeld line is worth +40; the other +190 over the published 795 is sim code that was already on master (Dec 4/7 rogue lines in aab9b8573, Death Mark cap, Hemorrhage 145/210% and x1.40, Garrote/Rupture x1.18). No double count found: Death Mark never stores its own payout (death_mark.go:85), Hemorrhage's x1.40 and the x1.18 base multiply once (garrote.go:62, rupture.go:54), 2 Vanish + 2 Shadowmeld a fight match the 10 s/2 min cooldowns.
- proposed fix: check the Death Mark cap against a Forever log or Blizzard's wording when one exists; until then publish Subtlety with the assumption row (spec_assumptions) so the dashboard says its rank depends on it.
- needs: user ruling

## Resolved

### results-20261205-3: Enhancement "Imp GW" is bit-identical to "Level 60" (1037.76 both, same 20k histogram)
- severity: low
- affects: shaman__enhancement-imp-gw vs shaman__enhancement-level60
- found: 2026-12-05, master 001cdfc3c
- evidence: after 12c6d44ac the two talent strings differ only in Improved Ghost Wolf 2 / Improved Stormstrike 0 against 0 / 1 and a Tidal Focus point; the sim gives the same result to the last digit (summary.tsv, and 3,000-iteration runs of 14th-talent variants all 1037.35). Improved Stormstrike's regen is worth nothing now that Maelstrom Weapon feeds the bolts, so the Imp GW row is a duplicate.
- proposed fix: drop the Imp GW row from the report, or give it a reason to differ (hit-1 gear is what the presets comments describe).
- needs: orchestrator fix
- resolved: 2026-12-06, 414bc139 and f019dff6 (published caf43ea5): Imp GW takes Spirit Weapons and its own talent string, Level 60 drops the over-cap Tidal Focus point; Imp GW 1043.9, Level 60 1055.2.

### results-20261205-1: 45 metas' published.dps still hold the 12-03 re-sim; builds.json (fb177b9) is current
- severity: low (builds.json matches my 20k seed-1 run within 1.2 on all 68; only the metas lag, so runreq.sh and verify.py flag them OFF)
- affects: tools/dps_report/req/*.meta.json (45 of 68), mainly warrior arms (+38 to +48), Ret/Ret Shock/Sub Holy (+6 to +32), rogues (+6 to +10), Enhancement, Survival, Affliction
- found: 2026-12-05, master fb177b9
- evidence: shared run /tmp/audit-work/runs/master vs meta: 56 of 68 moved >0.5, max +47.5 (arms_dragonkin 965.4 -> 1012.9). Same run vs ui/dps_report/data/builds.json: 15 of 68 over 0.5, max 1.14 (fury_2h-duty-sunder), all noise at 20k. Causes are in the commits: e3c3c5e45 Destiny on Arms/Ret (+37 Arms per its message), 984ba9d81/9855e5fac mechanics fixes, bd534ba0b Enhancement gear (+6).
- proposed fix: set the metas' published.dps and source from builds.json; refresh ref/results/req_summary.txt.
- needs: orchestrator fix
- resolved: 2026-12-05, 662010109 and 001cdfc3c (metas set from the report; all 68 metas within 1.1 of the shared 20k seed-1 run)

### results-20261203-1: four Enhancement requests still wear the old rings and boots; the Phase 0 rerank (0c398ab38) is not in them (+6.1 DPS on regen)
- severity: low (0.65%; published numbers are the committed requests' own, so the report is consistent, just not on the new picks)
- affects: shaman__enhancement-{level60,imp-gw,mana-tide,water-shield}
- found: 2026-12-03, master a80418a23c
- evidence: regen.py drift: items[9] (feet) committed 22240 vs mksettings 14616, items[10] (ring) committed 275977 vs 19325, on all four. 0c398ab38 (2026-12-02, "Don Julio's Band and Bloodmail Boots are picks now (972.8 DPS)") changed the gear set, the report re-sim 4f9d0c887 ran on the old requests. Paired 20k seed 1: level60 request 946.6, regen request 952.7 (+6.1); imp-gw 940.4 vs 946.5 (+6.1). The regen run is at the drift script's own duration, so the size is approximate.
- proposed fix: regenerate the four Enhancement requests from the new gear set at the next report re-sim.
- needs: orchestrator fix
- 2026-12-04 (report regenerated, master 6107065cd1): the full re-sim (all 68 builds) published the Dec 1 hotfix and daily-PR moves, and its numbers match the audit loop's shared 20k run of a707cf97a within 1.1 DPS on all 46 builds that run moved; the four Enhancement requests still wear their old rings and boots (Enhancement moved only +0.2 to +0.6), so this stays open.
- resolved: 2026-12-04, bd534ba0b (requests regenerated from the gear set). Shared run on master 39e4bce88, 20k seed 1: enhancement-level60 947.5 -> 953.2 against the last shared run (+5.7; -imp-gw +5.9, -mana-tide +5.5, -water-shield +5.8), in line with the +6.1 measured. The published numbers wait for the parent's re-sim.

### results-20261202-1: 61 of 68 published DPS lag master after the Dec 1-2 fixes (Arms -7.5%, hunters -4 to -6%, Balance +5 to +10%)
- severity: low (no sim error; every move traced to a commit, the report just needs the re-sim)
- affects: warrior arms/fury, all hunters, druid balance/feral, rogues, paladins, warlock, enhancement, shadow priest
- found: 2026-12-02, master 1a6cd9c6e
- evidence: shared run (68, 20k, seed 1) vs published; paired 20k seed 1 on binaries before/after each commit, same request: 4ded70d27 (Warblade of Caer Darrow's frost hit no longer rolls Weaponmaster/Unbridled Wrath) Arms 1011.1 -> 942.8 (message says ~65); fix-fix-hunter merge (01cf2cc92 ranged haste counted once, 0ad046879 hawk) Lone Wolf 1134 -> 1079.5, MM 1081.8 -> 1042.6; 98574786e (one elixir per stat, Ferocity Agility) a further -7.6 Arms, -16 Lone Wolf, -14 MM, -10 Fury, -9 Mutilate, -14 Feral, -6.7 Ret; fix-fix-melee-items e59cadba3 (SoC rolls Windfury Totem) Ret +28, and the warrior/rogue branch (746cead3f Shank rolls WF, 325ca0a56 Deadly Poison) Mutilate +40; f53ec9230 (Decimation at any health, EV-0232) Demonology 866.9 -> 888.0, be5ece4a3 Blood Fury +3.4; c52117249 (Windfury Weapon no longer rolls the totem) Enhancement -19.6 (-2%); 8d1932fb5 Balance rework on the new presets 641.3 -> 780.4; Shadow -16.6 is 9c69e1c64 (pass 116). Final binary reproduces the shared run on all spot-checked builds.
- proposed fix: full report re-sim and republish, then refresh metas and ref/results/req_summary.txt.
- needs: orchestrator fix
- resolved: 2026-12-03, 4f9d0c887 (report re-simmed, all 68 builds; shared run vs published within 1.1, 22 of 68 over 0.5, all noise at 20k)

### results-20261104-1: five rogue metas' published.dps lag the hotfix re-sim (up to 17.3 DPS)
- severity: low (builds.json, from e9185b1aa, matches my 20k seed-1 run on all five; only the metas lag)
- affects: tools/dps_report/req/rogue__{seal-fate-daggers,seal-fate-swords,mutilate,combat-swords,combat-daggers}.meta.json; runreq.sh and verify.py flag them OFF
- found: 2026-11-04, master 6b480b060
- evidence: shared run vs meta: seal-fate-daggers 903.4 vs 920.7, seal-fate-swords 940.4 vs 957.0, mutilate 858.4 vs 866.1, combat-swords 958.6 vs 963.5, combat-daggers 949.9 vs 946.6. The moves come from 316a600ac (hotfix 113483: Mutilate 44/63/88, Shank, Venom, tree); rogue__subtlety's meta was set (881.7 vs 881.3), the other five were not.
- proposed fix: set the five metas' published.dps and source from builds.json.
- needs: orchestrator fix
- resolved: 2026-11-27, f4c45c3f9 (rogue metas within 0.5 of builds.json and the 20k run; Subtlety 786.5 vs 787.3)

### results-20261104-2: 33 metas / builds.json lag the phase 5 hit-trade regears (feral +26, Ret +11, Fury builds.json -16 to -25)
- severity: low (no sim error; the requests moved, the published numbers have not been re-simmed yet)
- affects: druid feral-cat (+2), paladin level_60 (+3), mage arcane, rogue (6), shaman (6), warlock destruction_fire (3), warrior arms/fury (builds.json only)
- found: 2026-11-04, master 0facd9428
- evidence: shared run (68 builds, 20k, seed 1) vs meta published.dps: feral-cat 1164.9 vs 1139.0 and duty-ff 1160.1 vs 1134.1 (74cc2b8e3 regear, hit-4); paladin level_60 1103.2 vs 1092.1, duty-crusader +11.8, duty-wisdom +10.7 (3f4d44d4a, Ret twist regear onto hit-3); mage arcane +7.6 (74cc2b8e3); shaman elemental/enh +6.5 to +7.4 (87922bb77 hotfix 113380 LB/CL/shock, 3e4796fe7 regear); rogues -12 to +7.9 (31c10b61c, aa4551a04 regear onto hit steps, on top of results-20261104-1); warlock destruction_fire +0.8 to +1.1 (c8a7b4ac3, talents 242, the meta note says +1.1 at 180 s, matches). Warrior: metas match the run (cd3f44cf2, <=1.6), builds.json is 6.6 to 25 higher than the run (arms, fury, fury_2h families), waiting on the republish. Shock Ret duties are within 0.3. Drift report equals the reference; no new drift.
- update 2026-11-05, master a079415316: builds.json now matches the shared run on all 68 (<=1.3, noise; warrior and feral caught up, feral-cat 1168.8 vs run 1169.5). The metas still lag in the same places: feral-cat +30.5 / duty-ff +30.2 (1139.0, 1134.1 vs 1169.5, 1164.3), paladin level_60 +11.1 / crusader +11.8 / wisdom +10.7, rogue seal-fate-swords -12.0 / daggers -11.6, combat-daggers +7.9, subtlety +3.9, mutilate -2.5, mage arcane +7.6, shaman six +6.5 to +7.4 and enh-imp-gw +1.4, warrior <=1.6, warlock destruction_fire +0.8 to +1.1. 28 of 68 metas off by more than 0.5. Only the metas are left.
- update 2026-11-08, master 9ba00c2dc: the four Enhancement builds now also lag in builds.json (run vs builds.json -18.3 to -19.3; metas -11.7 to -17.6; 1.0 to 1.5%). Cause: 9ba00c2dc (Windfury Totem and Flametongue Totem replace each other, presets drop the raid Flametongue Totem), stated in its message as not re-simmed. Paired 20k seed 1: the pre-commit request on this binary gives the same DPS as the new one (level60 1146.67, imp-gw 1132.22, identical), so the whole move is the sim rule, not the request edit. Other 64 builds within 1.5 of builds.json. Needs the Enhancement re-sim plus the rotation audit's Flametongue Weapon trial.
- update 2026-11-11, master 707ae92cc: the shared run (68 builds) vs metas, after the Nov 5-11 merges, explains every move beyond the Windfury rule. Paired 20k seed 1 (binary before/after each commit, same request): (a) 032692409 natural flasks (Stamina 60 -> 30, zone bonus 5 -> 2, client 70862): the 28 natural-flask presets drop, feral-cat 1169.5 -> 1151.5, Beast Mastery 1195.6 -> 1174.6, Arms 1088.3 -> 1069.0, Fury 1137.1 -> 1092.5 (Precision flask, -3.9%), Subtlety 885.6 -> 866.4; (b) Warlock hotfix 113766 (546d0dcaa, 99c8ce2b1) Affliction 1022.7 -> 1077.1 (+5.3%), then f20d5938a (no dot tick after the aura ran out) -> 1070.8, so Affliction ends +3.5% over its meta (1034.1), duty runs +3.1 to +3.4%; Destruction (Fire) +0.1%; (c) hunter mana costs (30e67a529), the druid Idol of Ferocity (333643570) and the Arcane Concentration split (5bfae1163) do not move their builds (feral, hunters, Arcane and Fire mage identical on binaries 27d0d59d6 through f20d5938a); the Arcane (-6.6) and Fire (-4.3) gaps to builds.json predate 27d0d59d6 and are noise-level for a republish. So 45 of 68 metas are off by more than 0.5 and builds.json 43 of 68 by more than 1.5, all waiting on the full re-sim the brief (1516752ac) calls for; the sim is not wrong in any of them. Shaman metas are now current. Frost mage, Balance, Ret Shock, Shadow, Smite, Elemental, Frostfire: unchanged against builds.json.
- update 2026-11-18, master 2f7e255af: builds.json 68 of 68 within 1.5 of the shared run; hunter, warrior and Subtlety metas now match. Metas off by more than 0.5: 24 of 68 (Affliction +31.9 to +36.7, Lone Wolf -22.4, rogues -10.5 to -20.1, Fire mage -4.9, rest <= 1.2).
- update 2026-11-18, master a6677362f: builds.json 68 of 68 within 1.5 of the shared run (0db5b9397 GCD-haste re-sim, 392503f55 full regeneration; the run is the unchanged-DPS check: the haste GCD floor and parallel/report-switch refactors move nothing beyond that re-sim). Metas off by more than 0.5: 45 of 68 (was 24): warlock 13 (Affliction +38 to +43, rest +0.8 to +6.6), rogue 5 (-1.2 to -20.1), hunter 4 (Lone Wolf -22.4), paladin 8 (-0.8 to -4.0), druid 4 (+3.9 to +5.0), shaman 4, mage 2, warrior 5 (<=0.8). Only the metas lag.
- update 2026-11-22, master 8b5137c6d6: builds.json matches the shared run on 68 of 68 (all within 1.5, 0 off). Metas still lag: 49 of 68 off by more than 0.5 (Affliction +38 to +43, Lone Wolf -22.4, rogues -6 to -15, Shock Ret +6 to +7, Destruction +6, rest <= 5). Drift report: only the known feral sapper line.
- update 2026-11-22, master 7a6d1beb9d: builds.json (30314ad60) matches the shared run on 57 of 68 within 1.5; the 11 off are all sim commits since that re-sim, paired 20k seed 1: mage Frost 945.4 -> 834.6 (-110.8, -11.7%) and Frostfire 1064.3 -> 1006.0 (-58.3, -5.5%) from 4192d6e49 (Ice Lance 0.429 -> 0.11, user ruling 2026-11-22, retires the 2026-10-15 ruling; Frostfire's no-Ice-Lance rotation is 993.9, so casting it still pays there, Frost's asm_apls no_ice_lance APL is 681.8, stale and not a rival); nine hunter builds -1.7 to -4.6 from 051a21cd3 (pet keeps summon attack power; its message says BM -5, MM -2.5, Survival -2). Needs the mage and hunter re-sim. Metas off by more than 0.5: 62 of 68. Drift report: only the known feral sapper line.
- update 2026-11-23, master 5518f4873f: 98dc8871e re-simmed the mage builds; builds.json matches the shared run on 68 of 68 (Frost 838.4 vs 838.6, Frostfire 1008.1 vs 1007.3). The mage metas were not refreshed (Frost 944.7, Frostfire 1064.3), so metas off by more than 0.5: 61 of 68. Changes since 7a6d1beb9d in sim/ (Phase 0 armor uses and item effects, no-ranged-weapon swing and wait guards) move no request. Drift: only the known feral sapper line.
- update 2026-11-24, master 566067a394: builds.json lags the shared run on 7 of 68 (the other 61 within 1.5). Paired 20k seed 1 (binary before/after each commit, same request): be773f5eb (Rip and Rake tick attack power shares from Forever logs) feral-cat 1186.2 -> 1171.2 (-15.0, -1.3%), duty-ff 1179.8 -> 1164.9 (-14.9); cd71e78c2 (warrior Flurry, Reckless Swings, Unbridled Wrath) fury -6.2, fury duty-battle-shout -4.5, duty-sunder -5.1 (-0.4 to -0.6%), fury_2h -1.0 to -1.5, arms none; b82ad9a1e (hunter pet summoned with Aspect of the Hawk) hunters +0.7 to +1.4, within noise of builds.json. Needs the feral and fury re-sim; the metas still lag too (62 of 68 off by more than 0.5, mage metas, Affliction +50 to +55). Drift: mksettings and requests unchanged, not re-run.
- update 2026-11-24, master eceb090196: Phase 0 gear reset (step 4 regears of every class, plus racial/regen fixes 7a2311b36, ed1df1d51, 9c08e16a2, e19d2df85, 0352d95dd) moved the requests; the metas were re-verified for most. Shared run (68, 20k, seed 1) vs metas: 16 of 68 within 0.15, 32 off by more than 0.5, all waiting on a meta refresh, none a sim error: Lone Wolf -22.4 (1313.7 -> 1291.3), rogues -15.1 to +4.2 (combat-swords -15.1, seal-fate-swords -14.0, seal-fate-daggers -12.7, combat-daggers -5.9, mutilate +4.2, subtlety +3.2), hunters -1.0 to -4.6, rest <= 1.1. builds.json is still the Phase 1 publication: 53 of 68 (all but 15) sit 1.5 or more above the run (warlock -160 to -210, fury 2H -136 to -141, Balance and Frostfire -130 to -135, feral -131, mage -112 to -132, Elemental -121, Arms -64 to -92, Ret -69 to -100, Smite -85, Enhancement -73 to -80), the Phase 0 gear drop (about 8 to 17%), not a sim change. Needs the full report re-sim and republish; only 15 are within 1.5 (the hunters, rogues, Subtlety and Mutilate, Lone Wolf and a few Arms/Smite-free rows). Drift: only the feral sapper line (results-20261105-1), no new drift. Unread fields: none.
- update 2026-11-25, master 63129ce352: no sim/, proto, mksettings or database change since eceb090196; the 76 changes are Phase 0 step 4 requests, metas and presets (hunters, shadow priest, rogues). Shared run (68, 20k, seed 1) vs metas: 24 of 68 within 0.15, 17 off by 0.5 to 1.1 (none above 1.1; the rogue and hunter metas that lagged -22 to +4 now match, Lone Wolf included). builds.json is still the Phase 1 publication and sits 1.5 or more from the run on 68 of 68 (-64 to -188, the Phase 0 gear drop), waiting on the full report re-sim. Drift: only the known feral sapper line (twice now, in feral-cat and duty-ff; the reference lists it once). Hunter, rogue and priest requests match mksettings.
- update 2026-11-25, master 0404484fb: metas off by more than 0.5: 60 of 68 (was 0 at 5536db4bc, where the metas matched). All explained by paired 20k seed 1 runs (binaries 5536db4bc, f1942793d, 3275a60b1, 0404484fb): f1942793d (Arcane Intellect and Divine Spirit overwrite the elixirs of their stat) cut Enhancement level60 990.6 -> 965.2 (-2.6%, seconds OOM 0.7 -> 2.5), paladin level_60 956.8 -> 941.0, Demonology 894.2 -> 884.8, Marksmanship 1090.4 -> 1082.6, Arcane 844.1 -> 829.4, Shadow 857.5 -> 854.2; world-buff, Zandalar and Armor Shatter commits move none of these requests; b4cab8498 (Rage from hits taken by stance) moves warriors +1.7 to +6.0 (fury 1009.0 -> 1014.9). builds.json is not compared (still the Phase 1 publication). Needs the full re-sim and meta refresh.
- update 2026-11-25, master 85691655a: five evidence batches merged (efeb06b95 casters, then 60fde111f hunter, 295206ddf items, b663145ad procs, 2f42f4a44 tank via becbcd30d, then 22d2cf952 six rulings). 64 of 68 moved by more than 1 DPS against 0404484fb (same requests, 20k seed 1). Largest: Beast Mastery +41 to +48 (+4.1 to +5.0%), Survival +26 to +29, Shadow priest +15, Elemental +14 to +15, Marksmanship +11 to +13, rogues -11 to -26 (Mutilate -3.1%), Fury -13, Lone Wolf -13, Enhancement -22 to -28 vs metas. Bisect (binaries efeb06b95, becbcd30d, bc58aefadbb2, 85691655a): casters batch moves none of Mutilate, Fury, BM, Survival, Lone Wolf, Shadow, Elemental; the merge of the hunter/items/procs/tank batches moves BM 1002.9 -> 1054.8, Survival 919.9 -> 949.1, Shadow 854.2 -> 869.2, Elemental 852.4 -> 867.3, Mutilate 821.1 -> 795.3, Fury 1014.9 -> 997.3; 22d2cf952 then BM 1054.8 -> 1044.1, Fury 997.3 -> 1001.8, Lone Wolf 1164.9 -> 1152.0, Affliction Shadow Bolt 800.0 -> 794.2. Moves below 1.5% not individually bisected. Metas and builds.json need the full re-sim.
- proposed fix: set the metas' published.dps and source from builds.json / the run (builds.json already carries the numbers). and source from builds.json / the run (builds.json already carries the numbers).
- needs: orchestrator fix
- update 2026-11-12, master 8306f1d52: builds.json is current (68 of 68 within 1.5 of the shared run). The metas still lag: 45 of 68 published.dps off by more than 0.5 (e.g. fury_2h -118.7, paladin level_60_sub_holy -92.1, level_60 -82.4, Ret Shock -59.3, arms -45.2, Affliction +36.7, Survival -27.1, feral-cat +14.5). The 2b62e304a/bff0169e4 re-sims updated builds.json only, so `runreq.sh` shows OFF for those until the metas are refreshed.

- update 2026-11-13, master 71562a8b0: builds.json (e9a8857e7 republish) matches the shared run on 68 of 68 within 1.5. Metas still lag: 45 of 68 off by more than 0.5 (fury_2h -119, paladin sub_holy -97, level_60 -88, Ret Shock -66, arms -45, Affliction +37). The paladin moves (-6 to -9%) come from f1c07e13a (Judgement is a ranged attack, Nov 11 hotfix), re-simmed in full by e9a8857e7; fury/arms/rogue from the Windfury Totem main-hand rule (2a0208136).
- update 2026-11-13, master 97da1cca5: f6b04b9e7 re-simmed the paladin metas (nine paladin metas now match the run); builds.json still 68 of 68 within 1.5 of the shared run. Metas off by more than 0.5: 39 of 68 (was 45), max 119 (fury_2h families, fury, arms, Affliction +37, Survival -26). Drift report: only the known feral sapper line (results-20261105-1).
- update 2026-11-13, master 3a86d4a6b: the four Enhancement builds now lag builds.json by +22.3 to +23.8 (+2.3%; level60 1030.6 -> 1054.4, imp-gw 1016.2 -> 1038.6, mana-tide 930.0 -> 952.3, water-shield 976.3 -> 999.0); the other 64 are within 1.5. Paired 20k seed 1 on the level60 request: binaries cad23ae1a and 71023c697 give 1030.6, c7a99fa49 (Windfury Weapon's attacks roll Windfury Totem under Forever) and 3a86d4a6b give 1054.4, so the whole +23.8 is that commit; Frightskull, Flametongue rank 6 and the oil IDs move nothing in these requests. Needs the Enhancement re-sim (brief ada1d1e71). Metas off by more than 0.5: 43 of 68.
- update 2026-11-14, master 1bf5feb4b: 760d4c1e5 re-simmed Enhancement; builds.json and the four Enhancement metas now match the shared run (builds.json 68 of 68 within 1.5). Metas off by more than 0.5: 41 of 68 (was 43), all in the known families (warrior up to -119, Affliction +37, hunters -10 to -26, feral +14, rogues, Ret Shock crusader -63). Drift: only the known feral sapper line.
- update 2026-11-15, master 70ea588bb: builds.json matches the shared run on 68 of 68 within 1.5 (8c75031e2 Feral re-sim). Metas off by more than 0.5: 41 of 68, same families; feral-cat metas +16.8 behind (1139.0 vs 1155.8) after the Ferocious Bite refund (0cc2c3c8b). Drift: only the known feral sapper line.
- update 2026-11-15, master cfc7f9382: 2694dc2ed re-simmed 30 builds and builds.json matches the shared run on 68 of 68 within 1.5. Metas off by more than 0.5: 28 of 68 (was 41): Affliction +31.9 to +36.7, hunters -9 to -22 (lone-wolf, marksmanship, BM), rogue combat/seal-fate -10 to -20, mage fire -4.9. Drift: only the known feral sapper line.
- update 2026-11-16, master f30078da1: builds.json matches the shared run on 68 of 68 within 1.5; metas off by more than 0.5: 28 of 68, same families. Only isDefault flipped on warrior fury / fury_2h metas (two-hand default ruling), no DPS change.
- update 2026-11-17, master 5f20dfdf4: builds.json now lags the shared run on 20 of 68 (it was 68 of 68), all from sim commits, paired 20k seed 1: b075ae64d (hunter pet white swing takes none of the hunter's crit, wowsims/forever 7e0e0c2e46) BM 1181.7 -> 1114.8, MM 1234.0 -> 1201.0, Survival 1035.1 -> 997.7, then Predator's Edge / Raptor Strike / traps (4a8541e46, eada6763e, 29481dd0e) +15 back to 1012.7; Lone Wolf unchanged; warrior 2ebdc14d6 +3 and ad1d7f469 (hotfix 114097) +6 to +8 (Arms 1069.8 -> 1078.9, Fury 1092.5 -> 1102.3); rogue cf95c3e32 (Death Mark) Subtlety 866.4 -> 872.0. Needs the hunter and warrior re-sim. Drift: only the known feral sapper line.
- resolved: 2026-11-27, f4c45c3f9 (metas and builds.json within 1.5 of the shared run on 68 of 68; 87364fe2a)

### results-20261127-3: the 29-build Changes line ("Presets no longer wear Armaments of Battle rewards") names no DPS moves
- severity: low
- affects: ui/dps_report/data/changes.json (entry 2026-11-27-phase0-cleanup, third line)
- found: 2026-11-27, branch phase0-regear 313069ce
- evidence: the line lists all 29 builds and the three items but no numbers, while the 2026-11-26 lines give DPS per change. Measured builds.json 046d0e4b8 -> 313069ce (20k, 180 s; the run reproduces it within 1.3): Affliction 962.5 -> 945.1 (-17.4, -1.8%), Demonology -6.8, Balance -6.2, Balance Wrath -2.5, Feral -3.5, Fury 2H -2.9, Affliction Shadow Bolt -7.2, Destruction -0.2, Destruction (Fire) +0.5, Smite -0.1, Elemental +1.9, Enhancement +5.9 to +6.3 (Darkmoon Card: Maelstrom). The first line's "1.6 to 5.6" is the charge rule alone, so a reader sees Affliction lose 17 with no explanation. Also the line's list of builds includes Destruction and Destruction (Fire), which did not move.
- proposed fix: add the per-spec moves to the line's note (the list above).
- needs: orchestrator fix
- fixed: 2026-11-27, branch phase0-regear: the Changes line now names the moves (Affliction 962 to 945, Demonology 874 to 867, Balance 802 to 796, Feral and Fury 2H -3, Enhancement 966 to 972, Elemental 856 to 858).

### results-20261127-2: 13 duty metas carry the pre-regear verify block (2026-11-25), up to 15.8 DPS off the request
- severity: low (builds.json is right; verify.py/runreq would flag them)
- affects: tools/dps_report/req/*-duty-*.meta.json of the 29 (druid balance, balance-wrath, feral-cat duty-ff; warlock affliction/demonology/destruction/destruction_fire duty-curse and -recklessness; fury_2h duty-battle-shout and -sunder)
- found: 2026-11-27, branch phase0-regear 313069ce
- evidence: run_reqs at 313069ce, 20k, seed 1 vs meta.verify.dps: affliction-duty-curse 935.6 vs 950.97, -duty-recklessness 929.8 vs 945.57, demonology duty -9.3/-9.5, destruction_fire duty -4.8/-4.6, balance-duty-ff -4.9, feral duty-ff -4.8, fury_2h duty -2.4/-2.9 (verify notes dated 2026-11-25). The 16 non-duty requests were re-verified on 2026-11-27 and match within 1.0 (Balance 0.9, Destruction (Fire) 0.7, Affliction Shadow Bolt 0.7).
- proposed fix: re-run verify.py on the 13 duty requests and write verify and published.
- needs: orchestrator fix
- fixed: 2026-11-27, branch phase0-regear: verify.py re-run on the 13 duty requests (20k, seed 1); each verify now within 0.1 of builds.json, written with published.

### results-20261127-1: The 13 warlock metas keep their pre-fix published DPS after the Talisman of Ascendance re-sim (builds.json is current)
- severity: low (the dashboard is right; the next shared run's compare_runs.py --published will flag all 13 by 1.4 to 5.6)
- affects: tools/dps_report/req/warlock__*.meta.json (13)
- found: 2026-11-27, phase0-cleanup 782ad6089 (branch pass, not master)
- evidence: run_reqs.py at HEAD, 20k, seed 1, 180 s: every Talisman wearer is within 0.7 of builds.json (warlock__affliction-duty-curse 948.15 vs 948.1, demonology 874.56 vs 873.9, destruction-duty-curse 856.14 vs 856.8; the same 180 +/- 20 s spread as the unchanged rows), but meta.published.dps still holds the 2026-11-26 numbers (affliction-duty-curse 953.4, -duty-recklessness 948.24, demonology-duty-recklessness 863.52). bc5f5d61 republished the raw packs and builds.json and left tools/dps_report/req untouched.
- proposed fix: refresh meta.published (dps and source) of the 13 warlock requests from the bc5f5d61 run, as 31d2f59e did for the round.
- needs: orchestrator fix
- update 2026-11-27, master 5ab589d858: builds.json (bc5f5d61c) matches the shared run on 68 of 68 (max 1.45). Metas unchanged: 13 warlock metas still off 1.2 to 5.6 (affliction-duty-recklessness 948.2 vs 942.7, -duty-curse 953.4 vs 948.1, demonology-duty-recklessness 863.5 vs 859.0); the 41 of 68 metas off by more than 0.5 are all within 5.6. Still waiting on the meta refresh.
- update 2026-11-27, phase0-regear 313069ce: scope is now 29 builds, not 13. builds.json (re-simmed in 313069ce, provenance ee28c064, by sim, 20k) matches my 20k seed-1 run on 29 of 29 (max 1.3, Fury 2H duty-sunder 957.0 vs 958.3); the metas' published.dps still hold the 2026-11-26 numbers: 27 of 29 off by more than 0.5 (max 18.4: Affliction 962.5 vs 945.5, -duty-recklessness 948.2 vs 929.8, Demonology -10.0, Balance +5.3, Enhancement x4 -4.8 to -6.0, Fury 2H -2.4). Affliction, Demonology and Destruction (Fire) 'published.source' still names 2026-11-26. Needs meta refresh for all 29.
- fixed: 2026-11-27, branch phase0-regear: meta.published of all 29 re-simmed builds (warlocks included) set from builds.json (the 2026-11-27 main run).

### results-20261126-1: Survival and the four Enhancement requests carry Goblin Land Mine that mksettings does not write (drift, -5 DPS)
- severity: low (no published number is wrong; regenerating by the README loses about 0.5%)
- affects: hunter__survival (3), shaman__enhancement (4) (tools/dps_report/req/, mksettings spec_hunter_sv, spec_enh.go)
- found: 2026-11-26, master bfbee78fc
- evidence: regen.py: `consumes.fillerExplosive: committed=ExplosiveGoblinLandMine regen=<absent>` on 3 Survival and 4 Enhancement requests (new against the reference; 68380891b and c3884acc6 era edits, requests set by hand). Paired 20k seed 1 (regen JSON vs committed): Survival 945.5 vs 950.4 (-4.9), Enhancement level60 966.5 vs 971.7 (-5.2). Feral-cat regen 1059.3 vs 1060.0 (the sapper line alone now costs 0.7). Sure of the numbers.
- update 2026-11-26, master ab3fff700: unchanged (3 Survival, 4 Enhancement, feral sapper line); no mksettings change since.
- proposed fix: set FillerExplosive: ExplosiveGoblinLandMine in the Survival and Enhancement mksettings specs (as 22d2cf952 did for BM/MM/LW/feral), then refresh ref/results/drift_report.txt.
- needs: orchestrator fix
- resolved: 2026-11-26, master 2af970d74 (mksettings Survival/Enhancement write the Goblin Land Mine; drift report now equals the reference)

### results-20261105-1: mksettings -spec feral lacks the Goblin Sapper Charge the committed feral requests carry (drift, -3.6 DPS)
- severity: low (no published number is wrong; regenerating the request by the README would lose 3.6 DPS)
- affects: druid__feral-cat, druid__feral-cat-duty-ff (tools/rotopt/mksettings/spec_feral.go)
- found: 2026-11-05, master a079415316
- evidence: drift report vs reference differs only here: `.consumes.sapperExplosive: committed=SapperGoblinSapper regen=<absent>`. The meta note says the sapper was added by hand on 2026-11-04 (+3.1 at 180 s). Paired 20k seed 1: committed 1169.5 (shared run), regen 1165.9 (`/tmp/audit-work/results/drift/druid__feral-cat.regen.json`). spec_enh.go:43 and spec_ret.go:44 set the sapper; spec_feral.go does not. Sure of the numbers.
- update 2026-11-25, master 85691655a: still drifting (feral-cat and duty-ff), now together with the Land Mine line in results-20261125-1.
- proposed fix: set SapperExplosive: SapperGoblinSapper in spec_feral.go (and refresh ref/results/drift_report.txt).
- needs: orchestrator fix
- resolved: 2026-11-26, master 2af970d74 (spec_feral.go writes the Goblin Sapper Charge and Land Mine; drift report now equals the reference)

### results-20261125-1: 32 metas' published.dps lag 78802e6e and 1fed43cb (up to 4.8 DPS)
- severity: low (the report's builds.json agrees with the shared run within its own method's noise; only the metas lag)
- affects: 32 DPS metas (warlocks, Feral, Fury and Arms, Smite, Arcane, paladins, Enhancement and others)
- found: 2026-11-25, phase0-step4-publish 01cc70b80
- evidence: shared run (run_reqs.py, 20k, seed 1, CLI 01cc70b80) against the metas: 15 exact (0.15 or less), 21 within 0.5, 32 over 0.5 (`compare_runs.py --published`, /tmp/audit-work/cmp_pub.txt): Affliction 965.7 -> 960.9, Feral 1054.8 -> 1057.2, Fury 1007.1 -> 1005.6, Arms 1014.8 -> 1016.0. The metas' source is the class workers' verify.py runs of 2026-11-24, before 78802e6e (live trinket lines) and 1fed43cb (Auto Time To Next). Against builds.json the shared run is within 1.3 for every build.
- proposed fix: after the trinket-line fix (rotations-20261125-1) and its re-sim, write each meta's published.dps from a 20k seed-1 run of its request, source naming the run.
- resolved: 2026-11-25, phase0-step4-publish 226ada86b: 49 metas written from 20k seed-1 runs of their requests after the trinket-line fix (67fe28cf0), source naming the run.

### results-20261112-1: 19 builds (warriors 10, rogues 6, Survival 3) in builds.json lag a0b4d3be9 (Windfury Totem on main hand abilities), +18.7 to +171.6
- severity: high (Arms +171.6 = +19.7%, Fury 2H +106.7; moves the ranking)
- affects: warrior arms/fury/fury_2h families, rogue (6), hunter survival (3); paladin, other hunters, casters, shaman unchanged
- found: 2026-11-12, master a0b4d3be9
- evidence: shared 20k seed-1 run (/tmp/audit-work/runs/master/summary.tsv) vs ui/dps_report/data/builds.json: exactly these 19 differ by more than 1.5 (arms 871.2 -> 1042.8, arms_dragonkin 930.6 -> 1100.2, fury 998.9 -> 1051.3, fury_2h 925.6 -> 1032.4, survival 916.9 -> 987.2, combat-swords 899.7 -> 946.1, seal-fate-swords 895.8 -> 939.2, subtlety 839.7 -> 863.1); the other 49 are within 1.5. The commit message says it moves 19 report builds and does not re-sim them; builds.json was published at 71994fca6/f414e76bf under the white-swing-only rule. Sure of the numbers.
- proposed fix: re-sim and republish the 19 builds (builds.json, metas, Changes tab). The metas lag too (45 of 68 off by more than 0.5; the 26 others are the old results-20261104-2 items).
- needs: orchestrator fix
- resolved: 2026-11-12, 2b62e304a and bff0169e4 (builds.json re-simmed; all 68 now within 1.5 of the run at 8306f1d52, 0 differ). The metas were not updated by the republish (see results-20261104-2).

### results-20261109-1: Windfury Totem white-swing-only rule (0ce9dbf40) cuts every raid-WF melee build 1.5% to 18.4%; 41 metas and builds.json stale
- severity: high (moves DPS by far more than 1%, and shifts specs in the ranking: Arms 1088 to 888, Fury 2H 1151 to 961, Survival 1041 to 945, Ret 1103 to 1010)
- affects: warrior (all 10 arms/fury families), hunter survival (3), paladin (9), rogue (6), shaman enh unchanged; mage, elemental, warlock, feral are not from this commit
- found: 2026-11-09, master 66a243cf8
- evidence: paired 20k seed 1, binary 9ba00c2dc vs 66a243cf8, same request: warrior__arms 1088.4 -> 888.0, hunter__survival 1040.6 -> 945.4, paladin__level_60 1103.2 -> 1009.7, rogue__combat-swords 964.3 -> 917.1, shaman__enhancement-level60 1146.7 -> 1146.7 (identical), mage__arcane identical. Only sim commit that touches it is 0ce9dbf40 (buffs.go:2166, procMask ProcMaskMeleeMH -> ProcMaskMeleeMHAuto under Forever; user ruling 2026-11-08, "for now", from 882 totem procs in live logs with none matching ~2,770 Stormstrikes). Full list: /tmp/audit-work/runs/vs_published.txt (41 of 68 moved >0.5). The commit was not re-simmed. Sure of the numbers. Not sure the rule is right for non-Stormstrike specials: the commit's own comment says Heroic Strike (on-next-swing) is unchecked, and Mortal Strike/Slam/Raptor Strike/Sinister Strike are inferred from Stormstrike alone, which is a large share of the 200 DPS Arms loses.
- update 2026-11-11, master 707ae92cc: the shared 20k seed-1 run still shows the rule's full size, and the Enhancement re-sim (f8a37c8e8) has not changed the question: shaman metas now match the run (4 Enhancement builds 1016.1 to 1030.6, Elementals within 0.1). Warrior arms 1088.3 -> 871.8, fury 1137.1 -> 998.5, fury_2h 1150.8 -> 926.4, hunter survival 1041.2 -> 917.1 (of which -28 is the flask change below), paladin level_60 1103.2 -> 1009.7. Nothing new on whether the rule holds for non-Stormstrike specials; still needs the log check and the ruling. builds.json is not yet republished for these (v35 numbers).
- proposed fix: (1) re-sim and republish all affected builds (metas + builds.json). (2) Ask the log audit to check a non-Stormstrike special (Mortal Strike or Sinister Strike with the totem up, no white swing within 100 ms) before this stands as a class-wide rule; list Heroic Strike as a separate case. (3) Note the ranking shift in the report.
- needs: user ruling (keep or narrow the rule), then orchestrator fix (re-sim)
- resolved: 2026-11-12, a0b4d3be9 (user go after the log audit of Nov 6-11, 4,737 procs: Windfury Totem rolls on main hand abilities, standards 17; the white-only rule was replaced). Run now matches the log-audit rule; republish tracked in results-20261112-1.

### results-20261102-1: shaman__elemental-level60-mana-tide meta published.dps is 0.4 off (753.2 vs 752.8)
- severity: low (builds.json 752.8 matches my 20k seed-1 run 752.83; only the meta lags)
- affects: tools/dps_report/req/shaman__elemental-level60-mana-tide.meta.json; runreq.sh and verify.py flag it OFF
- found: 2026-11-02, master 796495d6f
- evidence: shared run /tmp/audit-work/runs/master/summary.tsv: 752.83 vs meta 753.2; the other 72 metas are within 0.15. Likely the meta was set before the last mana-tide re-search; sure of the numbers, not of the cause.
- proposed fix: set the meta's published.dps to 752.8 and its source from builds.json.
- update 2026-11-03, master f5c99ad018: the shaman worker left all six shaman metas at the 2026-11-02 values on purpose ("meta.published is left for the report run", round_70753/shaman.md:172). Run 970.1, 952.7, 1149.8, 1159.2, 1055.1, 1111.3 match the worker's finals; the metas still say 768.5, 753.2, 879.3, 883.5, 795.8, 834.8. Supersedes the 0.4 gap above; expect it to clear with the regeneration.
- update 2026-11-04, master f331f0cff: unchanged. Shared run (68 builds, 20k, seed 1) matches builds.json on all 68 within 0.15; only the six shaman metas still carry the 2026-11-02 values (+199 to +277 DPS gap in meta vs run).
- update 2026-11-04, master fb584eafa: unchanged for the shaman metas. The warrior Fury follow-up (7b4dc5d97) set its six metas to the run (all within 0.15); builds.json still has the pre-follow-up warrior numbers (fury_2h 1169.9 vs run 1173.3, fury_2h-duty-bs 1165.4 vs 1168.8, fury_2h-duty-sunder 1132.6 vs 1134.6), waiting on the republish.
- needs: orchestrator fix
- resolved: 2026-11-04, 6b480b060 (shaman metas now match the run; builds.json caught up with the Fury follow-up)

### results-20261103-2: hunter notes-only shares (Arcane Shot 0.15, Serpent Sting 5% a tick) and the hotfix shot tables are not gated under Forever
- severity: low (no report number affected; only a non-Forever hunter sim would see them)
- affects: hunter (all builds, only when Env is not Forever)
- found: 2026-11-03, master f5c99ad018
- evidence: sim/hunter/arcane_shot.go:19 `arcaneShotRAPCoefficient = 0.15` and sim/hunter/serpent_sting.go:22,77 `serpentStingRAPPerTick = 0.05` are plain constants; the dot tick even has an `if sim.IsForever()` right after (line 78), so the file does have Forever/Classic branches. The druid (sim/druid/tuning_70753.go, Forever-gated), rogue poisons (poisons.go:167,247 `TernaryFloat64(IsForever...)`) and paladin notes-only values are gated as standards 37 asks. orchestration/round_70753/hunter.md:126 says the hunter files are Forever-only (Aimed Shot's 166 was already ungated), so this may be accepted; sure of the code, not of the intent.
- proposed fix: either gate the two shares (and say so in hunter.md) or record in hunter.md that sim/hunter is Forever-only by design and drop the Classic branches.
- needs: worker fix
- resolved: 2026-11-03, 13c34f2: both shares gated under `Env.IsForever()` (outside Forever Classic's 0), and the hotfix shot tables too (Classic's Arcane Shot, Serpent Sting and Aimed Shot ranks; Sniper Shot, not in Classic, the client's 160 / 225 / 295); hunter.md says so. No Forever number moves.

### results-20261101-1: 62 of 77 metas' published.dps are stale after the 2026-11-01 re-sims (38fb06ea9, 11de3318a)
- severity: low (no published number is wrong: builds.json matches my 20k seed-1 run on all 77 within 0.1)
- affects: tools/dps_report/req/*.meta.json (74); runreq.sh and verify.py report them as OFF published by 0.5 to 8.9 DPS
- found: 2026-11-01, master dd053d24c
- evidence: 38fb06ea9 re-simmed 32 builds into builds.json but the metas still carry earlier values (druid__balance meta 851.2, builds.json and run 846.6; warlock__destruction_fire 986.4 vs 977.7; hunter__lone-wolf 1094.3 vs 1087.4). Same pattern as results-20261030-1 (resolved).
- update, 2026-11-02, master 5a6e9c6a6: now 62 of 77 off by more than 0.15 (the 15 paladin metas were set from the hotfix re-search, so they match my run, but builds.json still has the old paladin numbers). The 9 pet hunters' metas still carry the pre-11de3318a values (BM 1131.8 vs builds.json and run 1045.4).
- proposed fix: set each meta's published.dps and source from builds.json, per tools/dps_report/README.md "update meta.published".
- needs: orchestrator fix
- resolved: 2026-11-02, 3fd9b46d2 (metas set from the 2026-11-02 report; all 73 metas, builds.json and my 20k seed-1 run agree within 0.15)

### results-20261025-1: mksettings and the committed requests disagree on consumes (potion, flask, filler explosive)
- severity: medium (Ret Shock -13.7 DPS = -1.6% if regenerated; others under 2.5)
- affects: paladin__level_60_shock* (defaultPotion MajorManaPotion vs DragonfirePotion), shaman__elemental-level60-mana-tide (vs CausticSmogPotion), all rogues (flask FlaskOfNaturalAccuracy vs FlaskOfNaturalPrecision on combat-daggers; fillerExplosive ExplosiveGoblinLandMine absent in requests), priest__smite and feral duty-ff (fillerExplosive)
- found: 2026-10-25, master 54878fa3d
- evidence: `python3 tools/audit/results/regen.py` vs `ref/results/drift_report.txt` (previous reference). Paired 20k seed 1, regen JSON vs committed: Ret Shock 855.3 vs 869.0; Elemental mana-tide 759.9 vs 762.1; Smite filler explosive part of an already-standing 4-field drift; rogue combat-daggers 768.7 vs 770.3, combat-swords 762.0 vs 764.0, mutilate 718.7 vs 718.9, seal-fate-swords 728.8 vs 728.9. Published numbers are unaffected (all 64 requests within 0.15 of published).
- proposed fix: make mksettings defaults match the standards 26 consumes the requests carry (or regenerate the requests); the Ret/Ele potion and rogue flask are the ones that move DPS.
- needs: orchestrator fix
- resolved: 2026-10-31 (user approved the fix): the potion and flask lines were regen.py's spec mapping, not mksettings (it ran every paladin as `ret` and every Combat rogue as `rogue_combat`; mksettings has `ret_shock` with the Major Mana Potion and `rogue_combat_daggers` with Natural Accuracy). regen.py now takes a variant's spec from its base build, then `-spec` from the meta's notes, then the id. The real drift is gone: mksettings has `rogue_combat_swords` and `rogue_combat_daggers` without the Goblin Land Mine, `rogue_assassination` without it, `ele_mana_tide` with the Major Mana Potion, and `shadow_holy` and `smite` with their own consumes, so a regenerated request equals the committed one. Left by design: the feral Faerie Fire duty preset drops the base's EZ-Thro Dark Bomb, a duty edit its notes record, like every duty preset's debuff toggles. ref/results/drift_report.txt is regenerated. No request changed, so no published number moves.

### results-20261030-1: 46 of 77 metas' published.dps are stale after the 2026-10-30 re-sim (cd1f6b2d0, fb1485888)
- severity: low (no published number is wrong: builds.json matches my 20k seed-1 run on all 77 within 0.15)
- affects: tools/dps_report/req/*.meta.json (46); runreq.sh and verify.py report them as OFF published
- found: 2026-10-30, master fb1485888
- evidence: the re-sim commits update ui/dps_report/data/builds.json but not the metas (warrior__arms meta 905.6, builds.json 994.9, run 994.9; hunter__survival 1028.9 vs 1072.6; mage__fire 1089.0 vs 1061.0). Same pattern as results-20261027-1.
- proposed fix: set each meta's published.dps and source from builds.json, per tools/dps_report/README.md "update meta.published".
- needs: orchestrator fix
- resolved: 2026-10-31: every meta's published.dps and source set from builds.json after the re-sim, in the same commit as the data.

### results-20261027-1: all 58 metas' published.dps are stale after the 2026-10-26 racial-pass re-sim
- severity: low (no DPS number is wrong: builds.json matches my 20k seed-1 run on all 58 within 0.1)
- affects: tools/dps_report/req/*.meta.json (all 58); runreq.sh / verify.py compare against them
- found: 2026-10-27, master 06a898751
- evidence: 4273ee51d re-simmed every build into ui/dps_report/data/builds.json but left `published.dps` in the metas at the 10-25 values (warrior__fury meta 986.6, builds.json 975.2, run 975.19; mage__arcane 982.5 vs 899.1, -8.5%; Ret Shock metas were updated only by 3d9aa585b). Every request is "OFF published" by 0.15 to 83 DPS until they are updated.
- proposed fix: set each meta's `published.dps` (and `source`) from builds.json, as tools/dps_report/README.md "update meta.published" says.
- update 2026-10-28, master 5d27b0015: still open after post 8's re-sim (73e31ec4c, 9857d17e3). 34 of 58 metas differ from builds.json by more than 0.15 (mage__frost 946.6 vs 911.1, warlock__affliction 1035.3 vs 1018.1); my 20k seed-1 run matches builds.json on all 58 within 0.1.
- update 2026-10-28, master 224b8a4e0: still 34 of 58 after the racial-audit deploy.
- needs: orchestrator fix
- resolved: 2026-10-28, every req/*.meta.json published.dps set from the 2026-10-28 full re-sim's builds.json.

### results-20261103-1: rogue__subtlety meta has race "Night Elf" (every other meta uses the enum name, "NightElf")
- severity: low (request and published number are right; the DPS report race table and regen.py are affected)
- affects: tools/dps_report/req/rogue__subtlety.meta.json:8 (rogue Subtlety)
- found: 2026-11-03, master f5c99ad018
- evidence: `python3 tools/audit/results/regen.py` prints `rogue__subtlety MKSETTINGS FAIL: unknown race "Night Elf"` (mksettings takes the proto name). With `-race NightElf` and the meta's other arguments the regenerated request equals the committed one (0 diffs), so no drift. tools/dps_report/build_data.py:402,412 compare `r['race'] == m['race']` (race-sweep rows use "NightElf"), so the Subtlety race table's `isPreset` flag is likely never set for Night Elf; faction falls to Alliance, which is right. Introduced in 25fc79c83.
- proposed fix: set the meta's `race` to `NightElf`.
- needs: orchestrator fix
- resolved: 2026-11-03, 5b766ca2b (meta race NightElf; regen.py now reports 0 diffs for rogue__subtlety)

### results-20261125-1: hunter and feral requests still carry the EZ-Thro Dark Bomb; mksettings now writes Dense Dynamite / Goblin Land Mine (drift, +9 to +11 DPS on hunters)
- severity: medium (about +1% on Beast Mastery, Marksmanship and Lone Wolf; no published number is wrong yet, the requests are just behind the preset)
- affects: hunter beast-mastery (3), marksmanship (3), lone-wolf, druid feral-cat (2) (tools/dps_report/req/, tools/rotopt/mksettings/spec_hunter.go:133, spec_feral.go:30)
- found: 2026-11-25, master 85691655a
- evidence: 22d2cf952 (EV-0088: the Dark Bomb is a stun and does nothing to a stun-immune raid boss) changed mksettings and the UI presets, not the requests. regen.py: `fillerExplosive: committed=ExplosiveEZThroDarkBomb regen=ExplosiveDenseDynamite` on all 7 ranged hunter requests, `regen=ExplosiveGoblinLandMine` on both feral requests. Paired 20k seed 1 (regen JSON vs committed request, same binary): Beast Mastery 1044.1 -> 1053.7 (+9.6), Marksmanship 1095.8 -> 1105.1 (+9.3), Lone Wolf 1152.0 -> 1163.5 (+11.5); feral-cat 1053.6 -> 1057.4 (+3.8, net of the known sapper drift below, which costs 3.6). Sure of the numbers; Survival is unchanged (949.1).
- proposed fix: regenerate the hunter and feral requests (or set fillerExplosive by hand) and re-sim the report; refresh ref/results/drift_report.txt after.
- needs: orchestrator fix
- resolved: 2026-11-26, bfbee78fc (hunter requests regenerated in 68380891b, feral in 35a2e9dca; the drift report no longer shows the Dark Bomb on either)
