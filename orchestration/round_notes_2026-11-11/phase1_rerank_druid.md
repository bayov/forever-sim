# Phase 1 re-rank: Druid (2026-12-10)

Brief: `briefs/phase1_rerank_1210.md`. Specs: balance, feral, druid_bear_balanced, druid_bear_max_threat,
druid_bear_max_survival, druid_restoration. Branch `claude/phase1-rerank-druid-1210`.

Premise: end-of-phase Phase 1 BiS (user ruling relayed by the coordinator, 2026-12-10): all six Tier 1 slots, every
recipe, all raid content, Artisan's Tier cap 2. Final lists from `PHASE=1 SPEC=<spec> tools/rotopt/bis_phase0.sh` on
master 2e58216 merged (3bdd6288's 21 raid epics, 56665c9b's Phase 1 item effects). Earlier rounds of runs, stopped for
master changes: T1 chest, gloves and legs held at phase 2 (263c78908), Artisan's Tier (5246b2458), the jq fix
(11f00f6e4), the end-of-phase premise (c37381a40), the new epics and effects (2e58216). The container also restarted
twice during Restoration, which killed it each time.

## Per build

List score is the list's own (DPS builds 180 s, tank and heal bench scores). Phase 0 is the 2026-12-06 list.

| build | list P0 | list P1 | request check (10000 to 20000 iterations) |
|---|---|---|---|
| Balance | 888.48 | 913.26 | `druid__balance` 893.88 (se 0.28), list eval 893.9 |
| Feral | 1064.60 | 1107.45 | `druid__feral-cat` 1093.76 (se 0.24), list eval 1093.8. Tauren row 1080.51 |
| Feral Horde copy | | 1091.39 | Darkspear Pauldrons for Theramore Pauldrons |
| Bear Balanced | 4048.84 | 4825.46 | tank eval 4814.9 (6.2) |
| Bear Max Threat | 5290.14 | 5994.42 | tank eval 5987.2 (3.9) |
| Bear Max Survival | 2671.02 | 3476.99 | tank eval 3419.4 (10.2) |
| Restoration | RESTO_P0 | RESTO_P1 | RESTO_CHECK |

The bear requests wear the list's gear set (`phase_gear.py`), and the tank eval is `rotopt -eval` on the request with
that set, 10000 iterations, the six bench bosses.

### Slot changes (Phase 0 to Phase 1)

Balance: neck Orb of the Darkmoon to King's Covenant (278495), back Arcanoweave Cloak to Astral Veil (278539), wrist
Dryad's Wrist Bindings to Dreamsap Wristguards (278542), rings Rune Band of Wizardry and Channeler's Ring to Warden's
Signet of Brilliance (275982) and Band of the Bound Wyrm (278395), main hand Sageclaw to Dream's Divide (279513), idol
Swarming Idol to Idol of the Moon (23197). Feralheart 6 pieces and Ironfeather Leggings stay.

Feral: back Cape of the Black Baron to Cloak of the Unerring (278412), hands Theramore Gloves to Gloves of Stolen
Divinity (280209), feet Drudge Boots to Stillwater Striders (278930), rings Don Julio's Band and Protector's Band to Band
of the Better Half (284716) and Gloomrunner's Ring (278426), trinket Heart of Wyrmthalak to Blackhand's Breadth
(13965), main hand The Unstoppable Force to Sorlandris, Branch of a Thousand Shapes (278477).

Bear Balanced: head Roostkeeper's Visage (278273), neck Onyxia Tooth Pendant (18404), shoulder Spaulders of Lost Paths
(278421), back Cloak of the Unerring, chest Breastplate of Bloodthirst (12757), wrist Astral Bindings (278300), hands
and feet Grovekeeper Gauntlets and Treads (Rage 2P), waist Cord of Ancient Burden (278497), legs Greatbear Legguards
(278958), ring Gloomrunner's Ring for Cutthroat's Signet, main hand Worldspine Maul (278427), idol Idol of Brutality,
legs and feet Wild Leather Armor Kit.

Bear Max Threat: head Roostkeeper's Visage, neck Great Bear's Mark (278323), shoulder Twin Fang Mantle (278660), back
Cloak of the Unerring, chest Scarletfang Vest (278935), wrist Astral Bindings, waist Winterhide Cinch (278616), feet
Ashleaf Treads (278409), rings Gloomrunner's Ring and Band of the Better Half, trinket Heart of Wyrmthalak for Adaptive
Combat Assistant, main hand Worldspine Maul, idol Idol of the Ursine Twins (279251), feet Forceful Rugged Armor Kit.

Bear Max Survival: Grovekeeper Rage head, shoulders, chest, hands and feet (5P), back Cloak of the Unerring, wrist
Astral Bindings, waist Cord of Ancient Burden, legs Greatbear Legguards, rings Gloomrunner's Ring and Warden's Signet
of Vigilance (275984), main hand Worldspine Maul, chest, hands and feet Wild Leather Armor Kit.

RESTO_SLOTS

## Recall

`PHASE=1 SHORTLIST_CHECK=1` (run on the held-T1 tree, 2026-12-10): every spec keeps all its picks (Balance 17/17,
others 16/16), none above a pick, every guide item required. Restoration's picks are 14/16 without the current-pick
rule (Rune Band of Wizardry ranks 70 by score). Guide items not in the pool are all other faction, class-only,
profession binds, phase 3, excluded or below the floor.

## Guides

No WoW Forever Phase 1 raid BiS guide exists yet (2026-12-10): timesaver.gg (Balance, Feral, Restoration, 12-09, scored
new epics marked "not final BiS"), rankedboost (12-06), conquestcapped (12-01 to 12-08) and method.gg (11-30) are
pre-raid only. Nothing added to `bis_guides.json`.

## Set trap

`rotopt -eval`, 10000 iterations, swapping set pieces into the final set. Each list keeps what it has.

- Balance (Grovekeeper Eclipse): base 883.8 (earlier list), 3 pieces 865.7, 2 pieces 865.5 to 871.8, full 6 pieces
  866.4. Feralheart 6P wins.
- Feral (Grovekeeper Ferocity): base 1081.1 (earlier list), 3 pieces 1062.3, 2 pieces 1066.5 to 1073.9, 5 pieces
  1057.9. Eskhandar's Collar and Pelt 1060.2, with the Right Claw 1023.9.
- Bear Balanced (Grovekeeper Rage, list 2P): 4814.9. 3P 4729.5, 4P 4792.0, 6P 4633.0.
- Bear Max Threat (list 0P): 5987.2. 2P 5859.4, 3P 5782.8, 4P 5814.5, 6P 5679.6.
- Bear Max Survival (list 5P): 3419.4. 6P 3348.9, 4P 3400.2 (in noise).
- RESTO_TRAP

## Flagged picks

- Doubtful: Band of the Better Half (284716, no known source, hidden item; Feral, Max Threat), Breastplate of
  Bloodthirst (12757, Bear Balanced), Idol of the Ursine Twins (279251, formula has no known source; Max Threat), Idol
  of the Moon (23197, no known source; Balance, worth 0.3 dps over Swarming Idol), Feralheart Cowl, Vest and Cap.
- Worldspine Maul (278427, Wowhead stats only, coordinator's doubtful list): Bear Balanced +40.7 over Abysswalker
  Greathammer, Max Threat +32.5, Max Survival +52.6.
- Ironfeather Leggings (Balance) is `skipped` (user, 2026-12-06), kept as last round.
- No pick has an unmodelled effect or hidden stats (dry run, 2026-12-11). No list wears an Artisan's Tier piece.
- Shortlist notes: Balance spell hit 9.9% (16% cap), Feral 6.5% (8%), Bear Balanced hit 7.3% and Defense 369, Max
  Threat Defense 328.
- `phase0_check.py --phase 1`: Max Survival neck Oath of Elune sits 29.4 above the pick at 1000 iterations, +7.5 at
  10000 (noise). Earlier flags on that list (Abysswalker, Cloak of the Unerring) were noise too.

## Hand checks added

`phase0_content.json`: Band of the Better Half (master's line kept on merge), Highlander's Leather Girdle (20045,
Alliance, doubtful), Onyxia Blood Talisman (18406, quest For All To See, phase 1), Insurgent's Manifesto (271932, drop,
The Barrens). All were top-5 or pick entries that ended a run with exit 1.

## Requests

`PHASE=1 phase_gear.py druid` moved the six DPS requests and three tank rows. `race_gear.py ... --write` (with binaries
built by `build_bins.py` into a scratch dir and `DASH_TREE` this tree): Balance's Horde race files go (no faction picks
now), Feral's Tauren and Skyborne Windshaper rows wear `level60_phase1_feral_horde`.

## Knobs (step 6)

Not re-run for Balance and Feral: the request's sheet barely moves (Balance hit 8.0 to 9.9%, crit 22.2 to 22.3%, mana
6709 to 6844; Feral hit 5.0 to 6.5%, crit 50.5 to 51.6%). RESTO_KNOB

## Sim code

- Registered by client set ID, Forever only: Grovekeeper Eclipse (2114), Ferocity (2115), Restoration (2112, the
  synthetic set's bonuses, its 3P comment fixed) and Rage (2113, bonuses from wago ItemSetSpell build 1.60.1.71346:
  2P +7 Defense, 4P +1.2% expertise, 5P Frenzied Regeneration -20 s). Test `item_sets_tier1_test.go`.
- Goldens (`go test --tags=with_db ./sim/druid/...`): only new rows, no value moved. Balance and Feral gain
  Phase1-AllItems rows for Grovekeeper (Restoration), Eclipse, Ferocity and Rage.
- `bis_phase0.sh` picks jq parentheses fix (same as master 11f00f6e4).

## Crafted tier rerun (2026-12-11)

Master 70b76222 and the DB rebuild 9253c474 gave the crafted Grovekeeper pieces (273884 to 273899, four per set:
shoulder, hands, legs, feet) their set ids. Merged at 0ad5896, item pool regenerated (it holds Wild God's Favor and
Idol of the Wild Court). Each spec re-ranked with `PHASE=1 RANK_ONLY=1`.

| Build | Old list | New list | Picks |
|---|---|---|---|
| Balance | 913.26 | 913.26 | unchanged |
| Feral | 1107.45 | 1107.45 | unchanged |
| Bear Balanced | 4825.46 | 4825.46 | unchanged |
| Bear Max Threat | 5994.42 | 5994.42 | unchanged |
| Bear Max Survival | 3476.99 | 3476.99 | unchanged |
RESTO_CRAFT_ROW

Best crafted piece in each list, loss to its pick: Balance Grovekeeper Stompers 18.5, Feral Grovekeeper Sandals 5.9,
Bear Balanced Gauntlets 19.3, Max Threat Treads 34.7, Max Survival Spaulders 21.4.

Crafted set trap (2 crafted plus raid pieces toward each bonus, eval on the list's gear set). Every variant loses:

| Build | Base | Variants |
|---|---|---|
| Balance (Eclipse) | 893.9 | 2P crafted legs, feet 862.5. 4P with raid head, chest 863.4. 6P 869.1. 4P crafted shoulder, hands 873.4 |
| Feral (Ferocity) | 1093.8 | 2P 1082.3. 4P 1065.9. 6P 1058.3. 4P crafted shoulder, hands 1055.1 |
| Bear Balanced (Rage, wears 2P) | 4814.9 | 4P crafted shoulder, legs 4743.2. 5P 4686.9. 6P 4590.0 |
| Bear Max Threat (Rage) | 5987.2 | 2P crafted legs, feet 5785.1. 4P 5880.6. 5P 5804.7 |
| Bear Max Survival (wears Rage 5P) | 3419.4 | 6P crafted legs 3326.0. 6P crafted legs, shoulder 3298.6 |
RESTO_CRAFT_TRAP

No list changed, so gear sets, requests, race rows and goldens are untouched for these five builds.
