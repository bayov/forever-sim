# Healer fairness pass 42 (2026-12-05, master dcd34ff4c)

Result: quiet. Re-benched all 63 cells (healbench at dcd34ff4c, `--tags=with_db`, `screen.sh`, seed 101, 1,000
iterations): `ref/healer_fairness/bench_dcd34ff.tsv`. Only the 14 Holy paladin cells moved; the other 49 are identical
to `bench_fb177b9.tsv`. Both rankings unchanged. Still open: -20261124-1, -20261115-1, -20261104-4.

| File(s) in b15ab7057..dcd34ff4c (class tuning, Dec 4/7) | Change | Reaches a healer? |
|---|---|---|
| `sim/paladin/holy_shock.go` | Holy Shock base heal x1.2 | yes, both Holy paladin presets |
| `sim/paladin/holy_talents.go` | Oath of Light per-level bonus x1.5 (600 / 172.5 / 345 at 60) | yes, tank paladin (Oath on the tank); the raid preset has no Oath line |
| `sim/paladin/holy_shield.go`, `righteous_fury.go`, `seal_of_fury.go` | Protection tuning | no (the bench tank is a warrior) |
| `sim/priest/talents.go` | Improved Mind Flay, Shadow Weaving 3% | no: Shadow only; priest healing tests move only by Trueshot Aura in final stats |
| `sim/shaman/talents.go`, `item_sets_pve.go` | Maelstrom Weapon hit/damage, Call of Thunder mana, Elemental T1 5P | no: resto requests take none (cells identical) |
| `sim/druid/bear*.go`, `talents.go` | bear tuning | no (cells identical) |
| `sim/core/buffs.go`, `debuffs.go` (not watched) | Trueshot Aura 90, Hunter's Mark 90 RAP | no: the Frost mage filler and healers use no RAP |
| `sim/mage/*` (not watched) | T1 5P redesign (Arcane Power CD, Combustion charge, FoF +5%) | no: raid row identical, so the filler wears no T1 5P |

| Role | Healer | Was (pass 41) | Now | Change |
|---|---|---|---|---|
| tank | Discipline priest | 1.341 | 1.341 | 0 |
| tank | Holy priest | 1.314 | 1.314 | 0 |
| tank | Restoration druid | 1.311 | 1.311 | 0 |
| tank | Restoration shaman | 1.300 | 1.300 | 0 |
| tank | Holy paladin | 1.236 | 1.282 | +0.046 (+3.7%) |
| raid | Holy priest | 1.824 | 1.824 | 0 |
| raid | Restoration druid | 1.739 | 1.739 | 0 |
| raid | Restoration shaman | 1.708 | 1.708 | 0 |
| raid | Holy paladin | 1.677 | 1.681 | +0.004 (noise) |

Tank paladin per file (old -> new): Onyxia 1.400 -> 1.448, Brood 0.996 -> 1.017, Chrom 0.879 -> 0.931, Golemagg
1.870 -> 1.953, Magmadar 2.000 -> 2.073, Ragnaros 0.615 -> 0.642, Vael 0.895 -> 0.912; overheal +1..+2 points on most
files (bigger Oath heals). Not split between Holy Shock and Oath (one binary). Raid paladin eHPS 128 -> 129 at most per
file: no Oath target in the raid role and few Holy Shocks, so the tuning hardly reaches it. Whether an Oath line on a raid
member would pay is a healer_rotations question (60 min, one target), not measured.

Conclusions: tank Disc, Holy, druid, shaman, paladin; the paladin closes from 5% to 1.4% behind the shaman. Raid Holy,
druid, shaman, paladin unchanged. Same terms (step 1): no healbench request, gear set, filler request or encounter file
changed. Roles (step 3) unchanged. Logs (step 2) still blocked by -20261104-4.
The page (`ui/dps_report/data/heal_builds.json`, last at fb177b9cb) still shows the paladin's 1.236 / 1.677; no rank
change, so it waits for the next report regen rather than a finding.

---

# Healer fairness pass 41 (2026-12-05, master fb177b9cb)

Result: quiet. Re-benched the 6 presets the range reaches plus the raid row (42 of 63 cells; the tank priests and
tank druid have no filler and no changed input, so they carry over): `ref/healer_fairness/bench_fb177b9.tsv`.
Both rankings unchanged. Still open: -20261124-1, -20261115-1, -20261104-4.

| File(s) in bebbff3ab..fb177b9 | Change | Reaches a healer? |
|---|---|---|
| `sim/paladin/holy_talents.go` | Oath of Light lasts 60 min (Nov 25 hotfix) | yes, both Holy paladin presets (in the bench below) |
| `sim/paladin/items.go`, `soc.go` | Libram of Law raises Judgement of Command | no: damage only |
| `sim/shaman/healing.go` | Riptide mana from client 70790 (150/180/230 for 147/180/231) | yes, 1 mana; tank shaman 1.299 -> 1.300 (Chromaggus +0.002 only) |
| `tools/healbench/req/paladin_holy*.json`, its gear set | ring 18103 -> Don Rodrigo's Band 22433 (f430903bd re-rank) | yes; request still equals the gear set |
| other healers' `bis.json` | ring re-rank | no: their gear sets (and requests) unchanged; all 9 requests equal their sets |
| `sim/core/consumes.go`, `sim/mage/mana_gem.go` (not watched) | mana gems share a 60 s category with Demonic Rune and Healthstones | the raid filler (Frost mage: gem + rune), so every raid cell; healers use the rune alone |
| `orchestration/standards.md` | owned-items rule (43) | text |

Bench: healbench built at fb177b9 (`--tags=with_db`), `screen.sh`, seed 101, 1,000 iterations, against `bench_39c0f8d.tsv`.

| Role | Healer | Was | Now | Change |
|---|---|---|---|---|
| tank | Discipline priest | 1.341 | 1.341 (not re-run) | |
| tank | Holy priest | 1.314 | 1.314 (not re-run) | |
| tank | Restoration druid | 1.311 | 1.311 (not re-run) | |
| tank | Restoration shaman | 1.299 | 1.300 | +0.001 |
| tank | Holy paladin | 1.232 | 1.236 | +0.004 (ring, Oath) |
| raid | Holy priest | 1.838 | 1.824 | -0.014 (filler) |
| raid | Restoration druid | 1.726 | 1.739 | +0.013 (filler) |
| raid | Restoration shaman | 1.720 | 1.708 | -0.012 (filler, Riptide 1 mana) |
| raid | Holy paladin | 1.667 | 1.677 | +0.010 |

Attribution, raid paladin: the same binary with the old ring (18103) gives 1.672 (`raid_paladin_oldring_fb177b9.tsv`),
so filler +0.005, ring and Oath +0.005. The raid priest and druid requests did not change, so their moves (Holy per file
-0.052..+0.012; druid -0.014..+0.066, Magmadar) are the filler's new gem/rune cooldown and its RNG; within the raid row's
seed noise (about 0.02). Druid raid per file: Onyxia 1.230, Brood 1.135, Chrom 1.441, Golemagg 3.053, Magmadar 2.292,
Ragnaros 1.609, Vael 1.413.

Conclusions: tank Disc, Holy, druid, shaman, paladin (paladin 5% behind the shaman); raid Holy leads by 0.085, druid
0.031 ahead of the shaman, paladin last 0.031 behind. Same terms (step 1): only the paladin's ring changed, matching its
set; consumables, buffs and races as pass 39. Roles (step 3) unchanged. Logs (step 2) still blocked by -20261104-4.

Note: `source tools/audit/setup.sh` in the same shell as each command that uses `$AUDIT_WORK`; this pass's scratch
landed in `/healer_fairness` because a later call didn't.

---

# Healer fairness pass 39 (2026-12-03, master 39c0f8df0)

Result: findings (1 new: -20261203-1, the page's healer ranking predates the Dec 1 hotfixes). Still open: -20261124-1
(raid filler tracks the DPS report; ruled), -20261115-1 (raid druid not re-tuned for the 0.066 Wild Growth),
-20261104-4 (no healing by class in the boss files).

Due for 5 watched files in 3154d8c4e..39c0f8df0:

| File(s) | Change | Reaches a healer? |
|---|---|---|
| `sim/druid/healing.go`, `talents.go` | Genesis covers Tranquility (healing) and Hurricane (push 114405) | no: no healbench request casts Tranquility or Hurricane |
| `sim/priest/chastise.go` | Chastise castable in Shadowform | no (no priest request casts Chastise) |
| `sim/shaman/talents.go` | Chain Lightning always spends Clearcasting | no (resto requests cast no Chain Lightning) |
| `orchestration/standards.md` | standard 45 etc. | text |

Unwatched but reaching the bench: 08ddfa19d (Dec 1 hotfixes): players get 15 health per Stamina above 20 (was 10),
healing potions +25% (`sim/core/character.go`, `consumes.go`). Fengus' Ferocity +115 spell power (3f1c2708d): no healer
request uses it.

## Re-bench

healbench built at 39c0f8df0 (`--tags=with_db`), `tools/audit/healer_fairness/screen.sh`, seed 101, 1,000 iterations,
9 presets x 7 boss files in their role: `ref/healer_fairness/bench_39c0f8d.tsv`, against `bench_1a6cd9c.tsv`.

| Role | Healer | Was | Now | Change | Per-file range |
|---|---|---|---|---|---|
| tank | Discipline priest | 1.202 (1) | 1.341 (1) | +0.139 | +0.027..+0.233 |
| tank | Holy priest | 1.166 (3) | 1.314 (2) | +0.148 | +0.031..+0.204 |
| tank | Restoration druid | 1.156 (4) | 1.311 (3) | +0.155 | +0.066..+0.281 |
| tank | Restoration shaman | 1.168 (2) | 1.299 (4) | +0.131 | +0.051..+0.182 |
| tank | Holy paladin | 1.066 (5) | 1.232 (5) | +0.166 | +0.059..+0.297 |
| raid | Holy priest | 1.440 (1) | 1.838 (1) | +0.398 | +0.269..+0.724 |
| raid | Restoration druid | 1.340 (4) | 1.726 (2) | +0.386 | +0.238..+0.626 |
| raid | Restoration shaman | 1.341 (3) | 1.720 (3) | +0.379 | +0.261..+0.631 |
| raid | Holy paladin | 1.343 (2) | 1.667 (4) | +0.324 | +0.215..+0.549 |

Attribution: the tank row on a healbench built at 5a5032f09^1 (8851ce72e, before the Dec 1 hotfix merge) equals pass 38
in all 35 cells (`ref/healer_fairness/tank_pre08ddfa1.tsv`), so 08ddfa19d is the whole tank shift; the raid row is not
bisected (the other changes reach no raid request or the filler, so the same commit, estimate). Mechanism: the bench
tank and the raid fillers have about 50% more Stamina health, so a healer keeps them up longer at a higher damage scale;
the gain is uneven by kit (the paladin gains least in the raid and most in the tank role; why is not measured).

Conclusions:
- Tank: Disc leads by 0.027; Holy, druid and shaman within 0.015 (the shaman's fall from 2nd to 4th is near noise);
  paladin 6% behind the next (was 8%).
- Raid: Holy leads by 0.112; druid and shaman tie (0.006); the paladin falls from a three-way tie to 0.053 behind.
- The hotfix is a Blizzard note, so no fairness issue in the sim; but `ui/dps_report/data/heal_builds.json` (4f9d0c887)
  predates it and shows the old order (-20261203-1, orchestrator fix: regenerate).
- -20261115-1 (raid druid): on this row the druid is second, not last; the re-tune is still owed but no longer costs it a place.

Same terms (step 1): no healbench request changed since pass 35 (`git diff 3154d8c4e..39c0f8df0 -- tools/healbench` empty).
Roles (step 3): unchanged. Logs (step 2): still blocked by -20261104-4.

Note for the next pass: healbench needs `go build --tags=with_db -o <out> ./tools/healbench`; an older commit's
worktree needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto` first. The 63-cell bench takes about 25-30
minutes in parallel while healer_rotations sims at the same time.
