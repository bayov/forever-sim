# Findings: tank_gear

## Open

### tank_gear-20261207-2: Warden lists were ranked before the Dec 7 proc fixes; the bench now scores Max threat and Balanced about 3% under their list scores
- severity: medium (picks not re-checked; Warden's place unaffected)
- affects: Warden Max threat, Balanced (Max survival within noise)
- found: 2026-12-07, master f2b608d0
- evidence: lists made on sim 5db49264 (phase0_check.py). Published (run 20261207-15b2f29, ui/dps_report/data/tank_builds.json): Max threat 3309 ±6 against list 3400.3 and pre-fix baseline 3405.8 ±3.6 (ref/tank_fairness/summary.tsv, same gear); Balanced 2226 ±11 against 2310.5 / 2316.8; TPS 1787 -> 1743 and 1600 -> 1550. Every other tank row is within 0.6% of its list score. Only sim change in between is 1566de8a (no spell miss floor, item strikes return no Judgement of Wisdom mana, Crusader timing); all three Warden sets wield Iceblade Hacker (13952, chance-on-hit strike), the likely cause, not isolated.
- proposed fix: re-score the Warden lists on current master (weapon and trinket slots first) and refresh their list scores.
- needs: worker fix

### tank_gear-20261206-4: Warden Balanced and Max threat wear Horde-only items but have no Alliance set, so Alliance races sim in them
- severity: medium (the Warden race table for Alliance races; effect not measured)
- affects: Warden Balanced (Defiler's Chain Pauldrons 20158 Horde, Outrider's Chain Leggings 22673) and Max threat (22673); ui/warden_shaman/gear_sets has `_alliance` only for Max survival
- found: 2026-12-06, master ba4bd132d
- evidence: tools/dps_report/bench_races.py docstring: without the `_alliance` file the race wears the request's own gear. Max survival's Alliance copy swaps 20158 -> 20055, 22673 -> 22748 (Sentinel's), 20154 -> 20050, 17909 -> 17904, 19587 -> 11765, so the same swaps apply to the other two. 22673 has no faction tag in phase0_content.json (Warsong Outriders is Horde; Max survival's copy treats it so); 19587 (Forest Stalker's, Max survival's Alliance copy replaces it) likewise untagged, unsure of its faction.
- proposed fix: add `_alliance` sets for Balanced and Max threat (once the skipped-item finding is fixed); tag 22673/22676 Horde in phase0_content.json.
- needs: worker fix
- 2026-12-07 (pass 31): still open; item pool now tags 22673 Horde; Balanced also wears 20158, Max survival has its copy, Balanced and Max threat have none.
- 2026-12-07 (master f2b608d0): Max threat now wears no faction-tagged item (that half is moot). Balanced now also wears Defiler's Chain Greaves 20154 (Horde, req and set since 69abf5b5) besides 20158; still no `_alliance` set.

### tank_gear-20261126-4: phase0_check.py flags tank rows on noise: its --noise is 1.0 in DPS, the tank score's bench error is 5 to 20
- severity: low (audit tool; 21 of the 26 flags this pass are tank rows, every one re-tested as noise in the spec notes)
- affects: tools/audit/gear/phase0_check.py on rows with a bench
- found: 2026-11-26, phase0-tankheal 3e9748641
- evidence: flags such as paladin Max survival waist Brigam Girdle +48.4, bear Max survival trinket Adaptive Combat Assistant +51.1, Warden Max survival feet Flame Walkers +17.9 are all bench-tested in phase0_tankheal_*.md (within 2 stderr). The screen lists rank at 1,000 iterations.
- 2026-12-04 (hotfix follow-up, master 39e4bce88): 27 tank-row flags remain after the ring re-rank, the same kinds (Warden Max survival rings, wrists, feet; paladin Max survival waist and neck; bear Max survival trinket and idol). Still open.
- proposed fix: for bench rows, default the noise to 1% of the row's scoreRef (tank) or 0.5 points (healer), or read a per-row noise from the list.
- needs: orchestrator fix
- update 2026-11-26, f9fa79917: 14e44660e made the bench noise 0.5% of scoreRef (tank); 27 tank-row flags remain, e.g. paladin Max survival waist Brigam Girdle +48.4, Warden Max survival wrist Pyremail +44.7, all bench-tested in the spec notes. Noise still too tight for max survival (stderr 14 to 20).

## Resolved

### tank_gear-20261207-1: Bear Max threat and Max survival wear one-faction items with no other-faction set, so the race table sims the other faction in them
- severity: medium (bear race table; at Max survival it decides the race, see tank_fairness-20261207-1)
- affects: Feral bear Max threat (Protector's Band 19514, Alliance), Max survival (Darkspear Pauldrons 272105, Horde)
- found: 2026-12-07, master f2b608d0 (publish run 20261207-15b2f29)
- evidence: tags from tools/rotopt/phase0_content.json against the gear sets; ui/feral_tank_druid/gear_sets has only `level60_phase0_druid_bear_balanced_horde.gear.json`. bench_races.py: no other-faction file means the race wears the request's gear, so Tauren/Windshaper sim Max threat with an Alliance ring and Night Elf/High Order sim Max survival with Horde shoulders.
- proposed fix: add `level60_phase0_druid_bear_max_threat_horde.gear.json` and `..._max_survival_alliance.gear.json` (best legal swap per slot), re-run the bear race sims.
- needs: worker fix
- resolved: 2026-12-08, a557c7f2ec (other-faction sets added; Max survival's Alliance copy puts Highlander's Leather Shoulders 20059, availability 'doubtful' in the pool, on the shoulders)

### tank_gear-20261206-3: Warden Balanced, Max threat and Max survival wear Outrider's Chain Leggings (skipped for now by the user), Max threat also Black Dragonscale Helm
- severity: medium (three Warden lists carry picks the user skipped; swap effect not measured, estimate only)
- affects: Warden Balanced, Max threat, Max survival (legs 22673), Warden Max threat (head 252605); gear sets and requests
- found: 2026-12-06, master ba4bd132d
- evidence: `python3 tools/audit/gear/phase0_check.py | grep shaman_warden` prints "Outrider's Chain Leggings (22673) is skipped for now by the user (ranked, never picked)" for all three and the same for 252605 on Max threat; tools/rotopt/phase0_content.json:1111 and :1325 carry avail "skipped" (user, 2026-12-06). The sets (ui/warden_shaman/gear_sets/level60_phase0_shaman_warden_*.gear.json) and the requests wear them (checked by script).
- proposed fix: re-rank legs (and Max threat's head) with the skipped items out, then regenerate lists, sets, requests and Alliance copies.
- needs: worker fix
- resolved: 2026-12-07, aae89c250: standards 43 (2026-12-07) honours no user skip, ruling retired

### tank_gear-20261206-2: Every tank list and set wears the Watchers' Tracker's and Watcher's Signets, which the pool now excludes (user, 2026-12-06: no Watchers rings yet)
- severity: medium (two ring slots on all 13 tank lists; swap effect not measured, estimate only)
- affects: tank presets except bear (bear fixed at d20ea619b, pass 30): paladin (4 incl. Alliance copy), Warden (4 incl. Alliance copy), warrior (3 + Alliance copy), their gear sets and tankbench requests
- found: 2026-12-06, master 6069ef8be
- evidence: `grep` of ids 275975 and 275980 in ui/*/gear_sets/level60_phase0_{druid_bear,paladin_protection,shaman_warden,warrior_protection}_*.gear.json hits every set; `phase0_check.py` prints "excluded from the pool: Not in Phase 0 (user, 2026-12-06): no Watchers rings yet" for them on each tank row. Check output: /tmp/audit-work/tank_gear/c.txt. Same cause as the healer_gear finding.
- 2026-12-07 (pass 30, d20ea619b): the four bear sets and the three bear requests no longer wear 275975 or 275980; paladin, Warden and warrior still do or are unchecked this pass.
- proposed fix: re-run the tank Phase 0 searches (bis_phase0.sh) with the rings out, then regenerate lists, sets, requests and the other-faction copies.
- needs: worker fix
- resolved: 2026-12-07, aae89c250: no tank set or request wears 275975 or 275980 any more

### tank_gear-20261206-1: Paladin Balanced wears Max threat's gear since 1756f280c, but its published Phase 0 list (and score 3295.98) is the old one
- severity: medium (the Balanced list, its score and the public bis.json describe gear the preset no longer wears; the worn set is +82 on the bench)
- affects: Protection paladin Balanced (ui/protection_paladin/bis/level60_phase0_paladin_protection_balanced.bis.json, phase0_specs.json row, gear set and request)
- found: 2026-12-06, master d7ac19d259
- evidence: `python3 tools/audit/gear/phase0_check.py`: gear set differs from the list picks (only in set 12632, 22403, 279263, 280045; only in list 19426, 226990, 226991, 272415) and lacks the list enchants 1503, 1508, 1887, 1891. The set now equals Max threat's set exactly and the request equals the set (checked by script). docs/tank_paladin.md:270 says "The Balanced gear list was searched under the old score; a Phase 0 re-search at w = 1 may find better." Gear set was copied by hand, not by bis_phase0.sh.
- proposed fix: re-run the Balanced Phase 0 search at w = 1 on the new request (Righteous Fury 80% threat, Seal of Righteousness) and regenerate its list, set and request; or record Max threat's list as Balanced's.
- 2026-12-06: Balanced now holds Seal of Fury on every boss (f370c4102, user ruling; published caf43ea5: Balanced score 4,475.0 +-10.5 against Max threat's 4,490.5 +-12.0 on the same gear, within noise). A re-search should run at Seal of Fury. phase0_check.py still flags the set against the old list.
- needs: worker fix
- resolved: 2026-12-07, aae89c250: Balanced re-searched, set no longer equals Max threat and phase0_check shows no set/list flag

### tank_gear-20261204-1: Blackhand's Breadth vs Chained Essence of Eranikus on the tank sets (hotfix follow-up step 6)
- severity: low (no change: every tank set that wears either already wears Chained Essence, and it wins everywhere)
- affects: bear Balanced / Max threat / Max survival (and the Horde Balanced copy), paladin Balanced / Max threat / Max survival (and its Alliance copy), warrior Balanced / Max threat (and its Alliance copy), Warden Balanced / Max threat
- found: 2026-12-04, master 39e4bce88
- evidence: each tankbench request as is (Chained Essence 10455) and with Blackhand's Breadth 13965 in its place, rotopt -eval -tank <preset> on the six scored bosses (the list's score), the same seeds both ways (script /tmp scratch, tank_trink.sh): paladin Balanced 3281.7 -> 3250.4 (-31.3), Max survival 1661.2 -> 1607.2 (-54.0), Max threat 4051.9 -> 4018.0 (-33.9); bear Balanced 4072.0 -> 3922.4 (-149.6), Max survival 2045.1 -> 1791.0 (-254.1), Max threat 5659.3 -> 5574.4 (-84.9); Warden Balanced 2152.3 -> 2117.9 (-34.4), Max threat 3401.9 -> 3359.5 (-42.4); warrior Balanced 3660.4 -> 3459.8 (-200.6), Max threat 4818.9 -> 4619.7 (-199.2). Errors 2.4 to 15 per run, unpaired. The two sets that wear neither (warrior and Warden Max survival) aren't affected; Chained Essence in place of either Warden Max survival use trinket reads -289.3 -> -281.2 / -281.7 (+8, inside its 10 to 12 error), so it stays.
- resolved: 2026-12-04, no change needed: Chained Essence stays on every tank set.

### tank_gear-20261126-1: The warrior's Phase 0 lists don't sim to their list score on the bench (5 to 11% high), so the search ranked warrior gear on a different score than the one published
- severity: medium (the warrior's three presets; the bench is 238 / 244 / 140 below the list, standards 43 asks for "within noise")
- affects: Protection warrior, all three presets (ui/tank_warrior/bis/level60_phase0_warrior_protection_*.bis.json against tools/tankbench/req/warrior_protection_*.json); Warden Balanced to a lesser degree
- found: 2026-11-26, phase0-tankheal 3e9748641
- evidence: tankbench, 3,000 iterations, six scored bosses, own column, seed 1 / 2 (`tools/audit/tank_fairness/bench.sh`): warrior Balanced 3061.5 / 3055.3 against the list's 3299.37; Max threat 4454.7 / 4455.8 against 4699.65; Max survival 1090.8 / 1067.2 against 1218.67 (errors about 5 to 15). The other tanks match: bear 3694.2 / 5607.3 / 1081.8 against 3686.0 / 5606.7 / 1047.9, paladin 2958.7 / 3917.0 / 793.2 against 2965.3 / 3912.6 / 800.2, Warden Max threat and Max survival within error. Warden Balanced is 2029.3 / 2019.7 against 1962.8 (+3%, the other way). The warrior notes (phase0_tankheal_warrior_protection.md, Scores) record the gap but not its cause.
- proposed fix: find what rotopt -tank (bis_phase0.sh, tools/tankscore) does differently from tankbench on the warrior request (APL, Stoneform line on an Undead, rage options, consumes or race read from the list) and fix it, then re-run the three warrior searches. Until then the warrior picks are ranked on a score the report doesn't publish.
- needs: worker fix

- resolved: 2026-11-26, master f9fa79917 (tankbench 3,000 seed 1 on the current requests: warrior Balanced 3359.0 +/- 9.6 against list 3360.5, Max threat 4721.7 against 4725.7, Max survival 1222.0 against 1218.7; the lists were re-ranked and the gap is gone)

### tank_gear-20261126-2: Warrior Max threat picks Frozen Steel Vambraces, which the content check says the server calls invalid
- severity: low (the next pick, Bracers of Heroism, is 3.9 below on the list, within noise)
- affects: Protection warrior Max threat and its Alliance row (ui/tank_warrior/gear_sets/level60_phase0_warrior_protection_max_threat{,_alliance}.gear.json, wrist 19112)
- found: 2026-11-26, phase0-tankheal 3e9748641
- evidence: tools/rotopt/phase0_content.json "19112": avail doubtful, note "Not in Forever's client data (the server calls it invalid)". Standards 42 keeps "out" for what we know is not in the game; an item the server rejects is that, not an unsure source. The list's next feasible wrist is Bracers of Heroism 226863 (4695.79 against 4699.65).
- proposed fix: mark 19112 "out" in phase0_content.json, re-rank the warrior Max threat wrist (RANK_ONLY) and rewrite its gear sets and request. No DPS gear set wears it.
- needs: worker fix

- resolved: 2026-11-26, f9fa79917 (19112 tagged out, Max threat wrist now Bracers of Heroism 226863 on the set, its Alliance row and the request)

### tank_gear-20261126-3: Tank and healer lists carry stale price annotations: Warden picks tagged "infeasible", notes in "g per DPS"
- severity: low (display only: the gear sets wear the items)
- affects: Warden shaman lists: Totem of Rage (ranged, all three presets and the Max survival Alliance row), Windreaver Greaves (Balanced feet); "g per DPS" notes on 15 of 20 tank and healer lists (Warden Max threat 9, warrior Max threat 5, Warden Max survival Alliance 5, paladin_holy 2, priest_holy 2, ...)
- found: 2026-11-26, phase0-tankheal 3e9748641
- evidence: ui/warden_shaman/bis/level60_phase0_shaman_warden_*.bis.json carry avail "infeasible" and notes "269g per DPS" on picks. The current content check gives Totem of Rage (22395) goldPerDps only for enh, and Windreaver Greaves (13967) shaman_warden_balanced 7.1 (line 237.2 a point), so bis_phase0.sh's annotation step would tag neither. The public list shows a worn pick as infeasible. The "per DPS" notes are older than the score-unit annotation and than the last price run: paladin_holy's Amalgam's Band says "929g per DPS" while the content check now has paladin_holy 126.3 a point.
- proposed fix: after the final price run, re-run the annotation step of bis_phase0.sh on every tank and healer list (tank_fairness-20261126-2 asks for Totem of Rage's Warden price).
- needs: worker fix

- resolved: 2026-11-26, 266e5357f (notes now "per point of score", no worn pick tagged infeasible on any Warden list)

### tank_gear-20261112-1: Warrior (all presets) and Warden (Max threat, Balanced) still wear Greater Stamina boots; Greater Agility (1887) scores higher
- severity: low (+3 to +10 on scores of 1,100 to 3,200, under 0.4%)
- affects: Protection warrior Max threat / Balanced / Max survival; Warden shaman Max threat / Balanced (paladin and bear already wear 1887 and 929 loses there)
- found: 2026-11-12, master 55cd92b09
- evidence: paired `abtest` (tools/audit/tank_rotations/abtest, built `-tags=with_db`), 10,000 iterations, six-boss scoring mean at the preset's weight, boots 929 -> 1887 on the request (tools/tankbench/req/*.json, item 990610 / 999210), seed 1 / seed 2: warrior Max threat +5.6 +/- 1.0 / +3.0 +/- 1.2, Balanced +4.5 +/- 1.8 / +3.6 +/- 1.9, Max survival +4.1 +/- 3.7 / +6.8 +/- 3.9; Warden Max threat +5.4 +/- 1.1 / +5.0 +/- 1.2, Balanced +9.0 +/- 2.1 / +10.0 +/- 2.1. Warden Max survival keeps 929 (-8.8 +/- 10.3 at 3,000). 1887 is live for boots in db.json and is the paladin/bear pick. docs/tank_warrior.md has no boots A/B (only "the boots keep it", line 370); docs/tank_shaman.md's boots A/B (line 259) was against vendor kits only, in tank round 3, before the Nov 10 changes.
- proposed fix: boots 1887 on the warrior (all three requests and gear sets) and the Warden Max threat and Balanced sets; record in the class docs.
- fixed: 2026-11-12. Boots 1887 on the warrior's three requests and two gear sets, and on the Warden's Max threat and Balanced requests and sets (Balanced now has its own UI set, `phase1_synthetic_tank_armor_trinket_balanced.gear.json`, since Max survival keeps 929); recorded in docs/tank_warrior.md and docs/tank_shaman.md.

### tank_gear-20261112-2: Warrior Max threat (and probably Balanced) wrists: Superior Strength (1885) beats Superior Deflection (1248665)
- severity: low
- affects: Protection warrior Max threat, Balanced
- found: 2026-11-12, master 55cd92b09
- evidence: same method, 1248665 -> 1885 on wrist 990606-line item: Max threat +8.4 +/- 1.6 / +11.8 +/- 1.7 (10,000, seeds 1/2); Balanced +8.2 +/- 2.6 / +2.2 +/- 2.9 (10,000), +13.0 +/- 4.5 at 3,000; Max survival -20.5 +/- 9.6 (3,000), keeps 1248665. docs/tank_warrior.md says Superior Deflection stays at every weight (round 3, 2026-11-04) and records no Strength A/B for the warrior; the bear wears 1885 at Max threat for the same reason.
- proposed fix: Max threat wrist 1885; Balanced marginal (mean +5.2, about 2 sigma), re-run at more seeds before switching.
- fixed: 2026-11-12. Wrist 1885 on the warrior's Max threat and Balanced requests and on the shared `level60_phase1_synthetic.gear.json` (Max survival keeps 1248665). Balanced re-run at 10,000 on seeds 3, 4, 5: +3.6 / +5.3 / +6.7 (+/- 3.0 to 3.2), all five seeds positive, mean +5.2 (about 4 sigma pooled), so it switched too.

### tank_gear-20261112-3: Warden Max threat: cloak Agility (1219587) and wrist Superior Deflection (1248665) now beat Superior Defense / Superior Stamina; Balanced cloak too
- severity: low
- affects: Warden shaman Max threat, Balanced
- found: 2026-11-12, master 55cd92b09
- evidence: after the Nov 12 retune (new Max threat talents, Titans at Balanced), paired 10,000, seeds 1/2: Max threat cloak 1889 -> 1219587 +3.9 +/- 1.0 / +3.3 +/- 1.1; Balanced cloak +4.2 +/- 1.8 / +4.2 +/- 2.0 (3,000 screen -10.1 +/- 8.9 at Max survival, keeps 1889). Max threat wrist 1886 -> 1248665 +4.4 +/- 1.5 / +5.8 +/- 1.5 (docs/tank_shaman.md line ~200: 1886 kept at -2.1 +/- 6.7 on the old build). Max survival unchanged (wrist/cloak/shield all keep). Shield 1886 still beats 863 at all three (-4.9 / -10.4 / -32.8).
- proposed fix: Max threat: cloak 1219587, wrist 1248665; Balanced: cloak 1219587. Combined effect not simmed (gains probably add, about +8 to +10 at Max threat).
- fixed: 2026-11-12. Warden Max threat cloak 1219587 and wrist 1248665, Balanced cloak 1219587, in the requests and UI sets; Max survival unchanged.

### tank_gear-20261104-8: DPS Report names enchants by effect id alone, so shared ids show another slot's enchant
- severity: low
- affects: DPS Report gear tables: Tanking (all wrists with 1886, paladin and Warden shields with 929 in the current data) and the DPS mode (4 Hands rows)
- found: 2026-11-04, master dc303b0
- evidence: tools/dps_report/build_data.py:62 builds `enchant_names = {e['effectId']: e['name'] ...}`, so the last db.json entry for an effect id wins; tools/dps_report/build_data.py:516 and tools/dps_report/tankheal.py:351 look names up by id only. db.json has 1886 as Bracer Superior Stamina and Shield Greater Stamina, 929 as Bracer and Boots Greater Stamina, 1887 as Gloves and Boots Greater Agility. ui/dps_report/data/tank_gear.json: 9 Wrist rows read "Enchant Shield - Greater Stamina", 6 Off hand rows "Enchant Boots - Greater Stamina"; data/gear.json: 4 Hands rows "Enchant Boots - Greater Agility". Labels only; the sims use the right stats. After the round-3 regen the paladin Max threat boots (1887) and the Warden Max threat wrist and every shield 1886 still hit it.
- proposed fix: pick the name by (effectId, slot): among the db.json enchants with that effect id, take the one whose type (or enchantType for shields and 2H) matches the item's slot, as the UI's lookupItemSpec does (ui/core/proto_utils/database.ts).
- needs: orchestrator fix
- fixed: 2026-11-04, 9883bd54f. build_data.py's enchant_for / enchant_name pick the db.json enchant by effect id and the slot's item type (a shield enchant on a weapon slot only for a shield); the gear rows (build_data.py, tankheal.py) and the enchant tooltips (tooltips.py, now one per enchant record) use it. After the regen no Wrist, Hands or Feet row names another slot's enchant.

### tank_gear-20261104-7: Cloak enchant differs across tanks with no A/B: three wear Agility +5 where the Warden wears Superior Defense
- severity: low
- affects: Protection warrior, Protection paladin, Feral bear (Warden for comparison)
- found: 2026-11-04, master b38ff16
- evidence: the warrior, paladin and bear backs (990604, 990704, 990804) take 1219587 Enchant Cloak - Agility (+5 Agility, 5 weighted at 1b/36 prices); the Warden's (999204) takes 1889 Superior Defense (+70 armor, 7 weighted at 36's 0.1 a point of bonus armor). Both are outside the raids. None of docs/tank_{warrior,paladin,druid,shaman}.md records the comparison. For the bear, armor from enchants may also take Dire Bear Form's multiplier, which would favour 1889 further; Agility's dodge, crit and threat may favour 1219587 at Max threat. Not simmed; the difference is about 2 weighted points, under 0.3% of a set (estimate). Confidence about 60% that one of the three would switch at Max survival.
- proposed fix: A/B 1889 against 1219587 on the back for each of the three at each preset's weight; keep the winner and record it in the class doc.
- needs: worker fix
- fixed (Warden part): 2026-11-04, 6a9dea8 (docs 6c73945). Agility +5 (1219587) against Superior Defense (1889) on the Warden's back: +1.8 ± 3.0 / -1.8 ± 4.5 / -7.2 ± 15.3 on the final builds (seeds 1 and 2 alike); 1889 stays at all three.
- bear part: fixed: 2026-11-04, ad93b95. Superior Defense 1889 against Agility 1219587 on the back: -4.6 ± 1.1 / -9.3 ± 3.0 / -1.8 ± 8.8 at Max threat / Balanced / Max survival (seed 2: -6.9 ± 1.2 / -10.8 ± 3.5 / +5.2 ± 9.6), so Agility stays at every weight; recorded in docs/tank_druid.md, Gear.
- fixed (paladin): 2026-11-04, b07bdf476: Superior Defense 1889 against Agility 1219587 at 1/3, 1, 3 (seed 1 / 2): -3.1 / -4.7, -2.1 / +0.2, -0.2 / +8.6; on the final wrist and shield -4.3 / -6.2 / -14.8. Agility stays; recorded in docs/tank_paladin.md (85db121aa).
- fixed (warrior part): 2026-11-04, a624264: paired 10k at each weight, 1889 minus 1219587: Max threat -6.3 / -6.0 ± 1.0 (seeds 1/2), Balanced -5.6 / +0.5 / -3.4 / -5.1 ± 1.7 (seeds 1-4), Max survival -10.1 / +1.2 / +0.1 / -1.3 ± 4.4 (mean -2.5 ± 2.2). Agility stays; recorded in docs/tank_warrior.md (Round 3 gear A/Bs). Paladin and bear parts are their workers'.
- resolved: 2026-11-04 (pass 3), dc303b0. All four backs A/B'd and recorded (warrior a624264, paladin b07bdf476, bear ad93b95, Warden 6a9dea8): Agility 1219587 stays on the warrior, paladin and bear, Superior Defense 1889 on the Warden, as every gear set and tankbench request shows.

### tank_gear-20261104-3: Tank enchants use stale Classic values; shield Greater Stamina and the Deflection bracer enchant are underrated
- severity: low
- affects: all four tank sets (shield: warrior, paladin, Warden; wrist: all four)
- found: 2026-11-04, master f62bfc74b
- evidence:
  - Shield: the sets use enchant 929 (Greater Stamina +7). The vendor formula 16217 (skill 265) gives +9 per forever_wowhead_recipes.json and client spell 20017. That is enchant 1886, the id the wrists already use. tools/database/enchant_overrides.go:221 still reads +7.
  - Wrist: Bracer Deflection (spell 13931) is Defense +7 in the client, but enchant_overrides.go:134 has Defense 3, so the sim can't value it. Superior Deflection (Defense +9, spell 1248665, a vendor formula) would be 13.5 weighted against Superior Stamina's 9, and nobody has evaluated it. Its formula-to-spell mapping is unverified, and Forever's currency-3402 Deflection formulas (249539, 249505) may not be Phase 1.
  - Chest Major Health is Major Stamina +10 in the client, which doesn't change the Greater Stats pick.
- proposed fix: apply the client stats to the stale enchant_overrides.go entries. Move the shields to 1886 (+2 Stamina). Sim Superior Deflection against Superior Stamina on the wrist for each tank, and keep the winner.
- needs: worker fix
- fixed: 2026-11-04, d10eaea1f (shared values: shield 1886 +9, Bracer Deflection +7, Superior Deflection in the DB) and 5d9a3aa18 (warrior wears Superior Deflection: +4.3 / +6.6 / +25.8 at 1/3, 1, 3). Paladin and Warden sets still put 929 (+7, still right for 929's other spells) on the shield: their workers move them to 1886. No set wore Bracer Deflection.
- reopened: 2026-11-04 (pass 2), master b38ff16. Only the warrior moved. (a) The paladin and Warden shields (990714, 999214) still carry 929 in both the UI gear sets (ui/protection_paladin/gear_sets/level60_phase1_synthetic.gear.json, ui/warden_shaman/gear_sets/phase1_synthetic_tank*.gear.json) and the tankbench requests (paladin_protection_*.json, shaman_warden_*.json). 929 is no longer a shield enchant in the DB (assets/database/db.json has 929 only as Bracer and Boots Greater Stamina; the shield entry is 1886). So the CLI and tankbench give the shield +7 Stamina through EnchantsByEffectID (sim/core/database.go:269, no slot check), the warrior gets +9, and the web UI's lookupItemSpec (ui/core/proto_utils/database.ts:184-190) searches only the off-hand slot's enchants, finds no 929 and loads the paladin and Warden shields with no enchant at all. (b) Superior Deflection (1248665, Defense +9, 13.5 weighted against Superior Stamina's 9) was simmed only for the warrior (+4.3 / +6.6 / +25.8 at 1/3, 1, 3). The paladin, bear and Warden wrists still wear 1886 Superior Stamina with no A/B recorded (no mention in docs/tank_{paladin,druid,shaman}.md). Not simmed here; the warrior's gain suggests a few points at Balanced and more at Max survival.
- proposed fix (pass 2): shields 929 -> 1886 in the paladin and Warden gear sets and requests; A/B 1248665 against 1886 on the wrist for the paladin, bear and Warden at each weight and keep the winner.
- fixed (Warden part): 2026-11-04, 71a107e (shield 999214: 929 -> 1886 in the three requests and both UI sets) and 6a9dea8 (A/Bs, docs/tank_shaman.md 6c73945: shield Lesser Block 863 against 1886 loses -8.6 ± 3.4 / -12.6 ± 4.9 / -40.6 ± 12.7; wrist Superior Deflection 1248665 taken at Balanced and Max survival on pooled gains, e.g. +15.8 ± 4.3 and +26.1 ± 12.2 at 10k, Max threat keeps 1886 at -2.1 ± 6.7; call (h)).
- bear part (a): 2026-11-04, 0b901ff: no shield, so no 929; every bear enchant id is live for its slot (docs/tank_druid.md, Gear). Part (b), the wrist 1248665 against 1886 A/B, waits for the round-3 score phase.
- fixed (warrior part, round 3): 2026-11-04, a624264: the warrior shield is 1886 in all three requests and both gear sets; wrist re-A/B'd on the new engine, 1886 minus 1248665 at 10k: -4.8 / -3.9 (Max threat), -10.4 / -0.8 / +0.3 / -7.3 (Balanced), -31.6 / -13.0 / -11.5 / -32.7 (Max survival); Superior Deflection stays. Paladin and Warden parts are their workers'.
- fixed (paladin): 2026-11-04, e37867b (shield 929 -> 1886 in the UI set and requests) and b07bdf476 (A/B at 1/3, 1, 3, paired, seeds 1 and 2: wrist Superior Deflection 1248665 over 1886 +10.5 / +20.8 / +64.2, taken; shield Lesser Block 863 over 1886 +24.6 / +35.3 / +68.8, taken); docs/tank_paladin.md round 3 (85db121aa).
- bear part (b): fixed: 2026-11-04, ad93b95. Wrist A/B at each weight (3,000, seeds 1 and 2; 10,000 on seeds 3 and 4 for the close ones): Superior Deflection 1248665 wins at Balanced (+6.1 ± 2.7 at 10k) and Max survival (+23.9 ± 7.3 at 10k) and is worn there; at Max threat Superior Strength 1885 wins (+15.1 ± 0.3, seed 2), Deflection +5.2 ± 1.9. docs/tank_druid.md, Gear.
- resolved: 2026-11-04 (pass 3), dc303b0. No shield carries 929 in any gear set or request: warrior and Warden 1886, paladin 863 Lesser Block (live shield enchant, +2% block, world-drop formula 11168; beats 1886 for the paladin, loses for the warrior and Warden, all recorded). Wrists A/B'd for all four and worn as the docs say: warrior and paladin 1248665 at every preset; bear 1248665 at Balanced and Max survival, 1885 Superior Strength at Max threat; Warden 1248665 at Balanced and Max survival, 1886 at Max threat. Every enchant id is live for its slot in db.json, so the web UI loads them.

### tank_gear-20261104-1: Protection paladin set's Stamina share 30.2% is outside the row's 32.4 ±1.5
- severity: medium
- affects: Protection paladin (level60_phase1_synthetic)
- found: 2026-11-04, master f62bfc74b
- evidence: `python3 tools/audit/tank_gear/paladin.py`. Linear shares without trinkets: Sta 30.2 against 32.4 (tolerance 1.5), so it is 0.7 points out. The hit raise from 3.2 to 5.9 (50 rating plus Precision 3/3 = 8%, standards 4) was paid partly from ring and main-hand Stamina (tools/database/forever_synthetic_items_paladin_tank.go:22-38). gear_targets.md's hit-adjusted rule and standards 29 take extra hit from the other non-Stamina, non-Spirit stats, not from Stamina. The file comment prints "30.2 (32.4)" without flagging it. Every piece is within 1% linear and 6% norm. Confidence about 85%.
- proposed fix: move about 19 weighted points (6 at minimum) into Stamina from Defense (+0.9 over its hit-adjusted target) and block value (+0.4 over), for example on shoulder (BV 37) and wrist (BV 25). Keep each piece in budget. The TPS or survival effect is probably under 1% (estimated, not simmed).
- needs: worker fix
- fixed: 2026-11-04, e9751cc. Stamina 30.2% -> 32.6% (32.4 ±1.5): head, chest, legs Defense -2, shoulder block value -10, ring and hands Strength -2 / -3, back Agility -2, all into Stamina; every piece within 1% linear and 5% norm (`python3 tools/audit/tank_gear/paladin.py`).
- resolved: 2026-11-04 (pass 2), e9751cc. Recomputed: Stamina 32.6 against 32.4 ±1.5; every piece within 1% linear and 5% norm.

### tank_gear-20261104-2: Protection warrior wears the DPS on-use AP trinket with no recorded A/B against the armor trinket
- severity: medium
- affects: Protection warrior
- found: 2026-11-04, master f62bfc74b
- evidence: ui/tank_warrior/gear_sets/level60_phase1_synthetic.gear.json:14 wears 991018 (+335 AP on use), not the defensive 990617 (1,665 bonus armor). Standards 36 says to take whichever scores higher on the tank objective. The Go comment (forever_synthetic_items_warrior_tank.go:48-51) points to "docs/tank_warrior.md, Gear", but that doc has no such comparison, and orchestration/tank_handoff/warrior has only a trinketAt search. By contrast, the paladin's defensive alternative was simmed lower, and the bear's choice is explained in presets.ts:49-52. Confidence about 75% that no A/B exists anywhere.
- proposed fix: run rotopt -eval on the six tank encounters with 991018 swapped for 990617, keep the winner, and record the result in docs/tank_warrior.md.
- needs: worker fix
- fixed: 2026-11-04, 5d9a3aa18: A/B at each weight: 990617 loses at Max threat (-209) and Balanced (-176), wins at Max survival held for the last 35 s (+19.0 ± 4.8, 10k, all from Broodlord); recorded in docs/tank_warrior.md.
- resolved: 2026-11-04 (pass 2), 5d9a3aa18. The A/B is in docs/tank_warrior.md; Max survival wears 990617 (level60_phase1_synthetic_armor_trinket, tankbench req max_survival), Max threat and Balanced 991018, matching it.

### tank_gear-20261104-4: Feral bear chest is 1.3% under its linear budget and the set's Stamina share 0.2 over tolerance
- severity: low
- affects: Feral bear tank
- found: 2026-11-04, master f62bfc74b
- evidence: `python3 tools/audit/tank_gear/druid.py`.
  - Chest 990805 (forever_synthetic_items_druid_tank.go:~108-111) is linear 71.5 against 72.44 (-1.3%). The header (lines 15-20) compares against a rounded 72 and prints the norm's -1.6% as if it were linear.
  - Set shares: Sta 35.1 against 33.4 ±1.5, Agi 22.5 against 19.7 (+2.8, inside 3). The dropped Int, crit, AP and SP shares (4.8 points) went partly to Stamina.
  - The stat trinket 990814 (23 Def + 1% dodge) is +1.4% linear. No whole Defense and dodge pair fits the band, so I take that as rounding and not a defect.
- proposed fix: chest Stamina 24 to 25, then re-check the norm. Move about 2 to 3 points of Stamina into Defense or Strength.
- needs: worker fix
- fixed: 2026-11-04, bde6912 (chest Stamina 25: linear 72.5 / 72.44; 3 Stamina to Strength: Stamina share 34.8 against 33.4 ±1.5)
- resolved: 2026-11-04 (pass 2), bde6912. Recomputed: chest 72.5 / 72.44 (+0.1%), Stamina 34.8 against 33.4 ±1.5.

### tank_gear-20261104-5: Stale comments in the tank gear files
- severity: low
- affects: Feral bear, Protection warrior (documentation only)
- found: 2026-11-04, master f62bfc74b
- evidence:
  - Bear: the header of forever_synthetic_items_druid_tank.go (lines 35-44) and sim/druid/forever_synthetic_trinkets.go say the bear wears the armor on-use trinket 990815. The preset (gear JSON, presets.ts:49) wears the Strength on-use 998115. 990815 is used only in bear_rules_test.go:893.
  - Warrior: the Go header's numbers are stale. It gives armor 650.1 (should be 649.6), set 760.5 (760.0), Defense 106 (107), crit 6.6% (6.4%) and trinket norm 38.4 (38.3).
- proposed fix: correct the comments to match the code.
- needs: worker fix
- fixed (bear part): 2026-11-04, bde6912 (both comments name 998115 as worn, 990815 as the search's alternative)
- fixed (warrior part): 2026-11-04, 1593a8278. The bear part is the druid worker's.
- resolved: 2026-11-04 (pass 2), bde6912 and 1593a8278. Warrior header now reads armor 649.6, set 760.0, matching the recompute.

### tank_gear-20261104-6: Warden boots take Greater Stamina where Mystic Rugged Armor Kit is worth more
- severity: low
- affects: Warden shaman (both sets)
- found: 2026-11-04, master f62bfc74b
- evidence: phase1_synthetic_tank*.gear.json: the feet (999210) take enchant 929, Stamina +7 (7 weighted). Mystic Rugged Armor Kit (1254966) gives 6 SP and 40 armor, about 9.2 weighted, and Forceful Rugged (1254965) about 9.0. Both are vendor patterns (252941/252942, skill 235). That is about +0.2% of the weighted budget. This is not simmed, and the tank objective may still prefer Stamina.
- proposed fix: sim Mystic Rugged against Greater Stamina on the feet, and keep the winner.
- needs: worker fix
- fixed: 2026-11-04, dd4b82a. Simmed (paired, 3,000): Mystic Rugged +2.7 ± 0.5 / -6.6 ± 2.7 / -26.1 ± 6.7 (Max threat / Balanced / Max survival), Forceful Rugged +1.6 / -7.7 / -27.2; Greater Stamina stays (Max threat shares Balanced's set; call (e) in docs/tank_shaman.md).
- resolved: 2026-11-04 (pass 2), dd4b82a (simmed; Greater Stamina kept, call (e) in docs/tank_shaman.md).
