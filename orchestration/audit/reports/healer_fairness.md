# Healer fairness pass 38 (2026-12-02, master 1a6cd9c6e)

Result: quiet (no new finding, none resolved). Still open: -20261124-1 (raid filler tracks the DPS report; ruled),
-20261115-1 (raid druid not re-tuned for the 0.066 Wild Growth), -20261104-4 (no healing by class in the boss files).

Due for 11 watched files in 3523065f4..1a6cd9c6e:

| File(s) | Change | Reaches a healer? |
|---|---|---|
| `sim/druid/{talents,forms,druid}.go`, `proto/druid.proto` | Balance rework (hotfix push 114344): Starlight Wrath, Moon and Stars, Eclipse Wrath crit, Moonkin 10% | no: both resto druid requests spend 05302001 in Balance (fields 1-8), so field 15 (Moonfury -> Dreamstate) is 0 |
| `sim/druid/innervate.go` | Dreamstate aura when Innervating another | no (Dreamstate 0) |
| `sim/shaman/{windfury_weapon,fire_totems,lightning_overload,items,shaman}.go` | Windfury Weapon no longer rolls the totem; overload flag; Totem of the Maelstrom rename | no (resto requests wear Wizard Oil, cast no fire totem or Lightning Bolt) |
| `sim/paladin/soc.go` | Seal of Command rolls Windfury Totem | no (Holy paladin seals no Command) |
| `orchestration/standards.md` | standard 17 (Windfury Weapon), 44 (Suppress Caster Procs, ability attribute) | text |

Unwatched but reaching the bench: 98574786e (two elixirs of one stat count the stronger only) and 77f695752 (Smokey's
Lighter never misses).

## Re-bench

healbench built at 1a6cd9c6e (`--tags=with_db`), `tools/audit/healer_fairness/screen.sh`, seed 101, 1,000 iterations,
9 presets x 7 boss files in their role: `ref/healer_fairness/bench_1a6cd9c.tsv`, against `bench_5ab589d.tsv`.

| Role | Healer | Was | Now | Change |
|---|---|---|---|---|
| tank | Discipline priest | 1.234 | 1.202 | -0.032 |
| tank | Restoration shaman | 1.206 | 1.168 | -0.038 |
| tank | Holy priest | 1.200 | 1.166 | -0.034 |
| tank | Restoration druid | 1.188 | 1.156 | -0.032 |
| tank | Holy paladin | 1.106 | 1.066 | -0.040 |
| raid | Holy priest | 1.440 | 1.440 | 0 (identical) |
| raid | Holy paladin | 1.343 | 1.343 | 0 (identical) |
| raid | Restoration shaman | 1.346 | 1.341 | -0.005 |
| raid | Restoration druid | 1.340 | 1.340 | 0 (identical) |

Attribution (bisected with healbench built at 027ee7db4, 98574786e, 179fa0c93, d58f8852f, cc4083a54, 0c398ab38,
77f695752; one cell each, seed 101):
- Tank row: 98574786e. paladin_holy/onyxia 1.227 -> 1.163 at that commit, flat before and after. Healer requests
  unaffected (their Sages / Greater Intellect pair are separate stats; Sages' 25 Spirit counts). The bench tank
  (`tools/tankbench/req/warrior_protection.json`) drinks Phalanx and Greater Fortitude, whose 400 Health each now count
  once, so the tank has 400 less health and every healer's carry drops 2.6-3.6% alike; EHPS barely moves. Already
  logged as tank_mechanics-20261202-1. Ranking unchanged; spread 11.3% (was 11.5%).
- Raid shaman: 77f695752. shaman_restoration_raid/chromaggus 1.133 -> 1.108 there, EHPS 89 both, overheal 60.6 -> 60.5%.
  Both shaman requests wear Smokey's Lighter (13171, no stats, a 210 fire damage use) as the second trinket; its
  hit roll is gone, so the RNG stream shifts. Per file -0.025..+0.009; seed noise, no mechanic. The raid
  shaman now sits 0.002 under the paladin, inside noise (the three-way tie of the last passes holds).

Side note for healer_gear (not a fairness finding): Smokey's Lighter is the shaman's Phase 0 "bis" second trinket on
a list where every trinket scores within 0.5 (127.8-128.3), so the pick is a tie, not a gain.

Same terms (step 1): unchanged from pass 35 (consumables identical on all nine requests, checked again with jq).
Roles (step 3): unchanged. Logs (step 2): still blocked by -20261104-4.

Note for the next pass: healbench needs `go build --tags=with_db -o <out> ./tools/healbench`; an older commit's
worktree needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto` first. The 63-cell bench takes about 15-20
minutes in parallel (longer when other auditors sim at the same time).
