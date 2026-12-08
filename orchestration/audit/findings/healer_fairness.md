# Findings: healer_fairness

## Open

### healer_fairness-20261207-2: every healer list predates the 12-07 availability rulings: the druid, shaman and paladin were ranked with the "skipped" items held out, while both priests still wear one (Belt of the Archmage)
- severity: medium (an unequal item pool between specs; its DPS-equivalent effect on carry is not measured)
- affects: all five healer specs, tank and raid; `ui/{restoration_druid,restoration_shaman,holy_paladin,healing_priest}/bis`, `tools/healbench/req/*.json`
- found: 2026-12-07, master aae89c250
- evidence: standards 7, 11, 42 and 43, UPDATED 2026-12-07 (fe05dc5b9, 8158e1880), say that a user skip binds only the user's
  character list, and that every spec draws on all Phase 0 gear, enchants and consumables, with the full Arcanums open. The druid
  list was ranked "with no excluded or skipped picks" (1478d1f80, 05:44 UTC), the shaman list on 12-06, and the Holy paladin
  list at 072a86888 / 2e9158975 (09:42-11:01 UTC). All three came before the ruling (11:26 UTC). Their shortlists hold skipped
  items: druid 4 (18405, 22433, 22741, 252486), paladin 6, shaman 9. Both priest requests (12-05 lists) wear 18405, which
  the other three lists could not pick. Ret, Balance and Affliction have already been re-picked under the ruling ("... back"
  commits); no healer list has. Arcanum of Focus (now open) is worn only by the druid. Swapping it onto the head and leg
  Lesser Arcanums of the other seven requests moves their means by -0.003..+0.004 (seed 101, 1,000 it,
  `ref/healer_fairness/arcanum_focus_aae89c2.tsv`), which is noise, so the enchant alone changes no place.
- proposed fix: in the re-rank round of -20261207-1, re-rank all five healer lists under the 12-07 rules (no skips, full
  Phase 0 pool), sync the healbench requests, then regenerate `heal_builds.json`.
- needs: orchestrator fix
- 2026-12-07, master 86100bc47 (pass 49): half done. The priests were re-ranked after the ruling merged into their branch
  (f68f1d4f9, "skipped items count", 11:27 UTC) and still wear 18405, now as the rules allow. The druid, shaman and paladin
  lists are unchanged since pass 48, so they alone are still ranked with the skipped items held out. Open for those three.
- 2026-12-07, work tree on 15b2f29f: still only partly done. The druid list (1478d1f80, 05:44 UTC, `-gear-no-pick 13285,22433`)
  and the Holy paladin list (2e9158975, 11:01 UTC; gear_rerank_paladin_1206.md:185 "Holy's flags were within 0.2, so it was not
  ranked again") were not re-ranked after the skip ruling; the shaman Horde list was re-ranked only on its Five Thunders slots.
  But phase0_check flags no open item above any healer pick (healer noise 1.5% of scoreRef), and the shortlists put the
  skipped items 0.2-0.9 points up, so what's left is within noise. Proposed: close at the next healer re-rank, or now as
  within noise.
- 2026-12-08, master a557c7f2e (pass 50): still open for the druid and the Holy paladin, whose lists are unchanged. The shaman
  lists were re-picked only on the chest (69abf5b5e Alliance, b91b0ccb7 Horde: Tunic of The Five Thunders, tank 1.322 -> 1.328,
  raid 1.587 -> 1.592), not re-ranked on the full pool. Within noise as before; same proposal.

### healer_fairness-20261124-1: the raid role's filler is the DPS report's Frost mage, so its move to Phase 0 gear cut every raid healer's carry 1-3%, unevenly, and put the shaman last
- severity: high (raid shaman 1.390 -> 1.344, second-to-last to last; raid druid 1.385 -> 1.372, last to third)
- affects: every raid healer preset in healbench's raid role (`tools/healbench/req/*_raid.json`); the tank role has no fillers
- found: 2026-11-24, master eceb09019
- evidence: healbench's `-filler` defaults to `tools/dps_report/req/mage__frost.json` (7 copies), and 058a07457 moved that
  request off the synthetic set (996001-...) onto Phase 0 items. Bench at eceb09019 (seed 101, 1,000 it,
  `ref/healer_fairness/bench_eceb090.tsv`): raid Holy 1.432, paladin 1.387, druid 1.372, shaman 1.344. Same binary with
  `-filler` set to a6677362f's mage__frost.json (`ref/healer_fairness/raid_oldfiller_eceb090.tsv`): Holy 1.473, paladin
  1.418, shaman 1.395, druid 1.390, i.e. pass 21's row within 0.005. Per file the shift runs from +0.042 (druid Onyxia) to
  -0.152 (paladin Golemagg); shaman -0.046 mean, Holy -0.041, paladin -0.031, druid -0.018. Why the filler's gear moves
  carry (its health and armor against raid damage, presumably) is not measured. Sure of the cause (one variable, same binary).
- proposed fix: give healbench its own filler request (e.g. `tools/healbench/req/filler_mage.json` on the standards 35
  synthetic set, or whatever set the user rules raid members wear) and make it `-filler`'s default, so DPS report gear
  changes stop moving the healer ranking; then re-bench the raid row. Or rule that the filler should track the report's
  gear, and keep this row.
- ruling (user, 2026-11-25): the raid filler wears Phase 0 gear like the reports, so it tracks the DPS report's
  set. Keep the filler on the report request. The raid row is re-benched when the healer report moves to Phase 0.
- evidence (pass 31, 2026-11-25, master 85691655a, `ref/healer_fairness/bench_8569165.tsv`): with the filler request
  unchanged, the evidence batches (resists, procs, Frost mage rules) lift the raid row unevenly: Holy +0.023, shaman +0.018,
  druid +0.008, paladin +0.004 (tank row +0.001..+0.005). Raid shaman 1.372 now ties the druid 1.370 for third, so "the
  shaman last" no longer holds; the raid row's bottom two stay within noise of each other. Not attributed.
- evidence (pass 33, 2026-11-26, master f9fa79917): the raid druid, whose request didn't change, moved 1.370 -> 1.351
  (golemagg -0.042), matching the third filler item swap healer_rotations logged at ab3fff700 (7829e00f1, two
  items in `mage__frost.json`; its 2026-11-26 update in `findings/healer_rotations.md`). Raid row
  now Holy 1.440, druid 1.351, shaman 1.348, paladin 1.343 (the last three on their Phase 0 lists except the druid).
- evidence (pass 45, 2026-12-06, master 6069ef8be): the mage Phase 0 re-rank (3289048df, 9 filler slots) cuts the raid row
  again, Holy -0.121, druid -0.134, shaman -0.122, paladin -0.111 (now 1.703 / 1.605 / 1.586 / 1.570, order unchanged); the
  old filler on the same binary restores pass 43's cells exactly. Page staleness is -20261206-1.

### healer_fairness-20261115-1: Wild Growth's doubled tick (0.033 -> 0.066) lowers the raid druid's carry, 1.414 -> 1.392, from third to last; the preset isn't re-tuned for it
- severity: high (the raid druid drops from third to last in the raid role, 0.020 behind the shaman's 1.412)
- affects: Restoration druid raid preset (`tools/healbench/req/druid_restoration_raid.json`, and its `ui/` twin); the tank preset casts no Wild Growth
- found: 2026-11-15, master 25ce81de7
- evidence: `sim/druid/healing.go:175` `WildGrowthTickCoefficient` 0.033 -> 0.066 (client 70938, update_1115). Full bench
  (seed 101, 1,000 it, `ref/healer_fairness/bench_25ce81d.tsv`): the 56 other cells identical to `bench_71562a8.tsv`; the raid druid's
  7 move to Onyxia .991 -> .944, Brood .924 -> .911, Chrom 1.094 -> 1.107, Golemagg 2.630 -> 2.634, Magmadar 1.829 -> 1.839,
  Ragnaros 1.278 -> 1.264, Vaelastrasz 1.152 -> 1.048. Paired against a 0.033 build of the same master (scratch worktree),
  Vaelastrasz -0.104 / -0.119 / -0.114 on seeds 101 / 202 / 303 (overheal 46% -> 48%); Onyxia -0.047 / -0.038 / +0.003.
  A stronger heal costing carry points at the preset: its Wild Growth line is gated on the most hurt missing at least
  `spellExpectedHealing(Wild Growth)`, which doubled with the coefficient. Screen (seed 101, 1,000 it, `screen.sh`): that
  gate at 0.5x (the old threshold) gives mean 1.394 (Vael 1.210, best yet, but Golemagg 2.458, Magmadar 1.793); at 0.25x 1.341.
  So the gate alone doesn't recover it: the file decides, and the rotation needs a real re-tune (also Nature's Swiftness,
  Swiftmend and the Regrowth lines' order around a Wild Growth worth twice as much).
- proposed fix: re-tune the raid druid preset for the 0.066 Wild Growth (healer_rotations / rotopt), at least the Wild Growth
  gate per role-length and its place against Regrowth and Healing Touch; also try a Wild Growth line in the tank preset
  (the tank's party takes it). Re-bench both druid presets after.
- needs: worker fix
- 2026-11-18, master a6677362f (pass 21): still open; after 7199c8f9c (healers react on time) the raid druid is
  1.385, last, 0.005 behind the shaman's 1.390 (`ref/healer_fairness/bench_a667736.tsv`).
- 2026-11-24, master eceb09019 (pass 28): still not re-tuned. With the Phase 0 filler (-20261124-1) the raid druid is
  1.372, third, ahead of the shaman's 1.344; with the old filler 1.390, last again behind the shaman's 1.395.
- 2026-11-27, master 5ab589d85 (pass 35): still not re-tuned; on its Phase 0 list the raid druid is 1.340, last, inside noise of the paladin 1.343 and shaman 1.346.


### healer_fairness-20261104-4: the boss files' raidHealing has no healing by class, so the sim's healer ranking can't be checked against the logs
- severity: low (blocks a check; moves no number)
- affects: the pass's step 2 for every healer
- found: 2026-11-04, master c8f5858bd
- evidence: `jq '.raidHealing' tools/encounters/<boss>.json` holds `healerClasses` (mean count a kill), `hpsEachHealer`
  (one median for all healers, with overheal), `raidHps`, `hpsOnTanks`, `hpsOnOthers`, nothing by class
  (`tools/encounters/raid_from_logs.py:144-158`); the mined `tools/encounters/logs/anniversary_*_raid.json` keep
  the same. Composition over the 7 files: priest 5.11, shaman 3.00, paladin 1.69, druid 1.21 of 11.
- proposed fix: have `wclcli.py raid` (tools/warcraftlogs/wclcli.py) keep effective HPS and tank share by healer
  class (median per player), re-mine, and store it in `raidHealing.byClass`.
- needs: orchestrator fix

## Resolved

### healer_fairness-20261206-1: the page's raid healer carry predates the Frost mage filler's Phase 0 re-rank, which cut every raid healer 0.11-0.13
- severity: medium (the page's raid carries are 6-7% high; the raid order is unchanged)
- affects: `ui/dps_report/data/heal_builds.json`, raid role (Holy priest, druid, shaman, paladin); the tank row is unchanged
- found: 2026-12-06, master 6069ef8be
- evidence: 3289048df re-geared `tools/dps_report/req/mage__frost.json` (the raid role's 7 fillers, ruling on -20261124-1)
  with the re-ranked Phase 0 list (9 slots). Full bench (seed 101, 1,000 it, `tools/audit/healer_rotations/baseline.sh`,
  `ref/healer_fairness/bench_6069ef8.tsv` against `bench_001cdfc.tsv`): all 35 tank cells identical; raid Holy 1.824 -> 1.703,
  druid 1.739 -> 1.605, shaman 1.708 -> 1.586, paladin 1.681 -> 1.570, every one of the 28 raid cells down (-0.058..-0.225).
  Same binary with `-filler` set to fec6eefac's mage__frost.json gives the raid shaman Onyxia 1.226 and Golemagg 3.023,
  pass 43's cells exactly, so the filler is the whole shift. The page still shows 1.8244 / 1.739 / 1.708 / 1.6811.
- proposed fix: regenerate the healer rows of the report (`heal_builds.json`) on master, as the ruling on -20261124-1 expects
  whenever the filler's gear moves.
- needs: orchestrator fix
- 2026-12-06, master ba4bd132d (pass 46): still open; `heal_builds.json` unchanged (raid 1.8244 / 1.739 / 1.708 / 1.6811),
  bench raid row unchanged (1.703 / 1.605 / 1.586 / 1.570, `bench_ba4bd13.tsv`). The tank paladin is now 1.299 (page 1.2976).
- 2026-12-07, master d20ea619b (pass 47): still open and wider; `heal_builds.json` unchanged since a1409d3ca, while the
  druid and shaman re-gear (-20261207-1) moved their bench rows too: tank druid 1.326 (page 1.3111), tank shaman 1.322
  (page 1.2997), raid 1.703 / 1.591 / 1.587 / 1.570 (page 1.8244 / 1.739 / 1.708 / 1.6811). `bench_d20ea61.tsv`.
- 2026-12-07, master aae89c250 (pass 48): still open. `heal_builds.json` is unchanged since a1409d3ca. The paladin re-gear
  adds to the gap: tank 1.318 (page 1.2976), raid 1.583 (page 1.6811). `bench_aae89c2.tsv`.
- 2026-12-07, master 86100bc47 (pass 49): still open; `heal_builds.json` unchanged. Bench now tank Disc 1.341, druid 1.326,
  shaman 1.322, paladin 1.318, Holy 1.316; raid Holy 1.701, druid 1.591, shaman 1.587, paladin 1.583.
- 2026-12-07, work tree on 15b2f29f (uncommitted publish run 20261207-15b2f29): fixed in the publish. `heal_builds.json` now
  reads tank Disc 1.3406, druid 1.3256, shaman 1.3224, paladin 1.3176, Holy 1.3159; raid Holy 1.7011, druid 1.5906, shaman
  1.5867, paladin 1.5831, pass 49's bench row to the third decimal, and every build's page gear equals its request. Move to
  Resolved when the publish lands on master.
- resolved: 2026-12-08, f2b608d0e (publish run 20261207-15b2f29; de5ff48e7 re-simmed the shaman). Pass 50, master a557c7f2e:
  `heal_builds.json` equals the bench to the fourth decimal in all nine rows (`bench_a557c7f.tsv`).


### healer_fairness-20261207-1: the Restoration druid and shaman wear the 1206 re-rank (item pool and shortlist) while the Holy paladin and both priests keep their 12-05 lists, and that alone reorders tank healers 2-4
- severity: high (moves specs' places: tank Holy priest 2nd -> 4th, druid 3rd -> 2nd, shaman 4th -> 3rd; margins 0.004-0.012)
- affects: tank and raid roles, all five healer specs; `tools/healbench/req/*.json`, `ui/dps_report/data/heal_builds.json`
- found: 2026-12-07, master d20ea619b
- evidence: 1478d1f80 / 8b99af933 / 9b910ab67 re-ranked the Restoration druid and shaman Phase 0 lists on the item pool and
  shortlist and put them in their healbench requests (each request equals its gear set); `ui/holy_paladin/bis` and
  `ui/healing_priest/bis` were last touched at 0c9658322 (12-05), so those three specs are not re-ranked under the same
  method (standards 43: same pool and rules). No sim code, boss file, filler or tank request changed in 3d9be5f2b..d20ea619b.
  Bench (seed 101, 1,000 it, `ref/healer_fairness/bench_d20ea61.tsv`; the 35 cells of unchanged requests re-ran identical):
  tank druid 1.311 -> 1.326, tank shaman 1.300 -> 1.322 (Chromaggus +0.088), raid druid 1.605 -> 1.591, raid shaman
  1.586 -> 1.587. Tank row now Disc 1.341, druid 1.326, shaman 1.322, Holy priest 1.314, paladin 1.299. Whether the
  paladin and priests would gain as much from the same re-rank is not measured (it is a gear search, not a pass job).
- proposed fix: run the same re-rank (item pool and shortlist, report score) for the Holy paladin, Holy priest and
  Discipline priest, put the lists in their healbench requests, then regenerate the healer rows of `heal_builds.json`.
  Until then the page should not present tank places 2-4 as settled.
- needs: orchestrator fix
- 2026-12-07, master aae89c250 (pass 48): partly done. The Holy paladin now wears its re-ranked list (072a86888, 2e9158975;
  each request equals its gear set). Tank 1.299 -> 1.318 (every cell +0.010..+0.030), raid 1.570 -> 1.583. The tank row is
  now Disc 1.341, druid 1.326, shaman 1.322, paladin 1.318, Holy priest 1.314, so places 2-5 lie within 0.012. Both priests
  are still on their 12-05 lists. The three re-ranked lists also predate the 12-07 skip ruling (-20261207-2).
  `bench_aae89c2.tsv`.
- 2026-12-07, master 86100bc47 (pass 49): both priests now wear lists re-ranked on the shortlist process (e6ce6f1f0,
  11148d47d, 1235c99bb; each request equals its gear set), so all five specs share the method. Same picks as before but Greater
  Stats on the Disc chest, Greater Defense on the Holy back and the Holy wand; tank Disc 1.341 -> 1.341, Holy 1.314 -> 1.316, raid
  Holy 1.703 -> 1.701 (cells -0.011..+0.011, noise). Tank row: Disc 1.341, druid 1.326, shaman 1.322, paladin 1.318, Holy
  priest 1.316. `bench_86100bc.tsv`.
- resolved: 2026-12-07, 1235c99bb (merged at 86100bc47)

### healer_fairness-20261203-1: the page's healer ranking predates the Dec 1 hotfixes (15 health per Stamina), which reorder both roles
- severity: medium (the page shows the wrong order: tank shaman first, now fourth; raid paladin second, now last)
- affects: `ui/dps_report/data/heal_builds.json` (regenerated 4f9d0c887, 2026-12-03 04:17, before 5a5032f09 merged 08ddfa19d at 17:29)
- found: 2026-12-03, master 39c0f8df0
- evidence: 08ddfa19d (Stamina gives 15 health above 20, players only; +25% healing potions) raises every target's health, so
  carry grows unevenly. Bench (seed 101, 1,000 it, `screen.sh`, `ref/healer_fairness/bench_39c0f8d.tsv` against
  `bench_1a6cd9c.tsv`): tank Disc 1.202 -> 1.341, Holy 1.166 -> 1.314, druid 1.156 -> 1.311, shaman 1.168 -> 1.299, paladin
  1.066 -> 1.232; raid Holy 1.440 -> 1.838, druid 1.340 -> 1.726, shaman 1.341 -> 1.720, paladin 1.343 -> 1.667. The tank row on
  a healbench built at 5a5032f09^1 is pass 38's in every cell (`ref/healer_fairness/tank_pre08ddfa1.tsv`), so the hotfix merge is
  the whole shift (Genesis on Tranquility, Fengus' Ferocity, Chastise and the shaman Clearcasting change reach no healer
  request). The page's ranks: tank shaman 1, Disc 2, Holy 3, druid 4, paladin 5; raid Holy 1, paladin 2, druid 3, shaman 4.
  Sure of the measured order changes for paladin raid (0.053 behind the shaman) and tank shaman (0.012 behind the druid,
  near noise); tank Holy / druid / shaman stay within 0.015.
- proposed fix: regenerate the healer part of the DPS Report on master (regenerate-dps-report) and deploy.
- needs: orchestrator fix
- resolved: 2026-12-04, master 6107065cd1. The Healing mode was re-simmed whole (every preset and race row) and deployed; the published carry matches this finding's bench in every preset (tank Disc 1.341, Holy 1.314, druid 1.311, shaman 1.299, paladin 1.232; raid Holy 1.838, druid 1.726, shaman 1.720, paladin 1.667), so the page shows the new order.

### healer_fairness-20261127-1: the Holy paladin and Restoration shaman healbench requests still wear the Armaments of Battle rewards their gear sets dropped
- severity: medium (items not in Forever on two benched presets; the shipped sets measure tank paladin +0.006, tank shaman +0.005, raid paladin 0.000, raid shaman -0.002, no rank change)
- affects: `tools/healbench/req/paladin_holy{,_raid}.json`, `tools/healbench/req/shaman_restoration{,_raid}.json`, and the healer ranking the DPS Report shows from them
- found: 2026-11-27, master 34994816e
- evidence: 6bd2d60a2 took the 9 Armaments of Battle rewards out of the Phase 0 lists (not in Forever, 287da91d) and changed
  `ui/holy_paladin/gear_sets/level60_phase0_paladin_holy.gear.json` (head 22689 -> 14140 with enchant 1505 -> 1503, trinket
  22678 -> 272438) and `ui/restoration_shaman/gear_sets/level60_phase0_shaman_restoration.gear.json` (finger Band of Piety
  22681 -> 16058), but not the healbench requests: their `.raid.parties[0].players[0].equipment.items` still equal the
  f9fa79917 gear sets item for item (22689, 22678, 22681). Bench with the requests' items replaced by the current gear
  sets (seed 101, 1,000 it, `screen.sh`, `ref/healer_fairness/reqsync_3499481.tsv` against `bench_3499481.tsv`): tank paladin
  1.100 -> 1.106, tank shaman 1.201 -> 1.206, raid paladin 1.343 -> 1.343, raid shaman 1.348 -> 1.346; largest cell +0.028
  (paladin Golemagg tank). The same stale ids sit in 15 DPS report requests (Balance, Elemental, the warlocks), outside this pass.
- proposed fix: copy each gear set's items into its two healbench requests (as 7371cc06e did) and re-bench; consider a
  check that a healbench request's equipment equals its preset's gear set.
- needs: worker fix
- resolved: 2026-11-27, d74a53261 (the four requests now equal their gear sets item for item; bench at 5ab589d85 matches `reqsync_3499481.tsv` in every cell: tank paladin 1.106, tank shaman 1.206, raid paladin 1.343, raid shaman 1.346; `ref/healer_fairness/bench_5ab589d.tsv`)


### healer_fairness-20261126-1: the Restoration druid alone still wears its synthetic set, ranks first tank healer on it, and the page's changes entry says it wears Phase 0 gear
- severity: high (a spec's place in the ranking: tank druid first by 0.027, raid druid first of a three-way tie)
- affects: Restoration druid, both presets (`tools/healbench/req/druid_restoration{,_raid}.json`), and the healer ranking the DPS Report shows
- found: 2026-11-26, master f9fa79917
- evidence: the other 7 requests moved to their Phase 0 lists (equipment only; consumables, buffs, race, professions
  byte-identical to 2af970d74 once `.equipment` is dropped); both druid requests keep 15 synthetic ids (990401-...).
  Bench (seed 101, 1,000 it, `screen.sh`, `ref/healer_fairness/bench_f9fa799.tsv`) against pass 31: tank shaman 1.276 ->
  1.201, Holy 1.267 -> 1.194, Disc 1.266 -> 1.228, paladin 1.151 -> 1.100, druid 1.255 -> 1.255 (unchanged), so the druid
  goes from fourth to first; raid druid 1.351, shaman 1.348, paladin 1.343 (Holy 1.440). Every Phase 0 list cost its spec
  0.038-0.075 tank carry, so the druid's lead is very likely the gear, not the class (estimate: the druid's own list isn't
  built, so not measured). Standards 43 lets a spec keep its synthetic set until its list lands "and the page says so".
  The page doesn't: `ui/dps_report/data/heal_builds.json` gives druid__restoration `rank: 1` with no note, and
  `ui/dps_report/data/changes.json`'s entry "Healing presets now wear real Phase 0 gear instead of synthetic gear" lists
  Restoration Druid among the specs that "now wear gear you can get at level 60" (the gear table does show "Restoration
  Druid Synthetic" item names).
- proposed fix: land the druid's Phase 0 list (row `druid_restoration` in `tools/rotopt/phase0_specs.json`) and re-bench;
  until then drop the druid from that changes entry and mark its two rows on the page as synthetic gear, not comparable
  (or unranked).
- needs: worker fix (the list), orchestrator fix (the page note)
- resolved: 2026-11-27, eef393de0 (druid_restoration Phase 0 gear set, worn by both healbench requests; equipment only, the rest byte-identical) and 12fba196b (page republished, no synthetic item names left in `heal_builds.json`). On its list the druid falls 1.255 -> 1.188, first to fourth tank healer; raid 1.351 -> 1.340, last of a three-way tie (`ref/healer_fairness/bench_5ab589d.tsv`). The estimate that its lead was the gear holds.

### healer_fairness-20261112-1: the Holy priest raid preset keeps Inspiration, dead in the raid role, instead of Twilight Focus; every other raid preset takes its pushback talent
- severity: high (+0.021 mean raid carry, 1.5%; widens the Holy priest's raid lead from +0.026 to +0.047)
- affects: Holy priest raid healer (`tools/healbench/req/priest_holy_raid.json`, the ui preset it comes from); the tank preset is right
- found: 2026-11-12, master 4fb90c298
- evidence: both Holy presets use `00500503113-03505103030121531` (Inspiration 3/3, Twilight Focus 0/3). Inspiration
  (+25% armor after a heal crit) only matters on a tank, and the raid role has none; Twilight Focus (70% chance not to
  lose cast time when damaged) is the priest's pushback talent, the one the shaman raid preset takes (Healing Focus 3
  for Ancestral Healing 3), the paladin (Spiritual Focus 5) and the druid (Nature's Focus 5). One-point swap
  `00500503113-33505100030121531` (Twilight Focus 3, Inspiration 0; row gates unchanged), healbench -role raid -carry,
  1,000 it, paired seeds: seed 101 1.440 -> 1.461 (Vaelastrasz 1.125 -> 1.262, the rest -0.017 to +0.012), seed 202
  1.449 -> 1.469 (Vaelastrasz 1.123 -> 1.263). The same swap in the tank role costs 0.073 (1.278 -> 1.205), so only the
  raid preset should change. Counter-check: the shaman raid preset with Ancestral Healing back for Healing Focus loses
  0.039 (Vaelastrasz -0.156), so pushback is what Vaelastrasz's raid-wide fire damage rewards. Rows in
  `ref/healer_fairness/screen_4fb90c2.tsv` (holy_raid_TF, sham_raid_AH, holy_tank_TF); helper
  `tools/audit/healer_fairness/screen.sh`. Sure (two seeds, one file carries it, the mechanism is clear).
- proposed fix: give the Holy priest raid preset `00500503113-33505100030121531` (ui preset and req), keep the tank
  preset's string; re-bench the raid column.
- needs: worker fix
- resolved: 2026-11-12 (the Holy priest raid preset takes `00500503113-33505100030121531`: TalentsHolyRaid in
  ui/healing_priest/presets.ts on the Holy raid healer build, tools/healbench/req/priest_holy_raid.json, the
  priest_tuning `holy_raid` talents; the tank preset keeps Inspiration). Re-benched, 1,000 it, seed 101: raid mean
  1.440 -> 1.461 (Onyxia 0.988, Broodlord 0.906, Chromaggus 1.065, Golemagg 2.607, Magmadar 2.062, Ragnaros 1.340,
  Vaelastrasz 1.262), first; seed 202 1.449 -> 1.469 (the finding's pair). Rows in
  `ref/healer_fairness/retune_25f65da_s101.tsv`.

### healer_fairness-20261104-5: the Holy paladin raid preset's Holy Light lines cost it 0.025 carry; a Flash of Light raid paladin is first, not third
- severity: high (+0.025 mean raid carry, 1.8%; the paladin goes from 1.413, third, to 1.438, level with the Holy priest and druid at 1.437)
- affects: Holy paladin raid healer (tools/healbench/req/paladin_holy_raid.json and the ui preset it comes from)
- found: 2026-11-04, master 0facd9428
- evidence: healbench -role raid -carry, 1,000 iterations, all 7 files, paired seeds (same seed for every variant):
  the tank preset (paladin_holy.json) in the raid role 1.034 .904 1.121 2.695 1.954 1.331 1.027 (mean 1.438) against
  the raid preset 0.984 .905 1.081 2.699 1.918 1.301 1.002 (1.413); up on 6 of 7, Golemagg -0.004. In the raid role
  the bench has no tank, so the tank preset's Holy Light and Oath of Light lines (target Tank 0) never fire: removing
  its Holy Light lines leaves every cell unchanged (1.438), and adding its Oath of Light line to the raid preset
  changes nothing (1.413). What runs is Lay on Hands, Holy Shock, Flash of Light under 35% and Flash of Light 6 at the
  most hurt at its 0.7x gate. The raid preset with its Holy Light 9/8 and Divine Favor lines removed: 1.426 (+0.013;
  the rest is the Flash of Light lines' gate). Mana is no limit either way (about 7,900 of the pool left at carry, no
  OOM). Answers open question 4 of orchestration/fairness_healers.md (pass 1 saw +0.017 on 3 files at 500 it).
  Variant requests were built with jq/python from the two presets; rows in `ref/healer_fairness/bench_0facd94.tsv`
  (healers paladin_holy in role raid, paladin_holy_raid_nohl, paladin_holy_tank_nohl, paladin_holy_tank_mosthurt).
  Sure of the direction (paired seeds, 6 of 7 files); the best raid APL itself is not searched.
- proposed fix: re-tune the raid preset with Holy Light 9/8 and Divine Favor dropped or gated far higher, and Flash
  of Light 6 at the most hurt at 0.7x (as the tank preset's); the healer_rotations auditor can search the best. Then
  re-bench H3's raid column.
- needs: worker fix
- 2026-11-12, master 4fb90c298, still open on the new consumables: the tank preset's APL in the raid role with the raid
  preset's Lesser Mana Oil 1.424 against the raid preset's 1.400 (+0.024, 1,000 it, seed 101; Onyxia +0.033,
  Broodlord +0.011, Chromaggus +0.044, Golemagg +0.016, Magmadar +0.019, Ragnaros -0.031, Vaelastrasz +0.076); the
  raid preset with its Holy Light 9/8 and Divine Favor lines dropped 1.403 (+0.003). A Flash of Light raid paladin
  would be second (1.424), ahead of the druid's 1.414.
- resolved: 2026-11-12 (the raid preset is a Flash of Light healer: no Holy Light or Divine Favor line; Lay on
  Hands under 10%, Holy Shock under 50%, Flash of Light 6 under 35%, Flash of Light 6 and 4 at the most hurt at
  0.7x of their Expected Healing; ROLE_DEFAULTS raid in orchestration/tools/healers/paladin_holy_requests.py,
  which now also reproduces the shipped requests: the tank's 0.7x gate and the raid's Lesser Mana Oil were
  knobs it had lost). Healbench -role raid -carry, 1,000 it, 7 files: 1.400 -> 1.430 (seed 101), 1.402 -> 1.429
  (seed 202); Flash of Light 6 alone at 0.7x 1.424 / 1.430, 6, 5 and 4 1.430 / 1.430 (a tie, the preset binds
  two ranks); 13 other variants (gates 0.6/0.8x, ranks 6+5, 6+3, 4 alone, Holy Shock at 60/70% or as a filler,
  Divine Favor under 35/50%, Concentration Aura, no Lay on Hands) at or below 1.425 (docs/healing_paladin.md,
  Raid healer). Seed 101 by file: Onyxia +0.041, Broodlord +0.012, Chromaggus +0.059, Golemagg +0.018, Magmadar
  +0.011, Ragnaros -0.007, Vaelastrasz +0.078. Onyxia at 300 s: 7,559 mana left at carry, no OOM. The raid
  paladin is now second (1.430), behind the Holy priest (1.461), ahead of the druid (1.414) and shaman (1.412).
  Rows in `ref/healer_fairness/retune_25f65da_s101.tsv` and `_s202.tsv`.

### healer_fairness-20261111-1: Nature's Swiftness now goes on Wild Growth in the druid raid preset; raid druid falls from first (1.437) to last (1.391)
- severity: high (mean raid carry -0.046, -3.2%; the druid goes from level first to fourth, behind the shaman's 1.395)
- affects: Restoration druid raid preset (`tools/healbench/req/druid_restoration_raid.json`); the tank preset is unchanged (identical rows on Broodlord and Vaelastrasz)
- found: 2026-11-11, master 707ae92cc5
- evidence: 9628e85b6 adds Wild Growth to Nature's Swiftness's spells (hotfix 113885, sim/druid/healing.go:756). The raid
  preset fires NS from `autocastOtherCooldowns` (line 1 of its APL, "...and Nature's Swiftness"), and its Wild Growth line
  (APL notes "Wild Growth at the most hurt") sits above the Healing Touch lines, so NS is now spent on a Wild Growth cast
  instead of a Healing Touch. healbench -role raid -carry, 1,000 it, carry old (bench_9ba00c2.tsv) -> new: Onyxia 0.997 -> 0.943,
  Broodlord 0.920 -> 0.906, Chromaggus 1.109 -> 1.092, Golemagg 2.660 -> 2.658, Magmadar 2.002 -> 1.818, Ragnaros 1.270 -> 1.240,
  Vaelastrasz 1.102 -> 1.079; mean 1.437 -> 1.391. HPS rises (Magmadar 800 -> 903) but overheal too (74.7% -> 78.1%).
  Attribution sure: healbench built from 707ae92cc5 with only that healing.go hunk reverted gives the baseline exactly
  (Magmadar 2.002, Onyxia 0.997). Holy priest, shaman and the druid tank preset match the baseline (dot.go's change reaches no HoT here).
- proposed fix: in the druid raid APL, take NS out of the autocast and cast it explicitly right before a Healing Touch line
  (e.g. castSpell NS gated on the HT 11 condition), or gate Wild Growth on NS not being active. Re-bench the raid column
  after; expect the druid back near 1.437. Whether NS on Wild Growth ever pays (instant party HoT on a spike) is the
  healer_rotations pass's to measure.
- needs: worker fix (healer_rotations)
- resolved: 2026-11-12, e05135ad3 (NS on its own line in both druid presets: an instant Regrowth under 45% in the raid,
  an instant Healing Touch 11 under 60% on the tank; Subtlety 2 -> Heart of the Wild 2). 1,000 it, own lengths: raid
  1.391 -> 1.438 (first, level with the Holy priest's 1.437), tank 1.235 -> 1.273 (first, Holy priest 1.262). Other
  healers' rows unchanged (no sim change outside a comment). The shaman raid preset still leaves its Nature's
  Swiftness (16188) to the autocast, as the druid's did; whether a held NS pays there too is the healer_rotations
  pass's to measure.

### healer_fairness-20261104-1: the tank-role bench has no raid, so Prayer of Mending ping-pongs between the tank and the priest
- severity: high (Holy priest tank carry -0.085 mean, -0.177 on Magmadar, once fixed; the priest's lead over the shaman goes from +0.135 to +0.05)
- affects: Holy priest tank healer (the Discipline preset casts no PoM); every tank-role ranking in docs/healing_sim.md H3
- found: 2026-11-04, master a1b1163d2 (tank role unchanged on c8f5858bd: priest_holy Magmadar re-run there)
- evidence: `tools/healbench/main.go:226-228` sets fillers to 0 in `-role tank`, so the raid holds only the tanks and
  the one healer. PoM's jump (`sim/priest/healing.go:594-613`) picks any other living player without PoM, so it can
  only go to the tank or the priest; Holy Binding's self-heal (`sim/priest/healing_talents.go:168-169`) sets the charge
  off on the priest at once through `OnHealTaken` (`healing.go:570-574`) and it jumps straight back. At carried damage
  on Magmadar the tank gets about 3 PoM heals a cast (all 5 charges: tank, priest, tank, priest, tank); with 7 idle
  fillers in the raid, 1. PoM's own model matches client and tooltip (5 charges, 10 s cd, 0.429, 390 mana).
  With 7 idle fillers in tank role (healbench overlay, 1,000 iterations, all 7 files, paired seeds):
  Holy priest -.016 -.061 -.088 -.118 -.177 -.043 -.092 (Ony, Brood, Chrom, Golem, Mag, Rag, Vael), mean 1.231 to 1.146;
  shaman +0.003, paladin +0.010, druid -0.004 (noise). With fillers, dropping PoM from the rotation moves the priest
  +0.007: PoM is worth about nothing on a tank healer once it can't bounce back. Sure (reproduced on every file).
  The overlay is `ref/healer_fairness/tank_fillers_overlay.diff` (env `HB_TANK_FILLERS=1`); the deltas are in
  `ref/healer_fairness/attribution_a1b1163.tsv`. Tank columns on c8f5858bd moved by at most 0.05 against a1b1163d2
  (`ref/healer_fairness/tank_c8f5858.tsv`), so the measurement stands.
- proposed fix: in `-role tank`, keep the fillers (or a few idle raid members) in the raid, taking no raid damage and
  not counted in the score; or keep PoM from jumping to healers in a tank bench. Then re-bench the tank columns of H3.
- needs: orchestrator fix
- resolved: 2026-11-04, 7b6623f27 (healbench: the tank role keeps the raid, idle). Re-benched on 0facd9428: the Holy priest tank lead over the shaman is +0.020 (1.262 against 1.242).

### healer_fairness-20261104-2: the shared "missing at least the heal's Expected Healing" gate holds back the shaman, paladin and druid tank presets
- severity: medium (shaman +0.026 mean carry, paladin +0.018, druid +0.011, priest +0.005; no rank changes)
- affects: tank-healer presets of all four classes (tools/healbench/req/*.json, the ui presets they come from)
- found: 2026-11-04, master a1b1163d2
- evidence: every tank APL casts its main heal on the tank only when it misses at least 100% (druid 90%) of the
  heal's Expected Healing. Lowering it, 1,000 iterations, all 7 files: shaman 0.8x plus Lesser Healing Wave gate 0
  +.034 +.022 +.026 +.021 +.046 +.013 +.023 (mean +0.026; 0.8x alone +0.020, 0.6x +0.022); paladin 0.6x +0.018,
  0.8x +0.013; druid 0.8x +0.011; priest 0.8x +0.003, 0.6x +0.005. None of them is mana-bound at its carry (39-89%
  mana left at the end; mana gates at 0 change nothing), so a heal held for a bigger hole is throughput lost.
  The gate costs the slow-heal classes more than the priest, which is part of the priest's lead (about 0.02).
- proposed fix: re-tune each tank preset's gate (0.6-0.8x) in its class's preset and request; the healer_rotations
  auditor can confirm the best per class.
- needs: worker fix
- resolved: 2026-11-04, 324d64834 (shaman 0.6x), 0b15937a8 (paladin 0.7x), a7d9b57ef (priest 0.8x/0.5x), bc8e5473b (druid 0.8x/0.7x); the workers measured each against the old gate on all 7 files.

### healer_fairness-20261104-3: the Holy priest preset's slot 16 is a budgeted synthetic wand, the others' a stat-less relic; its Power Infusion line never fires
- severity: low (wand -0.003 carry mean when removed; Power Infusion 0)
- affects: Holy and Discipline priest presets
- found: 2026-11-04, master a1b1163d2
- evidence: 990514 (+6 Int, +10 SP, +15 healing, about 21 weighted points, +2.4% of the 902 budget) sits on top of the
  set, while the shaman, paladin and druid carry real relics with no budgeted stats (249398, 272436, 279250); the
  four armor budgets are 901-903 without slot 16 (standards 1b, 35). `priest_holy.json`'s APL has a Power Infusion
  action, but the talents `00500503113-03505103030121531` don't take Power Infusion, so it never casts.
- proposed fix: count the wand inside the 902 budget (or give it no stats), and drop the dead Power Infusion line
  (or take the talent if it gains).
- needs: worker fix
- resolved: 2026-11-04, dda14db65 (990514 carries no stats; Power Infusion line dropped).
