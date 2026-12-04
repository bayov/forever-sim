# Healer fairness pass 40 (2026-12-04, master bebbff3ab)

Result: quiet. No re-bench: nothing in c71804655..bebbff3ab reaches a healbench request. Baseline stays
`ref/healer_fairness/bench_39c0f8d.tsv` (pass 39, below). Still open: -20261124-1, -20261115-1, -20261104-4.

| File(s) | Change | Reaches a healer? |
|---|---|---|
| `sim/shaman/windfury_weapon.go` (watched) | comment: log evidence for the 20% proc and totem strikes rolling it | no: comment only, and no resto request uses Windfury Weapon |
| `sim/core/racials_forever.go` | Touch of the Grave: area-dot casts (Consecration, Blizzard, Rain of Fire) roll nothing | no: healer requests are Human or Skyborne Windshaper, none Undead |
| `tools/rotopt/phase0_content.json` | AV Exalted items 19308-19325, 21563: notes now say both factions | no: all still `infeasible`; no healer gear or raid filler change |
| `sim/testdata/report_hashes.txt` | only paladin DPS builds moved | no: the raid filler (Frost mage) hash is unchanged |

The previous pass's report follows.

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
