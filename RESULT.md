# Tradeable raid-made consumables (rules 8a, user ruling 2026-12-28)

## One public Changes line

Consumables other players can sell now count even when their recipe drops in a raid: most builds gain from the
Elemental Sharpening Stone or a Brilliant oil (melee, casters, and several tanks and healers).

## Bind and Warcraft Logs check

Bind status: `Bonding` in the client's ItemSparse (build 1.60.1.70450, wago; `assets/db_inputs/wago_db2_items.csv`
agrees). 0 = tradeable. Logs: CombatantInfo auras and temporary weapon enchants of 391 players in the 20 top ranked
(damage and healing) Bandalar kills on forever.warcraftlogs.com.

| candidate | slot | binds | logs | verdict |
|---|---|---|---|---|
| Elemental Sharpening Stone (18262) | stone | no | 100 weapons | fair |
| Brilliant Wizard Oil (20749) | oil | no | 0 (Wizard Oil 116) | fair (tradeable) |
| Brilliant Mana Oil (20748) | oil | no | 0 (Lesser Mana Oil 83) | fair (tradeable) |
| Mageblood Potion (20007) | mana regen elixir | no | not checked (tradeable) | fair, never beats Greater Mageblood Elixir |
| Spirit / Sheen / Swiftness of Zanza (20079 to 20081) | Zanza | yes | 0 | not fair |
| Blessed Wizard Oil, Consecrated Sharpening Stone (23123, 23122) | oil / stone | yes | 0 | not fair (vs Undead only) |

**Open, for the user:** the tank presets still drink Spirit of Zanza (bear Balanced / Max survival, warrior and paladin
tanks, warden). It binds and no logged player has it, so by the ruling it isn't fair. It wasn't a newly fair candidate,
so I left it; dropping it means re-picking the tanks' Zanza slot.

## DPS builds (10,000 paired iterations, every `tools/dps_report/req` request)

Feral keeps Dense Weightstone. Mageblood Potion never gained more than 0.05 DPS. Weapon imbues tried: the stone on each
hand and both, both Brilliant oils on the main hand. Class imbues (poisons, shaman imbues, warlock stones, mage
scrolls) are separate slots in the sim and stay.

| build request | old | new | gain ± stderr | runner-up |
|---|---|---|---|---|
| druid__balance | Wizard Oil | Brilliant Wizard Oil | +17.87 ± 0.14 |  |
| druid__balance-duty-ff | Wizard Oil | Brilliant Wizard Oil | +17.36 ± 0.14 |  |
| druid__balance-wrath | Wizard Oil | Brilliant Wizard Oil | +17.68 ± 0.13 |  |
| druid__balance-wrath-duty-ff | Wizard Oil | Brilliant Wizard Oil | +16.81 ± 0.13 |  |
| druid__feral-cat | Dense Weightstone | unchanged | (stone -4.40 ± 0.13) | |
| druid__feral-cat-duty-ff | Dense Weightstone | unchanged | (stone -4.44 ± 0.13) | |
| hunter__beast-mastery | no imbue | Elemental stone | +7.15 ± 0.06 | mh=BWO +0.04 |
| hunter__beast-mastery-tallstrider | no imbue | Elemental stone | +6.10 ± 0.05 | mh=BWO +0.04 |
| hunter__beast-mastery-wolf | no imbue | Elemental stone | +6.40 ± 0.05 | mh=BWO +0.04 |
| hunter__lone-wolf | no imbue | Brilliant Mana Oil | +1.84 ± 0.09 | mh=ESS +1.09 |
| hunter__marksmanship | no imbue | Elemental stone | +3.39 ± 0.02 | mh=BMO +0.90 |
| hunter__marksmanship-tallstrider | no imbue | Elemental stone | +2.85 ± 0.02 | mh=BMO +0.90 |
| hunter__marksmanship-wolf | no imbue | Elemental stone | +2.97 ± 0.02 | mh=BMO +0.98 |
| hunter__survival | Dense stones both hands | Elemental stones both hands | +20.87 ± 0.10 | oh=ESS +12.15 |
| hunter__survival-tallstrider | Dense stones both hands | Elemental stones both hands | +19.75 ± 0.10 | oh=ESS +11.62 |
| hunter__survival-wolf | Dense stones both hands | Elemental stones both hands | +20.01 ± 0.09 | oh=ESS +11.73 |
| mage__arcane | Wizard Oil | Brilliant Wizard Oil | +13.36 ± 0.11 |  |
| mage__fire | Wizard Oil | Brilliant Wizard Oil | +16.97 ± 0.30 |  |
| mage__frost | Wizard Oil | Brilliant Wizard Oil | +12.96 ± 0.07 |  |
| mage__frostfire | Wizard Oil | Brilliant Wizard Oil | +20.10 ± 0.32 |  |
| paladin__level_60 | Wizard Oil | Elemental stone | +5.30 ± 0.08 | mh=BWO +4.90 |
| paladin__level_60-duty-crusader | Wizard Oil | Elemental stone | +5.28 ± 0.08 | mh=BWO +4.83 |
| paladin__level_60-duty-wisdom | Wizard Oil | Elemental stone | +5.32 ± 0.08 | mh=BWO +4.82 |
| paladin__level_60_shock_ret | Wizard Oil | Brilliant Wizard Oil | +5.67 ± 0.01 | mh=ESS +2.42 |
| paladin__level_60_shock_ret-duty-crusader | Wizard Oil | Brilliant Wizard Oil | +5.59 ± 0.01 | mh=ESS +2.47 |
| paladin__level_60_shock_ret-duty-wisdom | Wizard Oil | Brilliant Wizard Oil | +5.59 ± 0.01 | mh=ESS +2.48 |
| paladin__level_60_sub_holy | Wizard Oil | Elemental stone | +5.12 ± 0.08 | mh=BWO +4.86 |
| paladin__level_60_sub_holy-duty-crusader | Wizard Oil | Elemental stone | +5.03 ± 0.08 | mh=BWO +4.80 |
| paladin__level_60_sub_holy-duty-wisdom | Wizard Oil | Elemental stone | +5.13 ± 0.08 | mh=BWO +4.80 |
| paladin__level_60_sub_holy_undead | Wizard Oil | Brilliant Wizard Oil | +6.36 ± 0.02 | mh=ESS +2.76 |
| priest__shadow | Wizard Oil | Brilliant Wizard Oil | +15.40 ± 0.06 |  |
| priest__shadow-holy | Wizard Oil | Brilliant Wizard Oil | +14.73 ± 0.06 |  |
| priest__smite | Wizard Oil | Brilliant Wizard Oil | +9.46 ± 0.03 |  |
| rogue__combat-daggers | Dense stone/weightstone pair | Elemental stones both hands | +10.32 ± 0.09 | oh=ESS +9.99 |
| rogue__combat-swords | Dense stone/weightstone pair | Elemental stones both hands | +18.40 ± 0.10 | oh=ESS +12.34 |
| rogue__mutilate | Dense stone/weightstone pair | Elemental stones both hands | +9.18 ± 0.15 | oh=ESS +7.28 |
| rogue__seal-fate-daggers | Dense stone/weightstone pair | Elemental stones both hands | +21.87 ± 0.23 | oh=ESS +16.58 |
| rogue__seal-fate-swords | Dense stone/weightstone pair | Elemental stones both hands | +23.40 ± 0.27 | oh=ESS +13.72 |
| rogue__subtlety | Dense stone/weightstone pair | Elemental stones both hands | +18.09 ± 0.08 | oh=ESS +16.85 |
| shaman__elemental-level60 | Wizard Oil | Brilliant Wizard Oil | +15.73 ± 0.08 |  |
| shaman__elemental-level60-mana-tide | Wizard Oil | Brilliant Wizard Oil | +15.57 ± 0.08 |  |
| shaman__enhancement-imp-gw | Wizard Oil | Brilliant Wizard Oil | +7.26 ± 0.06 | mh=ESS +4.77 |
| shaman__enhancement-level60 | Wizard Oil | Brilliant Wizard Oil | +7.33 ± 0.06 | mh=ESS +4.51 |
| shaman__enhancement-mana-tide | Wizard Oil | Brilliant Wizard Oil | +5.46 ± 0.02 | mh=ESS +6.05 |
| shaman__enhancement-water-shield | Wizard Oil | Brilliant Wizard Oil | +6.19 ± 0.04 | mh=ESS +5.38 |
| warlock__affliction | Wizard Oil | Brilliant Wizard Oil | +17.96 ± 0.04 |  |
| warlock__affliction-duty-curse | Wizard Oil | Brilliant Wizard Oil | +17.76 ± 0.04 |  |
| warlock__affliction-duty-recklessness | Wizard Oil | Brilliant Wizard Oil | +17.67 ± 0.04 |  |
| warlock__affliction_shadow_bolt | Wizard Oil | Brilliant Wizard Oil | +18.78 ± 0.13 |  |
| warlock__demonology | Wizard Oil | Brilliant Wizard Oil | +18.77 ± 0.13 |  |
| warlock__demonology-duty-curse | Wizard Oil | Brilliant Wizard Oil | +18.51 ± 0.12 |  |
| warlock__demonology-duty-recklessness | Wizard Oil | Brilliant Wizard Oil | +18.52 ± 0.13 |  |
| warlock__destruction | Wizard Oil | Brilliant Wizard Oil | +19.16 ± 0.14 |  |
| warlock__destruction-duty-curse | Wizard Oil | Brilliant Wizard Oil | +18.92 ± 0.14 |  |
| warlock__destruction-duty-recklessness | Wizard Oil | Brilliant Wizard Oil | +18.79 ± 0.14 |  |
| warlock__destruction_fire | Wizard Oil | Brilliant Wizard Oil | +15.66 ± 0.08 |  |
| warlock__destruction_fire-duty-curse | Wizard Oil | Brilliant Wizard Oil | +15.52 ± 0.08 |  |
| warlock__destruction_fire-duty-recklessness | Wizard Oil | Brilliant Wizard Oil | +15.37 ± 0.07 |  |
| warrior__arms | Dense stone | Elemental stone | +8.05 ± 0.25 |  |
| warrior__arms-duty-battle-shout | Dense stone | Elemental stone | +7.97 ± 0.25 |  |
| warrior__arms-duty-sunder | Dense stone | Elemental stone | +7.25 ± 0.22 |  |
| warrior__arms_dragonkin | Dense stone | Elemental stone | +7.32 ± 0.21 |  |
| warrior__fury | Dense stones both hands | Elemental stones both hands | +27.40 ± 0.43 | oh=ESS +16.48 |
| warrior__fury-duty-battle-shout | Dense stones both hands | Elemental stones both hands | +26.60 ± 0.40 | oh=ESS +16.25 |
| warrior__fury-duty-sunder | Dense stones both hands | Elemental stones both hands | +26.63 ± 0.44 | oh=ESS +16.01 |
| warrior__fury_2h | Dense stone | Elemental stone | +9.91 ± 0.34 |  |
| warrior__fury_2h-duty-battle-shout | Dense stone | Elemental stone | +9.91 ± 0.34 |  |
| warrior__fury_2h-duty-sunder | Dense stone | Elemental stone | +9.36 ± 0.34 |  |

Notes: `shaman__enhancement-mana-tide` has the stone 0.6 ahead of the oil; it takes the oil with the other Enhancement
rows. Beast Mastery's stone gain comes through the pet, which the sim gives the hunter's melee crit; the ranged attacks
get none of it. The UI has one ranged hunter consumables preset, so Lone Wolf's mana oil is only in its request and in
mksettings.

## Tanks (tank bench score, mean of the 4 bosses, paired)

| preset | old | new | gain ± stderr | iterations |
|---|---|---|---|---|
| bear Balanced | Dense Weightstone | Elemental stone | +2.48 ± 0.60 | 10,000 |
| bear Max threat | Dense Weightstone | Elemental stone | +1.00 ± 0.21 | 10,000 |
| bear Max survival | Dense Weightstone | Elemental stone (tie, same choice) | +0.65 ± 2.06 | 10,000 |
| warden Balanced | none beside Rockbiter | Brilliant Wizard Oil | +16.32 ± 0.29 | 10,000 |
| warden Max threat | none | Brilliant Wizard Oil | +11.88 ± 0.26 | 10,000 |
| warden Max survival | none | Brilliant Wizard Oil | +22.18 ± 0.40 | 10,000 |
| paladin Balanced | Wizard Oil | Brilliant Wizard Oil | +7.00 ± 0.46 | 3,000 |
| paladin Max threat | Wizard Oil | Brilliant Wizard Oil | +4.53 ± 0.20 | 3,000 |
| paladin Max survival | Wizard Oil | Brilliant Wizard Oil | +13.25 ± 1.54 | 3,000 |
| paladin Balanced, mana regen | none | Greater Mageblood Elixir | +3.15 ± 0.41 on top (Mageblood Potion +2.30) | 10,000 |
| warrior (4 requests) | Dense Sharpening Stone | unchanged | stone -7.0 ± 2.8, -0.6 ± 1.6, +3.4 ± 1.9 (Max survival, 10,000), +0.2 ± 1.0 | 3,000 |

Two things here go past the newly fair items. Warden took no oil at all because it was thought to share Rockbiter's
slot; the sim now stacks them, and plain Wizard Oil would gain too (+7 to +13). The paladin Balanced mana elixir was
open to it before; it is in because Mageblood showed the slot gains and Greater Mageblood beats it.

## Healers (healbench carry, 1,000 iterations, 4 bosses, tank and raid roles; gain in points of damage carried)

| spec | old | new | gain ± stderr |
|---|---|---|---|
| Holy priest | Lesser Mana Oil (tank), Wizard Oil (raid) | Brilliant Mana Oil | +0.51 ± 0.11 (tank +0.75 ± 0.18, raid +0.27 ± 0.13); Brilliant Wizard Oil ties |
| Discipline priest | Lesser Mana Oil | unchanged | best +0.33 ± 0.28 |
| Holy paladin | Wizard / Lesser Mana Oil | unchanged | best +0.35 ± 0.23 |
| Restoration shaman | Wizard Oil | unchanged | best +0.50 ± 0.30 |
| Restoration druid | Lesser Mana Oil | unchanged | best +0.09 ± 0.14 |

Mageblood Potion in place of Greater Mageblood Elixir gained for no healer. Holy paladin and Restoration shaman sit at
1.5 to 1.7 standard errors with Brilliant Wizard Oil, so a longer run could move them.

## Changed

- Requests: `tools/dps_report/req/*.json` (all but feral) and their meta consumables lists,
  `tools/tankbench/req` (bear, warden, paladin), `tools/healbench/req/priest_holy*.json`.
- Sources: `tools/rotopt/mksettings/spec_*.go` (spot-checked: the three hunter requests' consumes match a fresh
  mksettings run), `ui/*/presets.ts`, and tooltips, icons and two assumption texts in `tools/dps_report/`.
- Hashes: 66 builds moved in `sim/testdata/report_hashes.txt`, every DPS request but the two feral ones.
- Not done: the report's published numbers, races and pages weren't re-run or deployed.

## Tests

- `TestRaidForeverReportHashes` (rewrite) and `TestRaidForeverReportHashesStable`: pass.
- `go test -tags with_db ./sim/... ./tools/...`: every class package passes. Fails as known: `TestDruidSwiftmend`.
- Failing the same way without this branch: `tools/raid_sim_data` (`ui/raid_sim/data/builds.json` already stale),
  `tools/wclsim` (a client file cache this container lacks), `sim/web` (setup).
- `sim/compsearch` passes (505 s; it needs `-timeout` above the 10 min default).
- `tools/tankscore` `TestMakeTankParryHaste`: the bear half failed after the stone, because it compares damage taken
  over only 20 iterations. I raised that test to 500 iterations (on: 404.6 against off: 378.5); it passes.
- UI: `tsc` finds no syntax errors in the edited presets; no full type check (no node_modules here).
