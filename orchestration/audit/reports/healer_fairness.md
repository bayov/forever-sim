# Healer fairness pass 37 (2026-12-01, master c4c24b024)

Result: quiet (no new finding, none resolved). Still open: -20261124-1 (raid filler tracks the DPS report; ruled),
-20261115-1 (raid druid not re-tuned for the 0.066 Wild Growth), -20261104-4 (no healing by class in the boss files).

Due for watched files in b014dfa86..c4c24b024 (all from 009e4425a, "weapon swaps keep each weapon's imbue, effects, PPM
and use rules"):

| File | Change | Reaches a healer? |
|---|---|---|
| `sim/shaman/weapon_imbues.go` | imbue state per weapon, so a swapped-in weapon keeps its own Windfury/Flametongue/... | no (no healer request has an item swap) |
| `sim/shaman/{flametongue,frostbrand,rockbiter,windfury}_weapon.go` | read the imbue from the weapon that hits | no (resto shaman presets wear Wizard Oil, no shaman imbue) |

The same commit changed core `consumes.go` (swap set imbues), `item_swaps.go`, `attack.go`, `character.go`,
`major_cooldown.go`, `spell.go`; the swap paths are gated on `ItemSwap.IsEnabled()`. No file under `tools/healbench/`,
`tools/encounters/` or the raid filler `tools/dps_report/req/mage__frost.json` changed (git diff --quiet), and no request
(nor the filler) mentions a swap.

Re-bench to confirm: healbench built at c4c24b024 (`--tags=with_db`), `tools/audit/healer_fairness/screen.sh`, seed 101,
1,000 iterations, 9 presets x 7 boss files in their role: all 63 cells (carry, EHPS, overheal) byte-identical to
`ref/healer_fairness/bench_5ab589d.tsv`, so that file stands as the baseline.

Same terms (step 1): unchanged from pass 35.

Ranking: tank Disc 1.234, shaman 1.206, Holy 1.200, druid 1.188, paladin 1.106 (11.5% first to last); raid Holy 1.440,
shaman 1.346, paladin 1.343, druid 1.340 (Holy 7% ahead of a three-way tie inside noise). Nothing past 15%.

Roles (step 3): unchanged. Logs (step 2): still blocked by -20261104-4.

Note for the next pass: healbench needs `go build --tags=with_db -o <out> ./tools/healbench`; without the tag every
sim panics on "No item with id".
