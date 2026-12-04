# Fairness pass 73 (2026-12-04, master bebbff3ab)

Previous: pass 72 at 39c0f8df0 (baseline), gate check at c71804655. Client 1.60.1.71139.

## What changed on master (c71804655..bebbff3ab)
- a2fd6e654 Touch of the Grave: the cast of an area / self-centred spell (Consecration, Blizzard, Rain of Fire) no longer rolls; hits dealt at the cast moment still do (sim/core/racials_forever.go:585-680, EV-0115 / EV-0116).
- b701f8b3d Windfury Weapon: comment only (log evidence for 20% and the totem strike rolling it), no code change.
- 23370f998, 8f2dd7826 phase0_content.json: AV Exalted items 19308-19325 and Don Rodrigo's Band lose the Horde-only tag. All stay `infeasible` (Exalted, ranked but not picked), so no pick changes; the faction rule is now symmetric for them.
- report_hashes.txt: the ten paladin rows (Undead Ret) re-hashed for a2fd6e654.

## What I checked
- Paired 20k, seeds 1 / 1000003, report requests as committed, CLI c71804655 vs bebbff3ab (script $AUDIT_WORK/fairness/totg/run.py, scratch):

| Request | Old | New | Delta |
|---|---|---|---|
| paladin__level_60 | 957.8 / 957.2 | 957.2 / 956.6 | -0.55 |
| paladin__level_60_shock_ret | 891.5 / 891.3 | 890.7 / 891.7 | -0.25 |
| paladin__level_60_sub_holy | 926.3 / 926.8 | 925.4 / 925.7 | -0.99 |
| paladin__level_60_sub_holy_undead | 1020.2 / 1019.8 | 1019.4 / 1019.4 | -0.61 |
| warlock__affliction (Undead, control) | 933.6 / 933.7 | 933.6 / 933.7 | +0.00 |
| rogue__combat-swords (Undead, control) | 863.6 / 863.7 | 863.6 / 863.7 | +0.00 |

- Only Undead area-cast users move; the controls (Undead, no area cast) are bit-identical. No leak.
- Ret keeps Undead as best race: the pass 72 sweep had Undead 959.3 over Human 951.2 (+8.1), far more than the -0.6 here.
- None of the eight specs fairness-20261203-3 moves to Undead casts an area spell in its single-target request (no Blizzard / Rain of Fire in the mage or warlock requests), so that finding's margins stand.
- No full sweep: the only sim change is confined to Undead area casts and measured above; baseline stays at 39c0f8df0.

## Published against current
The shared vs_published run (46 of 68 moved > 0.5; Undead rogues, Ret, Shadow, Smite, Affliction +3 to +6) compares with the req metas' `published.dps`, last written in 4f9d0c887. The report itself was regenerated in 6cc4ed021 for the Dec 1 hotfixes but the metas were not refreshed; that is results-20261202-1's ground (metas), not a fairness asymmetry. Independent confirmation only.

## Open findings
Unchanged on this range (no request, preset or list changed): 20261203-1/-2/-3, 20261202-1 (Warblade on 8 requests), 20261201-2, 20261126-3 (no StunImmune on Might of Shahram), 20261125-2 (no fillerExplosive on Fury / rogues / Ret).

Note: tools/audit/fairness/swap.py, cited by pass 72, was never committed (not in the tree); the next pass that needs it rewrites it.
