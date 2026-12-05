# Healer mechanics, pass 43

- Master: dcd34ff4c7 (from b15ab7057c). Run: 2026-12-05T09:30:00Z. Result: quiet (no new findings).
- Client: 1.60.1.71309 (wago latest, unchanged since pass 42).
- Blizzard: the class tuning post t/2438971 (December 4, live December 7), kept in
  `orchestration/round_notes_2026-11-11/class_tuning_1205_post.txt`. Healer lines: Holy Shock base healing +20%, Oath of
  Light's benefits about +50%. Other lines that touch a healer class reach no heal: Shadow Weaving, Improved Mind Flay
  (Shadow), Maelstrom Weapon spell hit and Lightning Bolt damage, Call of Thunder cost on Lightning Bolt / Chain Lightning,
  Lightning Mastery 2 min, bear and Protection paladin lines. All server side, not in 71309.
- update_ledger.md: rows PAL-HF-17 and PAL-HF-18 (landed), plus the other Dec 7 lines (none healing).

## What changed (watched files)

| File | Change | Healer effect |
|---|---|---|
| sim/paladin/holy_shock.go | `HolyShockHealBaseMultiplier` 1.2 on the heal rank's low/high under Forever | Holy Shock heal (all ranks) |
| sim/paladin/holy_talents.go | `OathOfLightForeverMultiplier` 1.5 on the Oath's per-level values (600 / 172.5 / 345 at 60) | Oath of Light |
| sim/shaman/talents.go | Maelstrom Weapon spell hit + LB damage a stack; Call of Thunder halves LB/CL cost (SpellCode match, Chain Heal untouched); Lightning Mastery 2 min | none (no heal) |
| sim/shaman/item_sets_pve.go | Elemental T1 5P: Lightning Mastery -30 s | none |
| sim/priest/talents.go | Shadow Weaving 3%, Improved Mind Flay 18/25% | none (Shadow only) |
| sim/druid/talents.go, bear*.go | Natural Reaction, Thick Hide, Lacerate, Maul, Primal Bite | none (bear) |
| sim/paladin/holy_shield.go, righteous_fury.go, seal_of_fury.go | Protection tuning | none |

TestDisc / TestHoly results: `final_stats` 100 -> 90 only (Trueshot Aura 100 -> 90 RAP in the raid buffs), no heal change.

## Holy paladin

| Spell / talent | Source | Sim | Verdict | Tier |
|---|---|---|---|---|
| Holy Shock heal 1-4 base | Blizzard 12-04: "base healing value before modifiers +20%" | x1.2 on the rank's low/high only; not on the Oath bonus, healing power part or the damage spell | match (reading reasonable: "base" excludes the Oath's added heal and the coefficient) | 1 (notes) |
| Holy Shock damage | untouched by the line | 334-362 at rank 4 kept (`TestHolyShockHealDec7`) | match | 1 |
| Oath of Light bonus | Blizzard 12-04: "about +50%" | x1.5 on 6.667 / 1.917 / 3.833 a level: 600 / 172.5 / 345 at 60 | match within "approximately"; exact server values unknown (notes.md Need to Verify) | 1 (notes) |
| Oath duration | Nov 25 hotfix 60 min | 60 min under Forever | match (unchanged) | 1 |

Tests: `TestHolyShockHealDec7` (sim/paladin/holy/healing_more_test.go) pins 368.8-399.2 and the unchanged damage;
`TestOathOfLight` (healing_test.go) pins 600 / 172.5 / 345; downranked Oath shares updated (450, 94.875, 600).
Both fail if the multipliers break.

## Engine

No engine file changed in range (sim/core untouched except buffs/debuffs for Trueshot Aura and Hunter's Mark).

## Tests run

`go test -tags=with_db ./sim/paladin/holy/ ./sim/priest/healing/ ./sim/shaman/enhancement/ ./sim/druid/...`:
all ok (holy, healing, enhancement, druid, balance, feral, tank). Without `-tags=with_db` the holy and
enhancement packages panic on missing items (272436, 6975): the tag is required, not a fault.

## Open

- Finding -10 (untested mechanics) stays open; this round's two healer changes did land with tests.
