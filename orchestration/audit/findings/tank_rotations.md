# Findings: tank_rotations

## Open

### tank_rotations-20261209-1: Warrior Max threat's Shield Wall in the last 13 s now loses about 16 to 30 to no Shield Wall
- severity: medium (+0.3% to +0.6% of the preset's scoring mean)
- affects: warrior_protection_max_threat (tools/tankbench/req and ui/tank_warrior/apls/level60_max_threat.apl.json, line 9)
- found: 2026-12-09, master bdc5bc098
- evidence: 5d35304c4 makes Rage from hits taken count every damage taken modifier of ours (ForeverDamageTakenRageModsAll,
  sim/core/rage.go), so Shield Wall's 12 s now cuts the Rage the tank gets. Deleting the line, paired, 3,000 iterations,
  w = 1/3, B minus preset, seed 1 / seed 2: scoring mean +30.3 ± 3.9 / +15.7 ± 3.4. Per boss seed 1 / 2: Golemagg +34 / +33,
  Magmadar +37 / +28, Broodlord +28 / +23, Vaelastrasz +89 / +45 (SafeDPS +204 / +185, healing needed +757 / +773),
  Chromaggus 0 / +2, Onyxia -7 / -37 (SafeDPS +79 / +72); Ragnaros -29 ± 18 / -9 ± 14. Later timing does not help:
  wallAt 8 s -5.0 ± 3.6, 5 s 0.0 ± 3.7 (seed 1). Not checked on the previous master (its abtest needs generated protos), so
  that the rule change caused it is inferred from SafeDPS rising on every boss when the wall goes.
  Repro: `python3 tools/audit/tank_rotations/mk_warrior.py A_max_threat.json B.json del 9`, then
  `abtest -iters 3000 -seed 1 A_max_threat.json B.json tools/encounters/*.json`.
- proposed fix: Shield Wall "never" at Max threat (rotopt warrior_tank.go knob 0), or re-search wallAt/never on current
  master. Balanced (-200.8 ± 12.0 without it) and Max survival (-825.5 ± 21.8) keep theirs.
- needs: worker fix

### tank_rotations-20261208-1: Warden's Lightning Shield refresh needs a mana floor now that item proc hits return no Judgement of Wisdom mana
- severity: high (Balanced +1.4%, Max threat +0.8% of the scoring mean)
- affects: shaman_warden_balanced, shaman_warden_max_threat (tools/tankbench/req and ui/warden_shaman's APLs); not Max survival
- found: 2026-12-08, master a557c7f2e
- evidence: 65cedfe2c (item proc hits pay no Judgement of Wisdom mana, settled from the user's logs) cut the Warden's mana:
  bisected on Chromaggus, Max threat 2620 -> 2296, SafeDPS 1746 -> 1584; with JoW off in the request the commit changes
  nothing (1927 vs 1932), with the chili off it still drops 329, so it is all JoW mana. Line 0 (Lightning Shield 10432
  whenever its orbs are gone, "their threat beats the 370 mana") now starves Earth Shock. Adding `currentManaPercent >= 0.5`
  to its condition, paired, 3,000 iterations, B minus preset on the scoring mean, seed 1 / seed 2: Balanced +30.4 ± 5.4 /
  +31.3 ± 5.6 (Chromaggus +93, Golemagg +36, Magmadar +38, no boss loses past its error; Ragnaros -7 ± 55); Max threat
  +27.2 ± 2.2 / +25.7 ± 2.2 (Chromaggus +109, Ragnaros +50 ± 30); Max survival +5.1 ± 9.1 / -0.2 ± 8.7 (no change).
  Balanced floors 0.3: +22.8 / +22.2, 0.7: +27.6 / +27.6; dropping the line: +29.7 ± 9.0 / +18.0 ± 8.2.
  Repro: `python3 tools/audit/tank_rotations/mk_warden.py balanced lsm5 "pl[0]['action']['condition']['and']['vals'].append({'cmp':{'lhs':{'currentManaPercent':{}},'op':'OpGe','rhs':{'const':{'val':'0.5'}}}})"`,
  then `abtest -iters 3000 -seed 1 A_balanced.json <out> tools/encounters/*.json`.
- proposed fix: add the 50% mana floor to Lightning Shield's line in the Balanced and Max threat APLs and requests, or
  re-run rotopt's Warden search with a Lightning Shield mana knob (0.4 to 0.6) on current master. Also seen at Max threat,
  smaller: Fire Nova's floor 0.4 -> 0.6, +5.6 ± 2.5 / +5.4 ± 2.6 (test it after the shield floor).
- needs: worker fix

### tank_rotations-20261207-1: Bear Max survival's Maul at 40 Rage now loses about 140 to Maul at 10 to 20 on the re-ranked Phase 0 gear
- severity: high (+5% of the preset's scoring mean)
- affects: druid_bear_max_survival (tools/tankbench/req and ui/feral_tank_druid's Max survival APL)
- found: 2026-12-07, master d20ea619b
- evidence: the last priorityList line, Maul (9881) when `currentRage >= 40` (rotopt knob maulRage, tools/rotopt/druid_tank.go:56).
  Paired, 3,000 iterations, w = 3, B minus preset on the scoring mean, seed 1 / seed 2: Maul 10 +136.1 ± 16.8 / +161.2 ± 16.8,
  15 +131.1 / +162.6, 20 +125.4 / +132.6, 25 +112.5 / +113.7, 30 +77.7 / +80.0, 35 +56.0 / +27.3 (1,000 iterations: 50 -112.4).
  Maul 10, seed 1: every boss gains (Broodlord +351, Onyxia +114, Golemagg +116, Vaelastrasz +109, Magmadar +91, Chromaggus +35,
  Ragnaros +42 ± 91), from SafeDPS (+25 to +67) with healing needed flat or lower. On the pre-re-rank gear (3d9be5f2's request)
  Maul 10 was -218.5 ± 21.4, so the equipment-only re-rank (b7c5bcd2d, 4ad2f939d) moved the optimum. Balanced and Max threat
  (Maul 20) gain nothing from 10 or 30 (-5.0 ± 4.7, -7.8 ± 5.2; -0.4, -2.5).
  Repro: `tools/audit/tank_rotations/mk_bear.py max_survival B.json "c=pl[9]['action']['condition']; c['cmp']['rhs']['const']['val']='10'"`, then `abtest -iters 3000 -seed 1 A.json B.json`.
- evidence (2026-12-08, master 636fe9e6d, pass 52): still holds after the switch to a Night Elf on the Alliance Phase 0 set
  (fed0a3a8c). Paired, B minus preset, scoring mean, seed 1 / seed 2 at 3,000: Maul 15 +129.4 ± 18.5 / +93.5 ± 18.4,
  Maul 20 +127.7 ± 17.6 / +97.1 ± 17.7; at 1,000 seed 1: Maul 10 +107.6 ± 31.2, Maul 30 +33.7 ± 29.0. Every scoring boss but
  Magmadar (-23 to +14) gains; Ragnaros +44 to +164. Maul 20 now edges 15 (same within error).
- pass 53 (2026-12-09, master bdc5bc098): still holds after 5d35304c4's Rage rules: Maul 20, 1,000 iterations seed 1,
  +71.8 ± 27.2.
- proposed fix: re-search Max survival's knobs on the new gear (maulRage 10 to 20 with Swipe's 80 and Frenzied Regeneration's 80
  free), or set Maul's floor 40 -> 15 in the request and APL (10 and 15 tie within error).
- needs: worker fix

### tank_rotations-20261206-1: Warrior Balanced's Heroic Strike at 40 Rage now loses to 30 on the re-ranked Phase 0 gear
- severity: low
- affects: warrior_protection_balanced (tools/tankbench/req and ui/tank_warrior's Balanced APL)
- found: 2026-12-06, master ba4bd132d
- evidence: line 16 of the request's priorityList, Heroic Strike (11567 rank 8) when `currentRage >= 40`. Paired
  (default seed), 3,000 iterations, Balanced score (w = 1): 40 -> 30 gives Broodlord 3498 -> 3518, Chromaggus 2720 -> 2734,
  Golemagg 3865 -> 3876, Magmadar 4025 -> 4052, Onyxia 3899 -> 3916, Vaelastrasz 4930 -> 4952: scoring mean 3822.8 -> 3841.3
  (+18.5, +0.5%; every boss gains; unpaired error of the mean diff about 9, paired lower). Ragnaros 215 -> 260 (± 45).
  1,000 iterations: 20 gives +10.2 at 3,000 (loses Golemagg), 50 -27.5, 60 -44.0. The gear re-rank (7bf01f007,
  equipment only) moved the optimum; the 40 was searched on the old set.
- proposed fix: Heroic Strike's Rage floor 40 -> 30 in the Balanced APL and request (or a short rotopt hsRage search
  on the new set, 25 to 35).
- needs: worker fix
- pass 48: still open; d20ea619b keeps Heroic Strike at 40 and touches no warrior request; not re-tested.

### tank_rotations-20261104-11: Warrior Max survival's armor trinket held for the last 35 s wins only on Broodlord
- severity: medium
- affects: Protection warrior Max survival
- found: 2026-11-04 (pass 2), master b38ff16
- evidence: round 2 gave Max survival the armor on-use trinket 990617 (tools/tankbench/req/warrior_protection_max_survival.json:61) with both trinket lines held by `trinketAt=35` and a uses-lost guard (:146, :163); the lines do what their notes say. Against Balanced's choice, 991018 used on the pull (paired, 3k, B minus preset): -21.5 ± 10.8 on the scoring mean, but Broodlord -483 and every other boss but Onyxia favours 991018 (Chromaggus +94, Golemagg +49, Magmadar +78, Onyxia -38, Vaelastrasz +171; Ragnaros +182): without Broodlord, 991018 on the pull is about +71. The hold alone (990617 on the pull vs held 35 s): -104.7 ± 10.1, of which Broodlord -599. The same Broodlord-script dependency as finding 3 (tools/encounters/broodlord.json's first-ability timers, called "probably wrong" in that file). Sure: medium.
- proposed fix: decide with finding 3's ruling. If Broodlord's timers aren't trusted, Max survival goes back to 991018 on the pull (Balanced's trinket); if they are, keep it. Repro: `abtest -iters 3000 $P/A_warrior_protection_max_survival.json $P/ws_aptrink.json`.
- needs: user ruling
- round 3 (warrior, user call kept): 2026-11-04, a624264, new engine, 10k paired at w = 3, 990617 held 35 s minus 991018 on the pull: +12.8 ± 5.4 (seed 1), +15.9 ± 4.8 (seed 2); Broodlord +437 / +433, Onyxia +51 / +65, Magmadar -76 / -72, Golemagg -57 / -49, Chromaggus -101 / -106, Vaelastrasz -178 / -176; without Broodlord -72.0 ± 3.3 / -67.6 ± 3.7. Max survival keeps the armor trinket; listed as call 7 in docs/tank_warrior.md next to paladin Bulwark (-3). Left open: user call.
- pass 3: still open (user call 7, docs/tank_warrior.md). Hold 30 s against 35 s, 3k seed 11: -29.6 ± 5.7, so if the trinket stays it stays at 35 s.
- pass 4: still open (user call); a07941531 keeps 990617 held 35 s; not re-tested.
- pass 5: still open (user call); bba052f75 unchanged; not re-tested.
- pass 6: still open (user call); 9ba00c2dc unchanged; not re-tested.
- pass 8: still open (user call); 707ae92cc unchanged; not re-tested. Finding 20261111-1 (Titans over Natural Precision at Max survival, +39.5 ± 16.2) is a separate lever.
- pass 9: still open (user call); cb0d928fd unchanged; not re-tested.
- pass 10: still open (user call); 4da607cbc keeps 990617 held 35 s; not re-tested. New finding 20261112-3 (Shield Wall 13 s) is the same preset, a separate lever.
- pass 11: still open (user call); 71562a8b0 keeps 990617 held 35 s; not re-tested.
- pass 12: still open (user call); 97da1cca5 unchanged; not re-tested.
- pass 13: still open (user call); 3a86d4a6b unchanged, baseline bit-identical; not re-tested.
- pass 15: still open (user call); 25ce81de7 re-tuned Max survival (Heroic Strike 40, Revenge first, Thunder Clap under 8 s) but keeps 990617 held 35 s; not re-tested.
- pass 16: still open (user call); 5f20dfdf4 changes no tank request or APL (Unbridled Wrath on abilities moved Max survival +52 at w = 3, trinket lines untouched); not re-tested.
- pass 17: still open (user call); 2f7e255af changes no warrior code or preset, warrior baseline bit-identical; not re-tested.
- pass 22: still open (user call); e07e8fdb8 changes no warrior code or preset, warrior baseline bit-identical; not re-tested.
- pass 23: still open (user call); 8b5137c6d's Flurry change (Heroic Strike no longer spends a charge under Forever) leaves the warrior baseline bit-identical; not re-tested.
- pass 26: still open (user call); cd71e78c2 (Unbridled Wrath off Shield Slam/Revenge/Bash, HS spends Flurry and Reckless Swings) moves Max survival's scoring mean 1847.5 -> 1832.8, trinket lines untouched; not re-tested.
- pass 27: still open (user call); c7e3b3e adds only racial lines (Undead no-ops), warrior baseline bit-identical; Max survival's racials synced with Shield Wall (13 s) lose -49 to -118 at seed 2; trinket lines not re-tested.
- pass 30: still open (user call); b4cab8498's Rage-by-stance rule moves Max survival 1832.8 -> 1820.0 (Broodlord -95 ± 70); Heroic Strike 40 still best; trinket lines not re-tested.
- pass 31: still open (user call); 2f42f4a44's threat rules move Max survival 1820.0 -> 1617.0 (all bosses about -200, SafeDPS -107); trinket lines not re-tested.
- pass 32: still open; ab3fff7007 changes only warrior leveling code and the leveling plan, tank baseline bit-identical; not re-tested.
- pass 33: still open; 2af970d748 changes only the warrior leveling plans, weights and presets (and non-tank DPS requests), tank baseline bit-identical; not re-tested.
- pass 34: still open (user call); the Phase 0 requests now cast the worn trinkets (0741191ab, 2f20719e4), Max survival still holds both for the last 35 s; not re-tested.
- pass 35: still open (user call); 34994816e7 touches no warrior request or APL (only the Chained Essence tick crit and BiS lists); not re-tested.
- pass 39: still open (user call); 39c0f8df0f touches no warrior request or APL; the Dec 1 15 health per Stamina rule moves Max survival's scoring mean +890 (healing needed -94); trinket lines not re-tested.
- pass 42: still open (user call); fb177b9cb touches no warrior request, APL or code, warrior baseline bit-identical; not re-tested.
- pass 43: still open (user call); dcd34ff4c's warrior change (Tier 1 5P redesign) reaches no tank request, warrior baseline bit-identical; not re-tested.
- pass 44: still open (user call); 001cdfc3c touches no warrior request, APL or code, warrior baseline bit-identical; not re-tested.
- pass 45: still open (user call); d7ac19d25 touches no warrior request, APL or code, warrior baseline bit-identical; not re-tested.
- pass 46: still open (user call); 6069ef8be touches no tank request or APL (Warden BiS notes, Bloodmail set rows worn by no tank request), baseline bit-identical; not re-tested.
- pass 48: still open (user call); d20ea619b touches only the bear requests' equipment; not re-tested.

### tank_rotations-20261104-3: Paladin's Templar's Bulwark timer was searched on a 10 s grid and misses an optimum at 13 s, which mostly fits Broodlord's script
- severity: high (by the numbers; see the caveat)
- affects: Protection paladin, all three presets
- found: 2026-11-04, master f62bfc74
- evidence: the Bulwark line's const `10s` (ui/protection_paladin/apls/level60_*.apl.json:8); `bulwarkAt` Step 10 (tools/rotopt/paladin_tank.go:48). Paired, 3k: 13 s gives Balanced +73.3 ± 5.0 (+2.9%), Max survival +219.9 ± 14.9 (+17%), Max threat +23.1 ± 1.5; 12 s gives +19.5 / +58.5 / +5.6, 14 s +47.7 (Balanced), 15 s -52.9. Almost all of the gain is Broodlord (+437 at Balanced): 13 s covers his first Mortal Strike, Knock Away and Blast Wave (tools/encounters/broodlord.json firstAt 25±5, 22.5±6.5, 20±7.5, timers the file calls "probably wrong" vmangos values). Vaelastrasz -62, Ragnaros -20 to -61.
- proposed fix: the knob gets Step 1–2 and a re-search. Adopt 13 s only if Broodlord's first-ability timers are trusted; otherwise keep 10 s and fix the timers first. Reproduce B: `tools/audit/tank_rotations/mk_paladin.py A.json B.json bulwark_13s`.
- needs: user ruling
- left open: 2026-11-04 (tank-paladin, e9751cc). bulwarkAt now steps by 1 sec, and rotopt holds it at 10 (`-freeze bulwarkAt`). Paired, 3,000 iterations, 13 s minus 10 s: on the five scoring bosses without Broodlord Max threat -1.1 ± 1.1, Balanced -6.2 ± 3.0, Max survival -18.5 ± 9.0 (Vaelastrasz -24 / -66 / -199, Onyxia +9 / +26 / +79); with Broodlord +16.5 ± 1.4 / +49.3 ± 3.9 / +147.9 ± 11.7 (Broodlord +105 / +327 / +980). 13 s wins only on Broodlord's suspect timers, so 10 s stays. The user's call (docs/tank_paladin.md, Calls): 13 s if Broodlord's timers are trusted, and Bulwark on a timer every pull at all.
- pass 2: still open (user ruling). Bulwark 13 s vs 10 s without Broodlord: -3.6 mean over 5 disjoint 3k seeds (-0.1 to -9.4), -4.4 / -4.2 at 10k, so 10 s holds there; the sign rests on Vaelastrasz (-55) against Onyxia (+23) and Magmadar (+11), i.e. on the encounter set, not on noise. Finding 11 below is the warrior's version of the same Broodlord question.
- pass 3: still open (user ruling, docs/tank_paladin.md call 7); not re-tested.
- pass 4: still open (user ruling); a07941531 keeps 10 s at all three presets; not re-tested.
- pass 5: still open (user ruling); bba052f75 unchanged; not re-tested.
- pass 6: still open (user ruling); 9ba00c2dc unchanged; not re-tested.
- pass 8: still open (user ruling); 707ae92cc unchanged; not re-tested.
- pass 9: still open (user ruling); cb0d928fd unchanged; not re-tested.
- pass 10: still open (user ruling); the knob searches at all three paladin presets (bulwarkAt frozen) kept every knob on 4da607cbc; not re-tested.
- pass 11: still open (user ruling); 71562a8b0 keeps 10 s at all three presets; not re-tested.
- pass 12: still open (user ruling); 97da1cca5 unchanged; not re-tested.
- pass 13: still open (user ruling); 3a86d4a6b unchanged, baseline bit-identical; not re-tested.
- pass 15: still open (user ruling); 25ce81de7 keeps 10 s at all three presets (docs/tank_paladin.md, Nov 13 re-search with bulwarkAt frozen); not re-tested.
- pass 16: still open (user ruling); 5f20dfdf4 touches no paladin code or preset, paladin baseline bit-identical; not re-tested.
- pass 17: still open (user ruling); 2f7e255af's Shieldsworn Holy Strike no longer rolls Windfury Totem (paladin TPS about -0.8%), Bulwark line untouched; not re-tested.
- pass 22: still open (user ruling); e07e8fdb8 adds only an Undead item condition to Tenets of the Silver Hand (no effect change), paladin baseline bit-identical; not re-tested.
- pass 27: still open (user ruling); c7e3b3e touches no paladin file; not re-tested.
- pass 23: still open (user ruling); 8b5137c6d's Two-Handed Weapon Specialization Holy damage fix applies only with a two-hander, paladin baseline bit-identical; not re-tested.
- pass 30: still open (user ruling); 0404484fb leaves the paladin baseline bit-identical; not re-tested.
- pass 31: still open (user ruling); the paladin rows moved +37 to +71 (damage taken), but the Bulwark line is untouched. Not re-tested.
- pass 32: still open; ab3fff7007 changes only warrior leveling code and the leveling plan, tank baseline bit-identical; not re-tested.
- pass 33: still open; 2af970d748 changes only the warrior leveling plans, weights and presets (and non-tank DPS requests), tank baseline bit-identical; not re-tested.
- pass 34: still open (user ruling); paladin requests changed only consumables and talents on f9fa79917b, Bulwark line untouched; not re-tested.
- pass 35: still open (user ruling); 34994816e7 moves paladin rows -5 to -11 only through the Chained Essence tick crit, Bulwark line untouched; not re-tested.
- pass 39: still open (user ruling); 39c0f8df0f touches no paladin request or APL; 15 health per Stamina moves paladin rows up (Balanced scoring mean +451), Bulwark line untouched; not re-tested.
- pass 42: still open (user ruling); fb177b9cb's paladin changes (Oath of Light 60 min, Libram of Law on Judgement of Command) don't reach the tank requests; the paladin rows moved within error (scoring means +6.9 / +0.3 / +0.2) from a2fd6e654 (Touch of the Grave off Consecration, the requests are Undead). Bulwark line untouched; not re-tested.
- pass 43: still open (user ruling); 5f986aae7's Dec 7 Protection tuning (Righteous Fury 80%, Seal/Judgement of Fury and Holy Shield damage x0.82, Seal of Fury absorbs the whole hit, Improved Righteous Fury 4/8/12%) moves the paladin scoring means +1011 / +1077 / +1101 (Max threat / Balanced / Max survival; TPS about +22%, healing needed -8%). Bulwark line untouched; not re-tested.
- pass 44: still open (user ruling); 001cdfc3c moves Max threat and Balanced to Seal of Righteousness and Max survival to Improved Seals, Bulwark line untouched at 10 s in all three; not re-tested.
- pass 45: still open (user ruling); d7ac19d25 moves only Balanced (to Seal of Fury, per 20261205-2's ruling), Bulwark line untouched at 10 s in all three; not re-tested.
- pass 46: still open (user ruling); 6069ef8be keeps 10 s at all three presets, baseline bit-identical; not re-tested.
- pass 48: still open (user ruling); d20ea619b touches no paladin file; not re-tested.
- pass 49: still open (user ruling); aae89c250 re-ranks the paladin gear only (Max survival scoring mean +328, Max threat +100, Balanced +6), Bulwark line untouched at 10 s; not re-tested.

## Resolved

### tank_rotations-20261205-3: Bear Max threat's Lacerate keep-up line is dead: the ungated-by-stacks filler right below casts the same spell, so its 14 s refresh does nothing
- severity: low (no score effect; the round reports a change that isn't one)
- affects: Feral tank druid Max threat (and Balanced, whose keep-up line at 4 s sits the same way above the filler)
- found: 2026-12-05, master 001cdfc3c
- evidence: ui/feral_tank_druid/apls/max_threat.apl.json lines 3 and 4 (tools/tankbench/req/druid_bear_max_threat.json): "Lacerate to 5 stacks, and again before they drop (under 14 sec left)" then "Lacerate as the filler", both behind the same Windfury gate, with only Maul (off the GCD) below. Paired (`mk_variant.py ... lacref_4s`), 1,000 iterations, default seed, refresh 14 s -> 4 s: 0.0 ± 0.0 on every boss; -> 8 s: 0.0 ± 0.0. The commit and round notes list "refreshes Lacerate under 14 s" as a tuning change; it can't move anything while the filler is Lacerate.
- proposed fix: in tools/rotopt/druid_tank.go, skip the keep-up line when `lacerate == 2` and nothing sits between it and the filler (or drop the lacerateRefresh knob from the search there), regenerate, and drop "refreshes Lacerate under 14 s" from the round's change list.
- needs: worker fix
- resolved: 2026-12-05, 9ae8506d7 (druid_tank.go leaves the keep-up line out at lacerate=2 when no GCD line sits between it and the filler; Max threat's APL and request lose the line, the other two keep theirs. Balanced's is live: its Barkskin (barkskin=2, a GCD spell) sits between the two, so the keep-up outranks it, and Max survival has lacerate=1. lacerateRefresh stays a knob for those. Paired 10,000, seed 1, old minus new, all seven encounters: 0.0 ± 0.0 for Max threat, Balanced and Max survival; six-boss means 5296.0 / 3818.7 / 2068.5 before and after.)
- pass 45: confirmed on d7ac19d25: baseline (1,000 iterations) moves only paladin Balanced (scoring mean 4490.5 -> 4475.0, Ragnaros -88 -> +152) and bear Max threat is bit-identical without the line.
- 2026-12-06: published in caf43ea5 (Tanking mode re-simmed whole): paladin Balanced 4490.5 -> 4475.0 Balanced score, Max threat and Max survival presets unchanged; all three bear presets unchanged to the digit.

### tank_rotations-20261205-2: Paladin Balanced's Seal of Righteousness wins its scoring mean only on Vaelastrasz; Seal of Fury wins four of the other five bosses and Ragnaros
- severity: medium (0.5% of Balanced's mean either way; decides the seal)
- affects: Protection paladin Balanced (Max threat too, at a lower stake)
- found: 2026-12-05, master 001cdfc3c
- evidence: Balanced is now Max threat's build with Seal of Righteousness (ui/protection_paladin/presets.ts `Level60TankThreatOptions`; APL level60_balanced.apl.json = level60_max_threat.apl.json). Paired, 3,000 iterations, default seed, w = 1, Seal of Fury (20423 for 20293 in the prepull and the three seal lines) minus the preset: scoring mean -21.5 ± 3.6, but by boss Broodlord +29.5 ± 13.1, Chromaggus +8.4 ± 2.9, Golemagg +30.4 ± 5.6, Magmadar -5.7 ± 4.7, Onyxia +52.1 ± 14.5, Vaelastrasz -243.5 ± 3.9, Ragnaros +133.7 ± 38.2. Without Vaelastrasz Fury is +22.9 on the mean. SafeDPS is about -105 everywhere with Fury; its absorb pays it back except on Vaelastrasz, where threat is the whole score. Same shape as 20261104-3 (an encounter-set call). Repro: `python3 tools/audit/tank_rotations/mk_variant.py tools/tankbench/req/paladin_protection_balanced.json B.json sof`, then `abtest -iters 3000 A B` on the six scoring encounters and Ragnaros.
- proposed fix: none needed if Vaelastrasz's weight in the scoring set stands (keep Righteousness). If the set is re-weighted or Vaelastrasz's threat model is in doubt, Balanced goes back to Seal of Fury (+22.9 on the other five, +134 on Ragnaros).
- resolved: 2026-12-05, f370c4102, user ruling (one seal on every boss, the one winning the most bosses; no per-boss switch). Balanced goes to Seal of Fury: paired 3,000, seed 1, Fury wins Broodlord, Chromaggus, Golemagg and Onyxia (four of six; Ragnaros +133.7), loses Magmadar (-5.7 ± 4.7) and Vaelastrasz; scoring mean 4501.8 -> 4480.5. Max threat keeps Righteousness (six of six) and Max survival keeps Fury (five of six); no APL or request switches seal per boss. Request, APL, presets.ts and tank.md updated (docs/tank_paladin.md, class tuning section).
- pass 45: confirmed on d7ac19d25: baseline (1,000 iterations) moves only paladin Balanced (scoring mean 4490.5 -> 4475.0, Ragnaros -88 -> +152) and bear Max threat is bit-identical without the line.
- 2026-12-06: published in caf43ea5 (Tanking mode re-simmed whole): paladin Balanced 4490.5 -> 4475.0 Balanced score, Max threat and Max survival presets unchanged; all three bear presets unchanged to the digit.

### tank_rotations-20261205-1: Bear Lacerate filler note still says 50% of weapon damage at 5 stacks; Dec 7 tuning makes it 100%
- severity: low
- affects: Feral tank druid Balanced and Max threat (note text only, no score effect)
- found: 2026-12-05, master dcd34ff4c
- evidence: 6fe526031 sets Lacerate's hit to 20% weapon damage a stack under Forever (sim/druid/bear_attacks.go, `perStack`; docs/tank_druid.md:72), so 100% at 5 stacks, but the filler line's note still reads "hits for 50% of weapon damage at 5 stacks": tools/rotopt/druid_tank.go:145 (the template that writes it), ui/feral_tank_druid/apls/balanced.apl.json:13, ui/feral_tank_druid/apls/max_threat.apl.json, tools/tankbench/req/druid_bear_{balanced,max_threat}.json, ui/dps_report/data/tank_rotation.json. Standards 31 (a note says what the line does in game terms). Sure: high.
- proposed fix: change the note to "hits for 100% of weapon damage at 5 stacks (20% a stack under Forever from Dec 7)" in the rotopt template and regenerate the APLs, requests and the report's tank_rotation.json (a DPS Report data file, so deploy after).
- needs: worker fix
- resolved: 2026-12-05, 92cb8bcfe (template, both bear APLs and requests, and the report's tank_rotation.json now say 100% at 5 stacks; checked on 001cdfc3c)

### tank_rotations-20261125-1: Bear Max threat and Balanced now lose 1-2% to their Demoralizing Roar line; Lacerate's 10/3 threat makes that GCD worth more
- severity: high (Max threat +2.3%, Balanced +1.2 to 1.8%)
- affects: Feral tank druid Max threat and Balanced (Max survival keeps Roar)
- found: 2026-11-25, master 85691655ab
- evidence: 2f42f4a44 (Lacerate threatens for 10/3 of its damage, Primal Bite 3x; EV-0034/0037) lifts bear SafeDPS by about 600 to 700, so a GCD spent on Roar now costs more threat than the boss's lower attack power gives back. Roar line deleted (tools/tankbench/req/druid_bear_max_threat.json priority 4, druid_bear_balanced.json priority 5), paired abtest, 3,000 iterations, B minus preset, at the preset's weight, scoring mean: Max threat +102.2 ± 3.7 (seed 1), +103.3 ± 3.8 (seed 2), every boss +79 to +132, Ragnaros +111 / +104. Balanced +59.6 ± 8.6, +39.6 ± 8.9: every boss gains or stays level (Chromaggus 0 / -14), Ragnaros -14 / -84 (noise there is about ±60). Max survival (priority 6) loses: -44.2 ± 22.7, -88.3 ± 25.7 (Chromaggus -205 / -184, Golemagg -163 / -164), so keep it there. Before the batch, finding 20261104-1 found Roar worth keeping once moved off the pull's first GCD. Sure: high. Repro: `tools/audit/tank_rotations/mk_warrior.py tools/tankbench/req/druid_bear_max_threat.json B.json del 4; abtest -iters 3000 -seed 1 tools/tankbench/req/druid_bear_max_threat.json B.json`.
- proposed fix: re-run rotopt for bear Max threat and Balanced on master (`roarRefresh` 0 already means "never", tools/rotopt/druid_tank.go:38), or drop the Roar line from the Max threat and Balanced requests and the UI apls `ui/feral_tank_druid/apls/max_threat.apl.json` and `balanced.apl.json`. Re-check the Maul and Enrage thresholds in the same search. Maul 10/30 against 20 was noise this pass at all three presets.
- needs: worker fix
- pass 32: still open; ab3fff7007 changes only warrior leveling code and the leveling plan, tank baseline bit-identical; not re-tested.
- pass 33: still open; 2af970d748 changes only the warrior leveling plans, weights and presets (and non-tank DPS requests), tank baseline bit-identical; not re-tested.
- resolved: 2026-11-26, 09709d889 (Bear Balanced and Max threat drop Demoralizing Roar, roarRefresh=0; Balanced re-searched in b7b411a01). Pass 34 bench: Balanced scoring mean 3645.8 -> 3771.5, Max threat 5386.8 -> 5606.7.

### tank_rotations-20261125-2: Warrior Balanced's Thunder Clap now gains less than its GCD after Thunder Clap's threat dropped to 1x; without it +16, but Chromaggus loses
- severity: low (+0.5%)
- affects: Protection warrior Balanced
- found: 2026-11-25, master 85691655ab
- evidence: 2f42f4a44 sets Thunder Clap's threat multiplier to 1 under Forever (sim/warrior/thunder_clap.go, EV-0050; it was 2.5). Thunder Clap line deleted (tools/tankbench/req/warrior_protection_balanced.json priority 14), paired, B minus preset, w = 1: +11.4 ± 10.6 (3k, seed 1), +24.4 ± 9.9 (3k, seed 2), +16.1 ± 5.6 (10k, seed 3). Bosses differ: Chromaggus -185 / -220 / -176, Broodlord -50 / +89 / -34, Vaelastrasz +162 / +127 / +138, Onyxia +50 / +108 / +99, Magmadar +78 / +46 / +65; Ragnaros +169 / -64 / -2. At Max survival the slow is still worth it: -289.7 ± 16.7, -294.7 ± 16.2 (Chromaggus -717). Sure: medium that the mean gain is real. It rests on the encounter mix (Chromaggus's heavy melee against the rest).
- proposed fix: let rotopt search Balanced's Thunder Clap refresh with "never" as an option (or a remaining-time floor), and keep it only if the gain holds there. Otherwise keep it for Chromaggus and note that it's even.
- needs: worker fix
- pass 32: still open; ab3fff7007 changes only warrior leveling code and the leveling plan, tank baseline bit-identical; not re-tested.
- pass 33: still open; 2af970d748 changes only the warrior leveling plans, weights and presets (and non-tank DPS requests), tank baseline bit-identical; not re-tested.
- resolved: 2026-11-26, f9fa79917b (the Phase 0 sets moved it, no rule change): Thunder Clap line deleted (priority 14), paired 3,000, B minus preset, w = 1: -3.3 ± 12.1 (seed 1), -15.2 ± 10.6 (seed 2); Chromaggus -258 / -273, Vaelastrasz +192 / +183. The line now pays for its GCD, so keep it.

### tank_rotations-20261125-3: The report's Tanking mode predates the Phase 0 requests, the tank threat batch and the Lacerate fix
- severity: high (every tank row moves: bear Balanced 2153 to 3646, paladin Max survival 1787 to 800, warrior Max survival 1820 to 1096 on the bench's scoring mean)
- affects: all tank presets in the DPS Report's Tanking mode
- found: 2026-11-25, phase0-tankheal 95962a7d3
- evidence: tools/dps_report/raw/bench/tank.tgz was last packed in 01cc70b80 ("Tanking and Healing re-simmed as is"), before the requests moved to Phase 0 gear (c916a72cf, 4c122eae9, 7753b07c6, 970d4bd3b and others), before 2f42f4a44 (threat batch) and 95962a7d3 (Lacerate). ref/tank_bench/summary.tsv has the new bench numbers; the round notes' bear scores (847.5 / 3467.2 / 5202.3) also predate 95962a7d3 (now 1015.3 / 3645.8 / 5386.8).
- proposed fix: tools/dps_report/pipeline.sh hydrate, then pipeline.sh tankheal tank, then publish and deploy, after the branch merges; update the bear round notes' score table.
- needs: orchestrator fix
- resolved: 2026-11-26, a6085ef3e (DPS Report: Tanking re-simmed on the Phase 0 tank sets, 12 presets).

### tank_rotations-20261122-1: Paladin Balanced's Consecration mana floor (60%) now costs about 4; any mana wins since Judgement of Wisdom pays only on landed swings
- severity: low
- affects: Protection paladin Balanced
- found: 2026-11-22, master 7a6d1beb9d
- evidence: tools/tankbench/req/paladin_protection_balanced.json priority line 7 (Consecration, `currentManaPercent >= 0.6`). Paired abtest at w = 1, Balanced minus the line without its condition, 10,000 iterations: +4.9 ± 1.0 (seed 1), +3.9 ± 0.9 (seed 2) on the scoring mean, nearly all Chromaggus (+18.4 ± 4.5, +18.8 ± 3.9, SafeDPS +8), the rest within noise; Ragnaros -10 / -7 ± 32. Floors 0.2, 0.3 and 0.4 give the same +3.5 to +4.6 ± 1.7 at 3,000 iterations, 0.7 -8.7 and 0.8 -15.0. docs/tank_paladin.md (Holy Strike rolls Windfury Totem, 2026-11-15) measured the same change at +0.9 / +0.7, noise, so the gain is new: bd7029410 (sim/core/debuffs.go, Judgement of Wisdom no longer pays on missed, dodged or parried white swings under Forever) cuts the paladin's mana. Max threat already casts it at any mana; Max survival's floor (also 0.6) is noise at w = 3 (any: -3.2 ± 5.4 / +10.5 ± 4.8; 0.4 alike; 0.8 -21.5 / -18.8). About 0.15% of the score. Sure: high that it's real, it's small. Repro: `abtest -preset balanced -iters 10000 -seed 1 tools/tankbench/req/paladin_protection_balanced.json B.json` with B made by `tools/audit/tank_rotations/mk_warrior.py A B nocond 7`.
- proposed fix: drop the mana condition on Balanced's Consecration line (as Max threat), in the request, the UI apl `ui/protection_paladin/apls/level60_balanced.apl.json` and the rotopt template knob; update the note ("Consecration on cooldown").
- needs: worker fix
- pass 30: still open; 0404484fb leaves the paladin baseline bit-identical; not re-tested.
- pass 31: still open; the evidence batches (85691655a) move paladin Balanced +48.7 (DTPS -3, healing needed -6.5), but the Consecration line is untouched. Not re-tested.
- pass 32: still open; ab3fff7007 changes only warrior leveling code and the leveling plan, tank baseline bit-identical; not re-tested.
- pass 33: still open; 2af970d748 changes only the warrior leveling plans, weights and presets (and non-tank DPS requests), tank baseline bit-identical; not re-tested.
- resolved: 2026-11-26, f9fa79917b (moot): with the Phase 0 set the 60% floor never binds. Condition removed (priority 7), paired 3,000, seeds 1 and 2: bit-identical on every boss (0.0 ± 0.0). The note "with the mana to spare" no longer describes a limit that matters; tidy it with the next paladin APL change.

### tank_rotations-20261112-1: Bear Max survival's Frenzied Regeneration at 100 Rage fires too rarely; 60 to 70 Rage gains about 380 at w = 3
- severity: high (Max survival six-boss mean -469 -> about -85; Balanced and Max threat unaffected)
- affects: Feral bear Max survival (tools/tankbench/req/druid_bear_max_survival.json priorityList[2], the matching UI APL)
- found: 2026-11-12, master 4da607cbc
- evidence: one-line A/B of the FR line's Rage threshold (`tools/audit/tank_rotations/mk_bear.py max_survival B.json "pl[2]['action']['condition']=rage('OpGe',70)"`, abtest paired, own weight w = 3, six scoring bosses). 1,000 its: 90 +143.5 +- 22.0, 80 +283.7 +- 24.0, 70 +404.4 +- 26.8, 60 +411.8 +- 35.8, 40 -44.8 +- 46.6, no FR -897.0. 3,000 its: 70 Rage +385.3 +- 18.2 (seed 1) / +361.1 +- 17.8 (seed 2); 60 Rage +393.0 +- 22.4 / +367.8 +- 25.6. Per boss at 70 (seed 1): Magmadar +492, Golemagg +357, Onyxia +1044, Broodlord +179, Vaelastrasz +269, Chromaggus -30; Ragnaros (benched) -459 +- 290. 60 Rage puts more on Onyxia and Magmadar and loses Broodlord (-45), so 70 is the even pick. Not from the Titans flask: on the request as it was at 71994fca6 (Natural Precision) 60 Rage gains +339.5 +- 39.3 too. Balanced keeps 100 (60: -130.9 +- 16.7, 80: -28.8 +- 14.0, 90: +12.2 +- 11.2 at 1,000) and Max threat keeps none (FR at 60: -149.4 +- 10.6). Rotopt's druid_tank `frRage` steps by 20, and round 3 picked 100 before the FR tenth-tick fix (docs/tank_druid.md:71), which is the likely reason it was missed. Sure: high.
- proposed fix: Max survival's FR line at 70 Rage (`frRage=70`; give the knob Step 10), confirm at 10,000 on seeds 1 and 2, and re-run the Max survival knob search around it (Maul and Enrage thresholds were flat at 1,000: Maul 15 +13.4 +- 6.3, 20 +17.2 +- 11.3).
- needs: worker fix
- fixed: 2026-11-12, branch worktree-agent-af802a02e4d97e8fc. `frRage` steps by 10 and the template gained a `potion` knob, so rotopt reproduces the shipped APL; the knob search from FR at 70 moved Maul to 40 Rage and kept FR at 70 (60, 80, 90, 100 all lose). Paired at 10,000 vs the old preset (seed 1 / 2): FR 70 +385.8 ± 9.8 / +366.0 ± 10.2, both +474.9 ± 12.0 / +480.2 ± 12.5; six-boss mean -478.3 -> -3.5 (seed 1). Talents kept (talent search). Request, UI APL, docs/tank_druid.md (Max survival re-searched).

### tank_rotations-20261112-2: Warden Balanced gains from Healing Stream Totem now that it wears the Agility cloak and boots
- severity: medium (+17 to +29 on 1,146, 1.5 to 2.5%; no rank move, the Warden stays fourth)
- affects: Warden shaman Balanced (tools/tankbench/req/shaman_warden_balanced.json, ui/warden_shaman/apls/level60_balanced.apl.json)
- found: 2026-11-12, master 4da607cbc
- evidence: rotopt `-template shaman_tank -tank balanced` knob search on the six scoring bosses from the preset's knobs (`armorTrinket=1,trinketAt=25,waterTotem=1,fireTotem=1,fireNova=1,fireLast=60,potion=1`; the written APL equals the request's): round 1 `waterTotem=2` 1152.5 -> 1177.8 at 3,000, then nothing else. Paired abtest at 10,000, Balanced, B = rotopt's APL: +17.2 +- 4.9 (seed 1), +28.8 +- 4.6 (seed 2); every scoring boss but Chromaggus (-18) gains (Magmadar +37 to +39, Golemagg +24 to +37, Onyxia +30 to +54, Broodlord +31 to +33). docs/tank_shaman.md says Balanced's knob search moved nothing on ee4a3df64; 814decce0's cloak 1219587 and boots 1887 came after it, the same move Max survival made (Healing Stream with the Titans).
- proposed fix: Balanced takes `waterTotem=2` (Healing Stream Totem in Mana Spring's place); re-run Balanced's talent search on it.
- needs: worker fix
- fixed: 2026-11-12, branch worktree-agent-af802a02e4d97e8fc. Balanced takes Healing Stream Totem (prepull and priority list): +17.2 ± 4.9 / +28.8 ± 4.6 at 10,000, 1,159.2 -> 1,176.5 (seed 1). The talent search on it found 05140003-051031213351012201-050002, which loses at 10,000 (-13.4 ± 4.8 / -15.0 ± 4.5): talents kept. Request, UI APL and description, docs/tank_shaman.md.

### tank_rotations-20261112-3: Warrior Max survival's Shield Wall in the last 13 s beats 17 s on the Titans, all of it on Vaelastrasz
- severity: medium (+16 to +22 on 1,605, about 1%, from one boss)
- affects: Protection warrior Max survival (tools/tankbench/req/warrior_protection_max_survival.json, wallAt)
- found: 2026-11-12, master 4da607cbc
- evidence: rotopt `-template warrior_tank -tank max-survival` knob search from the preset's knobs (Balanced's plus `trinketAt=35,sunderRage=30`; written APL equals the request's): `wallAt=13` +56.5 (noise 20.6) at 3,000, nothing after. Paired abtest at 10,000, w = 3: +21.9 +- 5.5 (seed 1), +16.5 +- 6.5 (seed 2). Per boss (seed 1 / 2): Vaelastrasz +215 / +224, Broodlord +52 / +32, Onyxia +2 / -28, Magmadar -64 / -56, Golemagg -58 / -68, Chromaggus -16 / -6; Ragnaros (benched) -167 / -95. Max threat already holds 13 s; Max survival kept 17 s through round 5 on Natural Precision, and the Titans' extra health came in with ee4a3df64. Sure of the numbers; the gain rests on Vaelastrasz's burning-adrenaline end, so a set without him would keep 17 s.
- proposed fix: Max survival `wallAt=13`, or keep 17 s as a ruling that one boss shouldn't set it. Repro: `rotopt -template warrior_tank -settings tools/tankbench/req/warrior_protection_max_survival.json -tank max-survival -tank-encounter <six> -eval -knobs <preset knobs>,wallAt=13 -out <dir>`, then abtest.
- needs: worker fix (or user ruling)
- fixed: 2026-11-12, branch worktree-agent-af802a02e4d97e8fc. `wallAt=13` at Max survival, re-measured after the Windfury fix (20261110-1): +25.2 ± 6.2 / +20.4 ± 5.9 at 10,000, 1,543.3 -> 1,568.7 (seed 1). Per boss (seed 1 / 2): Vaelastrasz +232.6 / +202.1, Broodlord +54.5 / +51.3, Onyxia -9.9 / -9.9, Chromaggus -12.2 / -20.8, Magmadar -47.9 / -41.6, Golemagg -65.9 / -58.5; Ragnaros -95.8 / -76.2. Taken: Vaelastrasz's length (17 ± 8 s) is the median of logged stints, not the vmangos first-ability timers that make Broodlord's suspect. The knob search from 13 s kept the rest. Request, UI APL and tooltip, docs/tank_warrior.md (Windfury fix and Max survival's Shield Wall; call 8).

### tank_rotations-20261112-4: Warrior Balanced's Thunder Clap refreshed under 6 s instead of 2 s, a small gain
- severity: low (+4 to +6 on 3,240)
- affects: Protection warrior Balanced (tcRefresh)
- found: 2026-11-12, master 4da607cbc
- evidence: rotopt knob search from Balanced's knobs (docs/tank_warrior.md:397): `tcRefresh=6` +17.6 (noise 6.8) at 3,000; paired abtest at 10,000: +5.8 +- 2.1 (seed 1), +4.3 +- 2.1 (seed 2), spread over Magmadar, Golemagg, Onyxia (+5 to +15). Likely from the Strength wrists (814decce0) adding Rage-free threat headroom; not checked.
- proposed fix: `tcRefresh=6` at Balanced (and Max survival, which shares its knobs; not measured there).
- needs: worker fix
- closed (not adopted): 2026-11-12, branch worktree-agent-af802a02e4d97e8fc. After the Windfury fix (20261110-1) `tcRefresh=6` at Balanced is +1.2 ± 2.1 / +5.0 ± 2.1 at 10,000, under twice its error on seed 1; at Max survival +1.4 ± 5.4 / +4.9 ± 5.0. Balanced's knob search on the fixed engine found only `wallAt=18` (+6.3 ± 2.2 / -1.5 ± 2.2; with tcRefresh=6 +8.3 ± 2.8 / +3.0 ± 2.8), also not confirmed. Balanced keeps tcRefresh=2. docs/tank_warrior.md.

### tank_rotations-20261110-1: Windfury Totem's white-swing-only rule drops Maul but keeps Heroic Strike, cutting bear SafeDPS 12%
- severity: high (bear SafeDPS -12% at every weight; warrior -5%, warden -3%, paladin -2%)
- affects: every tank request (all raid-buff `TotemWeaponBuffWindfury`); most of all druid_bear_*
- found: 2026-11-10, master ca5e35c3f
- evidence: 0ce9dbf40 (`sim/core/buffs.go`, user ruling 2026-11-08 "for now") procs the totem under Forever only on
  `ProcMaskMeleeMHAuto`. Heroic Strike's mask is `MHSpecial | MHAuto` (`sim/warrior/heroic_strike_cleave.go:25`),
  so it still procs; Maul's is `MHSpecial` only (`sim/druid/bear_attacks.go:43`), so it no longer does. Both are
  on-next-swing attacks, and the commit says these weren't checked. Pass 6 benched 9ba00c2dc, before 0ce9dbf40, so
  it missed this. Scoring means, pass 6 -> now (1,000 its, default seed; score_err 15-60 per boss):
  bear Balanced score 2499 -> 2007, SafeDPS 1883 -> 1650; Max threat 3492 -> 2954 (2024 -> 1758); Max survival
  238 -> -298 (1649 -> 1460). Warrior Balanced 3880 -> 3637 (SafeDPS 2386 -> 2272); warden Balanced 1786 -> 1682;
  paladin Balanced 2835 -> 2753. The other sim changes in range don't explain it: the Maelstrom/Flametongue commit
  bcc5d6cd4 leaves all 21 Warden rows identical (built at its parent d7bb9ab80), and the orc base stats are levels 2-43.
- proposed fix: rule on on-next-swing attacks: either Maul procs the totem like Heroic Strike (restores most of the
  bear's 12%), or neither does (warrior loses more). A Forever log of a bear or a Heroic Strike warrior under the
  totem would settle it. Sure of the asymmetry and the numbers; not of which way the game goes.
- needs: user ruling
- pass 8: still open (user ruling); master 707ae92cc keeps `ProcMaskMeleeMHAuto` (sim/core/buffs.go WindfuryTotemBuffAura); the Nov 10 imbue + totem change doesn't touch it. Not re-tested.
- pass 9: still open (user ruling); cb0d928fd keeps `ProcMaskMeleeMHAuto`. Not re-tested.
- pass 10 (4da607cbc): ruled 2026-11-12 (standards 17, e89962738): Heroic Strike, Cleave, Raptor Strike and Maul don't roll the totem until a log says otherwise. Maul already doesn't; Heroic Strike still does, since `spell.ProcMask.Matches(ProcMaskMeleeMHAuto)` (sim/core/buffs.go:2103) matches its `MHSpecial | MHAuto` mask (sim/warrior/heroic_strike_cleave.go:25, :79). The ruling's fix (an exact-mask or not-MHSpecial test) is an orchestrator fix now and will lower the warrior rows; tank_mechanics-20261112-2 and fairness-20261109-1 carry the measurements. Left open until the code matches the ruling.
- fixed: 2026-11-12, branch worktree-agent-af802a02e4d97e8fc. The extra-attack aura with a white-swings-only mask now also skips spells whose mask matches `ProcMaskMeleeSpecial`, so Heroic Strike and Cleave (`MHSpecial | MHAuto`) no longer roll the totem under Forever; Maul and the Raptor Strike hit were already `MHSpecial` only; Classic unchanged (sim/core/buffs.go; test sim/warrior/tank_warrior/windfury_totem_test.go, which fails on the old code). Paired 3,000, seed 1, new minus old: warrior tank Max threat -175.3 ± 5.9, Balanced -148.1 ± 9.5, Max survival -60.3 ± 16.7; arms -3.7 ± 1.2 (-0.4%), fury -15.0 (-1.5%), fury_2h -2.2, the duty and dragonkin variants -2.6 to -13.1; survival hunters and bear 0. Warrior DPS golden and report hashes updated. Knob searches on the fixed engine kept hsRage at every warrior weight.
- superseded: 2026-11-12 (user ruling from the log audit, standards 17 rewritten; tank_mechanics-20261112-2). The logs (tools/logcheck/findings.md: Heroic Strike 21/109, Cleave 64/308, Maul 32/174, Sunder Armor 57/428, Revenge 33/257) settle the asymmetry the other way: Heroic Strike, Cleave and Maul all roll the totem, and so do Sunder Armor, Revenge, Execute and Rend, by their client flags (Attributes_3 0x400 or Attributes_0 0x4; `RollsForeverWindfuryTotem` in sim/core/buffs.go). Shield Slam, Swipe and Stormstrike don't. Paired 3,000, seed 1, mean over the 7 encounters, SafeDPS: bear Balanced 1508 -> 1558 (+3.4%), Max threat 1605 -> 1662, Max survival 1212 -> 1247; warrior Balanced 2020 -> 2187 (+8.3%), Max threat 2101 -> 2310 (+9.9%), Max survival 1682 -> 1788 (+6.3%); Warden and paladin unchanged (orchestration/round_notes_2026-11-11/windfury_rule.md). The bear gets back part of the 12%, not all: the pass-6 numbers came before other changes too. hsRage and Maul thresholds weren't re-searched under the new rule.

### tank_rotations-20261111-1: Warden presets weren't re-optimized after the Nov 10 shaman tuning, which alone cut their SafeDPS about 10%
- severity: medium (gain unmeasured; the loss it may recover is large)
- affects: shaman_warden_* (all three)
- found: 2026-11-11, master 707ae92cc
- evidence: cb651085c (Stormstrike 150% -> 100% and 6 s -> 8 s, Mental Dexterity 50/100/150% -> 33/66/100% of Intellect as AP, Maelstrom Weapon to (5+rank) PPM) moved every Warden row: with the flask nerf reverted (worktree build), warden Balanced Onyxia SafeDPS 1899 -> 1716, Magmadar 1734 -> 1560; with it, scoring-mean SafeDPS 1805 -> 1557 and score 1682 -> 1125. Enhancement was re-optimized after this tuning (54a15ba24); the Warden's talents (05050003-050032203451012201-050002) and APLs weren't. The rotation lines I tried still hold (paired, 1k, Balanced, B minus preset): Stormstrike above Earth Shock -39.9 ± 16.0, no Stormstrike -527 ± 16.5, fire totem and Fire Nova window 60 s -> 90 s -1.8 ± 5.5, -> all fight -12.3 ± 6.3, -> 40 s -8.5 ± 12.9, Fire Nova mana floor 40% -> 20% -4.4 ± 5.6, -> 60% -13.5 ± 8.5. Talents (Mental Dexterity's points now buy a third less) are untested.
- proposed fix: re-run rotopt's warden templates (talents and timers) at the three weights on master.
- needs: worker fix
- fixed: 2026-11-12, branch worktree-agent-abff4050d09a62836. rotopt's shaman_tank re-searched at all three weights (talents with spiritWeapons required, then knobs; a new `potion` knob reproduces the shipped APLs exactly), confirmed paired at 10,000 on seeds 1 / 2. Max threat: talents 05350002-050032313251012201-05 (Elemental Devastation +2, Elemental Warding +2, Shamanistic Focus; Toughness -3, Improved Reincarnation -2) +15.1 ± 2.6 / +18.6 ± 2.6, then Searing Totem and Fire Nova all fight (fireLast=0) +4.6 ± 0.8 / +3.9 ± 0.7; request 2,495.2 -> 2,514.7 / 2,496.5 -> 2,519.0. Balanced: the talent search's Elemental Devastation +1 for Reverberation ties at 10,000 (-1.8 / -4.3, under the Titans -2.0 / 0.0), knobs unchanged; only the flask moves (tank_fairness-20261111-1). Max survival: talents unchanged (two searches), Healing Stream Totem (waterTotem=2) +87.1 ± 12.0 / +106.7 ± 13.8 on top of the Titans. docs/tank_shaman.md (Re-tuned after the Nov 10 shaman notes).

### tank_rotations-20261104-14: Warden Max threat and Balanced leave Searing Totem and Fire Nova unused; both in the last 60 s gain about 2% and 8%
- severity: high (Max threat +1.9%, Balanced +8%)
- affects: Warden shaman Max threat, Balanced (Max survival unconfirmed)
- found: 2026-11-04 (pass 3), master dc303b0
- evidence: the Warden priority lists end at Stormstrike, with no fire totem and no Fire Nova (tools/tankbench/req/shaman_warden_max_threat.json:221, shaman_warden_balanced.json:271; ui/warden_shaman/apls/level60_{max_threat,balanced}.apl.json). B adds Searing Totem (10438) before the pull, ahead of the water totem; in the fight, Searing Totem recast when down with at least 10 s left, and Fire Nova (408345) after Stormstrike at 40% mana or more, both only while remainingTime <= 60 s. Balanced's B also has finding 15's Mana Spring. Paired, 3k, B minus preset: Max threat +43.2 ± 9.7 (seed 21), +46.4 ± 8.4 (22), +48.4 ± 9.2 (23); Vaelastrasz +144 / +121 / +133, Golemagg, Magmadar and Onyxia +36 to +53, Chromaggus -37 / -34 / -39, Ragnaros -45 / +17 / -45. Balanced +70.5 ± 15.0 / +48.8 ± 13.1 / +76.0 ± 12.8; Vaelastrasz +171 / +143 / +156, Chromaggus +18 / +10 / -2. Max survival +22.6 ± 32.2 / +71.8 ± 36.3, unconfirmed. Without the 60 s gate Chromaggus loses about 100 (Earth Shock short of mana, 16.7 to 13.5 casts) and the gain doesn't confirm at Balanced (+52.4 ± 13.1 / +19.3 ± 13.6); a 40 s gate ties 60 s, 90 s -3.3 ± 3.2. Round 3's rotopt search moved one knob at a time from fireNova=0: fireTotem=1 alone was -18 to -38 inside its noise, and fireNova=1 does nothing without a fire totem, so the pair was never tried. Part of the Vaelastrasz gain is mana spent under his mana regen and given back as threat (mana-gain TPS 29.7 to 57.4), so it rests on fd9538c's mana-gain threat, which docs/tank_druid.md call 6 still lists as unverified; tank_mechanics territory. Sure: high that it scores, medium on the size.
- proposed fix: a rotopt knob that searches fireTotem and fireNova together, with a "last N s" gate (40-90), then a re-search of all three Warden presets. Repro: `abtest -iters 3000 -seed 22 tools/tankbench/req/shaman_warden_max_threat.json $P/w_f1n1g60b_max_threat.json` and `... shaman_warden_balanced.json $P/w_f1n1w1g60b_balanced.json` (P=$AUDIT_WORK/tank_rotations/probe/v; the variant files are scratch, so rebuild B from the lines above).
- needs: worker fix
- fixed: 2026-11-04, 4745ce4 (branch warden-trinket). rotopt's shaman_tank has a `fireLast` knob (fire totem and Fire Nova only in the last N s; the prepull totem still goes down); searched with fireTotem/fireNova together at all three presets (3k s3 screens of gates 0-90 s, Magma and Flametongue, Fire Nova's mana floor), confirmed at 10k on seeds 1 / 2: Searing + Fire Nova at 60 s, Max threat +53.9 ± 4.7 / +47.7 ± 5.0, Balanced (with Mana Spring) +67.7 ± 7.1 / +59.2 ± 6.4, Max survival +59.3 ± 17.7 / +55.7 ± 18.2. All three presets take it (docs/tank_shaman.md, Round 4 A/Bs).

### tank_rotations-20261104-15: Warden Balanced doesn't put Mana Spring down before the pull, as Max threat does
- severity: medium (+1.4%)
- affects: Warden shaman Balanced (Max survival unconfirmed)
- found: 2026-11-04 (pass 3), master dc303b0
- evidence: Max threat's prepull is Lightning Shield -4.5 s, Stoneskin -3 s, Mana Spring -1.5 s, with an in-fight Mana Spring line; Balanced has no Mana Spring (tools/tankbench/req/shaman_warden_balanced.json prepullActions). B = Max threat's prepull and its Mana Spring line. Paired, 3k: +12.7 ± 3.9 (seed 21), +10.6 ± 4.4 (22), +10.8 ± 4.6 (23); Chromaggus +37 / +32 / +43, the rest within ±10. Max survival +8.6 ± 9.8 / +11.0 ± 9.8, unconfirmed. Put down only in the fight: +0.1 ± 16.8 (1k). Round 3's search saw waterTotem=1 at +8.2 / +8.6, inside its noise. Healing Stream instead: +24.2 ± 14.4 / +0.5 ± 14.4, swinging on Broodlord, unsettled. Sure: medium-high.
- proposed fix: waterTotem=1 (Mana Spring before the pull) at Balanced, searched together with finding 14. Repro: `abtest -iters 3000 -seed 22 tools/tankbench/req/shaman_warden_balanced.json $P/w_manaspringpp_balanced.json`.
- needs: worker fix
- fixed: 2026-11-04, 4745ce4 (branch warden-trinket). waterTotem=1 at Balanced, 10k: +9.3 ± 2.3 (seed 1), +10.8 ± 1.8 (seed 2); taken. Max survival +5.3 ± 5.8 / +4.0 ± 5.1, inside its error: not taken.

### tank_rotations-20261104-13: rotopt's -seed overlaps the search's iterations, and the six-boss score's error is understated by about a quarter
- severity: medium (tooling; no preset choice found wrong)
- affects: every tank preset decision made with rotopt, tankbench or abtest
- found: 2026-11-04 (pass 2), master b38ff16
- evidence: the druid worker's report that "-seed has no effect" and that 3k and 10k means differ by 20-40 at the same build. -seed does reach the sim (tools/rotopt/main.go:90,99; tools/rotopt/run.go:210), but iteration i runs on seed RandomSeed+i (sim/core/sim.go:298-299, :428; split kept in sim/core/sim_concurrent.go:42-50), so -seed 2 at 3k replays 2,999 of seed 1's 3,000 iterations (Onyxia, bear: seed 1 1163.3, seed 2 1163.2, seed 1000001 1111.7), and a 10k confirm at one seed re-uses the 3k search's iterations. The 3k-vs-10k gap is sampling luck, not a bias in N: healing needed is the empirical 95% quantile (sim/core/tank_score.go:203-229), SafeDPS and the death floor don't depend on N, and bear Balanced at 30k is 1843.0 against 1844.5 ± 3.9 over 25 independent 1k seeds; seed 1's first 3,000 iterations are +30 (2.7 SD) lucky. Bosses run at one seed share iteration seeds, so their scores correlate (0.11-0.14) and the six-boss mean's SD is about 1.25× what rotopt (tools/rotopt/run.go:119-121, gainNoise) and abtest's scoring_mean assume (bear 19.3 vs 14.9 at 1k). Paired differences are fine: four of round 2's small calls (Shield Wall 17 vs 16 s, Sunder filler 15 vs 30, Bulwark 13 vs 10 without Broodlord, bear in-fight Enrage) keep their sign on 5 disjoint 3k seeds and two 10k seeds, and the reported paired ± covers the seed-to-seed spread. Sure: high. Scratch: $AUDIT_WORK/tank_rotations/noise/.
- proposed fix: (a) derive each iteration's seed from hash(seed, i) instead of seed+i (sim/core/sim.go:428), or step -seed by 1e6, and add -seed to tankbench and abtest; (b) rotopt's confirm and every "re-check at 10k" on a seed disjoint from the search's; (c) give each encounter its own seed offset, or multiply the scoring-mean error by 1.25 for absolute scores; (d) report absolute preset scores at one fixed count (10k or more) and never compare them across seeds or counts without their ±; (e) adopt a change only at |diff| > 2× paired error, confirmed on a second disjoint seed; gains under about 3 at 3k stay ties.
- needs: orchestrator fix
- fixed (a, c): 2026-11-04, 9e01b3e. tankscore.Seed maps -seed s to 1 + (s-1)*1e9 for tankbench, abtest and rotopt's tank runs (seed 1 unchanged, so existing numbers stand; other seeds disjoint below 1e9 iterations; sim.go's global seed+i kept so DPS results don't move); unpaired six-boss mean errors x1.25 in rotopt and abtest; docs/tank_sim.md "Seeds". (b), (d), (e) are practice for the workers: confirm on a different -seed.
- pass 3: (a) and (c) checked: tankscore.Seed gives disjoint seeds (11-14 and 21-23 used this pass), and the round-3 workers confirmed their calls on a second seed (warrior 2, bear 2, Warden 4 and 5), so (b) and (e) were followed. Every round-3 call re-checked on three more disjoint seeds keeps its sign (findings 9, 10, 12, the warrior's Shield Wall). (d) is practice.
- resolved: 2026-11-04, 9e01b3e

### tank_rotations-20261104-12: Bear Max threat's in-fight Enrage under 60 Rage sits at the knob's edge; higher wins a little
- severity: low
- affects: Feral bear Max threat
- found: 2026-11-04 (pass 2), master b38ff16
- evidence: ui/feral_tank_druid/apls/max_threat.apl.json:8, tools/tankbench/req/druid_bear_max_threat.json:128 (`currentRage < 60`); enrageRage's Max is 60 (tools/rotopt/druid_tank.go:61). Under 80 Rage, paired, 3k: +3.0 ± 0.5 (every boss ≥ 0 but Chromaggus -2.9 ± 2.1; Ragnaros +9.0 ± 4.7); 1k: under 70 +4.0 ± 0.7, under 90 +3.8, no condition +3.7, under 40 -21.8. Balanced's 40 holds (60: -8.1 ± 12.0; 20: -23.9 ± 10.3). Sure: high, but small (0.1%).
- proposed fix: raise the knob's Max to 100 (or allow "on cooldown") and re-search Max threat. Repro: `abtest -iters 3000 $P/A_druid_bear_max_threat.json $P/bt_enr80.json` (P=$AUDIT_WORK/tank_rotations/probe).
- needs: worker fix
- fixed: 2026-11-04, ad93b95. enrageRage's Max is 100 (tools/rotopt/druid_tank.go); the knob search on the new engine picks 70, +4.0 ± 0.5 over 60 at 3,000 on the disjoint seed 2 (80 +4.0, 100 +3.9: the same). Max threat's request and UI APL enrage under 70. docs/tank_druid.md, Presets (round 3).
- pass 3: holds. A/Bs against under 70, paired, 3k on seeds 11, 12 and 13: under 60 -3.4 ± 0.4 / -5.3 / -3.9; under 80 +0.5 ± 0.3 / +0.3 / +0.5, and +0.4 ± 0.1 at 10k on seed 14; no condition +0.3 / -0.1 / +0.2. 70 to 100 is a plateau: 80's +0.4 is 0.01% of 2,842, a tie, not worth a re-search.
- resolved: 2026-11-04, ad93b95

### tank_rotations-20261104-10: Warden Balanced loses about 96 by wearing 990015 on cooldown instead of the armor trinket held for the last 30 s
- severity: high (+17% of a 548 score)
- affects: Warden shaman Balanced
- found: 2026-11-04 (pass 2), master b38ff16
- evidence: tools/tankbench/req/shaman_warden_balanced.json trinket slot (990015) and the autocast line (:189; ui/warden_shaman/apls/level60_balanced.apl.json:10). B = 999216 in slot 14, held as in finding 9. Paired, 3k: +95.6 ± 7.3 (Broodlord +372, Onyxia +136, Golemagg +22, Vaelastrasz +18, Chromaggus +14, Magmadar +11; Ragnaros -8 ± 24); without Broodlord about +36, still a win. 1k: hold 25 s +95, 35 s +72. At Max threat the same swap loses -26.3 ± 3.8, so leave Max threat. Sure: medium-high. This is a rotation and gear choice, not the class gap ruled on in standards 40.
- proposed fix: with finding 9's knob, let rotopt choose the armor trinket at Balanced and re-search. Repro: `abtest -iters 3000 $P/A_shaman_warden_balanced.json $P/sb_armt30.json`.
- needs: worker fix
- fixed: 2026-11-04, 6a9dea8. Balanced wears 999216 held for the last 25 s: +98.5 ± 7.3 against 990015 on cooldown (round 2 build); on the final build 990015 loses -112.3 ± 8.1; 25 s over 30 s at 10k seeds 4 and 5 (+16.6 ± 4.2, +8.9 ± 3.2). Max threat keeps 990015 (-12.2 ± 4.2 held). Docs 6c73945.
- pass 3: holds. Balanced, 25 s against: 30 s +2.2 ± 9.2 / -5.0 ± 7.9 / -12.6 ± 7.7 (3k, seeds 11-13), -17.5 ± 4.1 (10k, seed 14; Broodlord -117); 20 s -20.9 / -14.5 / -20.1 (± 6 to 7.5); no hold (autocast) -126.2 / -148.7 / -143.8.
- resolved: 2026-11-04, 6a9dea8

### tank_rotations-20261104-9: Warden Max survival fires its armor trinket on the pull; held for the last 25-30 s it gains about 330
- severity: high (+7.5% of a -4357 score)
- affects: Warden shaman Max survival
- found: 2026-11-04 (pass 2), master b38ff16
- evidence: armor trinket 999216 is used by autocastOtherCooldowns, "trinkets on cooldown" (tools/tankbench/req/shaman_warden_max_survival.json:189, ui/warden_shaman/apls/level60_max_survival.apl.json:10); the template has no hold knob (tools/rotopt/shaman_tank.go:64, :149, :154), though the warrior's got `trinketAt` in round 2. B = an explicit top line for 999216 with the warrior's hold condition, (remainingTime <= 30s) or spellUsesLostByDelay(remainingTime - 30s, minTimeLeft 20s) > 0. Paired, 3k: +328.5 ± 17.0 (Broodlord +1459, Onyxia +284, Chromaggus +125, Golemagg +53, Magmadar +51, Vaelastrasz 0; Ragnaros +78 ± 63); without Broodlord about +92, still a win. Hold scan at 1k: 25 s +350, 30 s +334, 35 s +273, 40 s +186, 45 s +71. Sure: high.
- proposed fix: a `trinketAt` knob in shaman_tank.go like warrior_tank.go's, and a re-search of all three Warden presets (30 s for Max survival). Repro: `abtest -iters 3000 $P/A_shaman_warden_max_survival.json $P/ss_trg30.json`.
- needs: worker fix
- fixed: 2026-11-04, df481a4 (template knob `trinketAt`) and 6a9dea8 (searched: Max survival holds 999216 for the last 25 s, +344.3 ± 15.3 against autocast; 25 s over 30 s at 10k seeds 4 and 5, +29.5 ± 10.2 and +33.2 ± 11.0; docs 6c73945).
- pass 3: holds. Max survival, 25 s against: 30 s -29.3 ± 22.2 / -41.2 ± 19.0 / -15.0 ± 16.5 (3k, seeds 11-13), -34.4 ± 10.0 (10k, seed 14; Broodlord -260); 20 s -73.5 / -73.8 / -48.2 (± 18 to 25); autocast on the pull -359.8 / -398.3 / -353.5. 25 s, which round 3 confirmed only at 10k, now holds on four more disjoint seeds.
- resolved: 2026-11-04, df481a4 and 6a9dea8

### tank_rotations-20261104-1: Bear's Demoralizing Roar takes the pull's first GCD and costs about a tenth of the score
- severity: high
- affects: Feral bear, all three presets
- found: 2026-11-04, master f62bfc74
- evidence: Roar is the first priority line, so it takes the first GCD and 10 Rage ahead of Primal Bite and Lacerate, while SafeDPS is set in the first seconds (tools/rotopt/druid_tank.go:103 appends it above them; ui/feral_tank_druid/apls/*.apl.json:9, max_survival :10; tools/tankbench/req/druid_bear_{balanced,max_threat}.json:141, druid_bear_max_survival.json:164). Moving the line to just below "Lacerate to 5 stacks" (paired, `tools/audit/tank_rotations/abtest`, scoring mean): Balanced +197.5 ± 16.7 (1k; 1855 → ~2053, +10.6%), Max threat +207.8 ± 11.7 (1k), Max survival +176.9 ± 30.0 (3k). Every scoring boss gains (+160 to +244 at Balanced); Ragnaros +128 / +150. Healing needed moves -5 to +29 per boss. Removing Roar wins more (+224) but breaks the 11-02 ruling that the tank applies its own Roar, so it isn't proposed. Roar right after Primal Bite: only +40. Sure: high.
- proposed fix: Roar's line just below the Lacerate keep-up line in all three APLs and requests. Give the template a knob (e.g. `roarAfterLacerate`), since the hard-coded order kept rotopt from finding it. Reproduce B: `tools/audit/tank_rotations/mk_bear.py balanced B.json 'r_=pl.pop(1); pl.insert(3,r_)'` (`pop(2)/insert(4)` for max_survival).
- needs: worker fix
- fixed: 2026-11-04, bde6912 (rotopt knob `roarAfterLacerate`), f0ff977 (all three presets; +218 / +191 / +270 at own weight from the move alone, 1k)
- pass 2: holds. Roar below the Lacerate keep-up line in all three (ui/feral_tank_druid/apls/*.apl.json:11-12); moving it back to the top costs -234.9 ± 8.3 / -212.6 ± 11.6 / -120.3 ± 30.0 (Max threat / Balanced / Max survival, paired, 3k).
- resolved: 2026-11-04, f0ff977

### tank_rotations-20261104-2: Warrior's Shield Wall in the last 12 s is too late; the last 16–18 s wins at Balanced and Max survival
- severity: high
- affects: Protection warrior Balanced, Max survival
- found: 2026-11-04, master f62bfc74
- evidence: line `remainingTime <= 12s` (ui/tank_warrior/apls/level60_{balanced,max_survival}.apl.json:11, tools/tankbench/req/warrior_protection_{balanced,max_survival}.json:162). rotopt's `wallAt` grid is Min 12, Step 12 (tools/rotopt/warrior_tank.go:67), so 13–23 s was never searched (contradicts docs/tank_warrior.md:283-285, "no template knob moves Max survival"). Paired, 3k, scoring mean: 18 s gives Balanced +46.0 ± 7.1 (+1.2%) and Max survival +175.3 ± 19.7 (+11.8%); 16 s gives +37.1 ± 5.8 and +137 ± 16; 20 s +20 / +110; 22 s loses. Vaelastrasz (17 ± 8 s fight) goes the other way: -107 / -283 at 18 s, -56 / -132 at 16 s. Ragnaros +13 / +52 (noise). Max threat at 18 s is -2.4 ± 3.9, so leave it at 12 s.
- proposed fix: 18 s (or 16 s, which costs Vaelastrasz half as much) for Balanced and Max survival, and a finer grid in the template (Min 6, Step 2) with a re-search. Reproduce B: `tools/audit/tank_rotations/mk_warrior.py tools/tankbench/req/warrior_protection_balanced.json B.json setcond 4 '{"cmp":{"lhs":{"remainingTime":{}},"op":"OpLe","rhs":{"const":{"val":"18s"}}}}'`
- needs: worker fix
- fixed: 2026-11-04, 5d9a3aa18 (warrior): Shield Wall in the last 17 s for Balanced and Max survival (+20.7 ± 5.4, +113.2 ± 13.5 paired 3k vs 12 s; Vaelastrasz -112 / -163), Max threat stays 12 s; template grid 1 s (d9e001609).
- pass 2: holds. remainingTime <= 17s (Balanced, Max survival :11), 12 s at Max threat. Paired, 3k, variant minus preset: Balanced 12 s -27.4 ± 6.1, 16 s -8.8 ± 4.2, 18 s -5.6 ± 5.0; Max survival 12 s -89.9 ± 12.8, 16 s -16.2 ± 10.4, 18 s -20.6 ± 11.0. 16 vs 17 s holds on 5 disjoint seeds and at 10k (-5.4, -7.0).
- resolved: 2026-11-04, 5d9a3aa18

### tank_rotations-20261104-4: Warden's Stormstrike sits above Earth Shock, which makes more threat per GCD
- severity: high (Max threat); medium elsewhere
- affects: Warden shaman, all three presets
- found: 2026-11-04, master f62bfc74
- evidence: Earth Shock does about 2,225 threat a cast against Stormstrike's 1,500 (Golemagg, -actions), and with Stormstrike first it waits whenever both are ready. Order hard-coded at tools/rotopt/shaman_tank.go:150; Stormstrike at tools/tankbench/req/shaman_warden_*.json:194/204/208. Swapping them, paired, 3k, scoring mean: Max threat +62.0 ± 16.2 (+2.4%); Balanced +51.2 ± 48.6; Max survival -18.7 ± 148. SafeDPS rises on every scoring boss at all three weights (Vaelastrasz +75, Onyxia +43); the Balanced and Max survival error comes from Broodlord's death floor near 5% (without Broodlord: +67 / +48).
- proposed fix: emit the shock before Stormstrike in the template (swaps lines 12↔13 in level60_max_threat/max_survival, 11↔12 in level60_balanced, and the requests). Confirm Balanced and Max survival with a rotopt -eval first. Reproduce: `tools/audit/tank_rotations/mk_warden.py <preset> swap 'i=[j for j,a in enumerate(pl) if a["action"].get("castSpell",{}).get("spellId",{}).get("spellId")==17364][0]; pl[i],pl[i+1]=pl[i+1],pl[i]'`.
- needs: worker fix
- fixed: 2026-11-04, 952a7a4 (template knob `shockFirst`, default 1) and dd4b82a (the three presets re-searched with it; paired: Max threat +91.6 ± 10.6, Balanced +105.0 ± 12.5, Max survival +129.3 ± 33.1).
- pass 2: holds. Earth Shock above Stormstrike in all three; swapping back costs -99.0 ± 6.1 / -88.1 ± 11.6 / -95.9 ± 34.8 (3k).
- resolved: 2026-11-04, dd4b82a

### tank_rotations-20261104-5: Bear Max survival's Enrage at -3 s loses to Balanced's -1 s
- severity: medium (+46, about 5% of a negative score of -844)
- affects: Feral bear Max survival
- found: 2026-11-04, master f62bfc74
- evidence: prepull shift -4.5 s and Enrage -3 s (tools/tankbench/req/druid_bear_max_survival.json:111, :125), reasoned in docs/tank_druid.md:224 as "so its armor cut ends sooner". Shift -2.5 s and Enrage -1 s, paired, 3k: +45.6 ± 16.6 on top of finding 1, +60.1 ± 17.6 on today's preset. Chromaggus -6 and Magmadar -13 (noise); Ragnaros -50 ± 200.
- proposed fix: shift at -2.5 s and Enrage at -1 s, as Balanced does, and fix the doc's reason. Reproduce: `tools/audit/tank_rotations/mk_bear.py max_survival B.json 'r_=pl.pop(2); pl.insert(4,r_); pre[0]["doAtValue"]["const"]["val"]="-2.5s"; pre[1]["doAtValue"]["const"]["val"]="-1s"'`.
- needs: worker fix
- fixed: 2026-11-04, f0ff977. Confirmed (-1 s beats -3 s by +50.7 ± 16.0, 3k), but the re-search puts Enrage in the fight at every weight, which beats both; the doc's reason is gone with it
- pass 2: holds. Enrage in the fight under 40 Rage (Balanced, Max survival :9); pre-pull -1 s loses by 60 (5 disjoint seeds at 3k: -46 to -69; 10k: -60, -70).
- resolved: 2026-11-04, f0ff977

### tank_rotations-20261104-6: Paladin's on-use trinket waits behind every GCD line
- severity: medium
- affects: Protection paladin, all three presets
- found: 2026-11-04, master f62bfc74
- evidence: `autocastOtherCooldowns` is the last line (ui/protection_paladin/apls/level60_*.apl.json:15, tools/rotopt/paladin_tank.go:117), noted "on a free GCD", but trinket 990716 (+165 Str, 20 s) is off the GCD, so the line only delays it. Moved to the top, paired, 3k: Balanced +13.9 ± 0.6 (+0.5%), Max threat +14.1 ± 0.2, Max survival +13.4 ± 1.8 (+1.1%); mostly Vaelastrasz (+44). Ragnaros -2 to -21.
- proposed fix: move the line to the top, with the note "Trinkets on cooldown from the pull, off the global cooldown." Reproduce: `tools/audit/tank_rotations/mk_paladin.py A.json B.json autocast_top`.
- needs: worker fix
- fixed: 2026-11-04, 86b9631 (the presets; rotopt's template in e9751cc).
- pass 2: holds. autocastOtherCooldowns is line 8 in all three; moving it last costs -12.9 ± 0.2 / -12.3 ± 0.4 / -11.0 ± 1.3 (3k).
- resolved: 2026-11-04, 86b9631

### tank_rotations-20261104-7: Warrior Max threat's Sunder filler at 30 Rage is a little high
- severity: low
- affects: Protection warrior Max threat
- found: 2026-11-04, master f62bfc74
- evidence: priorityList[10] `currentRage >= 30`; `>= 15` gives +3.9 ± 1.1 (3k, paired, every boss ≥ 0, Ragnaros +1.9 ± 10.6). Bloodrage on cooldown gives +1.4 ± 0.5 too (noted only).
- proposed fix: Sunder filler at 15 Rage, if the template is re-searched anyway.
- needs: worker fix
- fixed: 2026-11-04, 5d9a3aa18: Sunder filler at 15 Rage on the re-searched Max threat talents (+6.9 ± 1.6; -0.3 ± 0.8 on the old ones).
- pass 2: holds. currentRage >= 15 (level60_max_threat.apl.json:17); 30 loses -6.9 ± 1.6 (3k), -5.4 to -8.1 on 5 disjoint seeds, -5.7 at 10k.
- resolved: 2026-11-04, 5d9a3aa18

### tank_rotations-20261104-8: Rotation notes that don't say what the line does (standards 31)
- severity: low
- affects: Warden shaman, Protection warrior, Feral bear
- found: 2026-11-04, master f62bfc74
- evidence: (a) Warden's shield line, a Lightning Shield cast, is noted "Water Shield needs the Restoration talent" (tools/rotopt/shaman_tank.go:118, every level60_*.apl.json). (b) Warrior's Defensive Stance line (spell 71) has no note in all three APLs. (c) docs/tank_druid.md:217 says "Enrage at the pull and 1 sec before it", but the APL casts it only before the pull (an in-fight Enrage loses -5.3 ± 1.3). Bear Max survival's Frenzied Regeneration at 100 Rage fires about once, at the pull's Rage peak, not "on cooldown" as its note says (the line itself is right: removing it costs 432).
- proposed fix: (a) "Lightning Shield whenever its orbs are gone: their threat beats the 370 mana." (b) "Defensive Stance kept up: the tank's stance." (c) the doc: "Enrage 1 sec before the pull"; the Frenzied Regeneration note: "at the pull's Rage peak".
- needs: worker fix
- fixed (shaman part, (a)): 2026-11-04, 952a7a4 (the template's shield note; the APLs carry it since af78f8a).
- fixed (warrior part b): 2026-11-04, c588675a6 and 61db5cccb. (a) and (c) are the shaman and druid workers'.
- fixed (bear part): 2026-11-04, bde6912 (Frenzied Regeneration's note: "at the pull's Rage peak"), f0ff977 (the doc's Enrage wording, rewritten with the new presets)
- pass 2: all three parts hold (Warden shield note level60_*.apl.json:8-9; warrior Defensive Stance note balanced/max_survival:19, max_threat:18; bear FR note :8; docs/tank_druid.md:164 labels the pre-pull Enrage as round 1).
- resolved: 2026-11-04, f0ff977
