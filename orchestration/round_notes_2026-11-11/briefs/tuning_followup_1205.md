# Class tuning follow-up (2026-12-05)

Follow-up to `class_tuning_1205.md` (master e592d216d). Leveling is out of scope. Other sessions push to master
often, so fetch and merge master before each merge. Never force-push. Sim logic fixes go to master before any
re-rank or re-sim (user, 2026-12-03).

## User rulings (2026-12-05)

1. Maelstrom Weapon: keep the per-rank reading (1/3/5/7/9% spell hit, 3/6/9/12/15% Lightning Bolt damage by talent
   rank). Keep it on notes.md "Need to Verify" as "confirm in game".
2. Prot Paladin presets: one seal on every boss, the one best across most bosses. No per-boss seal switch
   (Balanced's Seal of Righteousness won only on Vaelastrasz).
3. Re-rank the Enhancement shaman gear (every Enhancement report build) on the post-tuning sim.

## Fixes found since (do them)

4. Shadowmeld no longer opens stealth attacks. Client 71309: Ambush 11269, Garrote and Cheap Shot have
   ShapeshiftMask 0x20000000 (Stealth form 30) without Attributes_2 0x80000; Stealth applies the form through aura 36,
   Shadowmeld 20580 only applies aura 16 and 103. So `sim/rogue/rogue.go:229-232` `IsStealthed()` must not count
   Shadowmeld for these. Remove the Shadowmeld -> Garrote/Ambush lines from the rogue APLs (Subtlety, Combat Daggers,
   Seal Fate Daggers, Mutilate: `ui/rogue/apls/*.apl.json`, and their rotopt templates). Also land Blizzard's
   2026-11-10 hotfix "Fixed a bug granting Shadowmelded Druids access to Ravage and Pounce" (`sim/druid/prowl.go:55`,
   `known_differences.md:201`). Tests for both. Add both to Need to Verify as "client data, confirm in game"
   (notes.md:146 already asks this). Re-sim the race rows: Night Elf loses about 12 on Subtlety, about 19 on Feral.
5. Bear tank presets: the Lacerate keep-up line is dead because the filler line below casts the same spell
   (tank_rotations-20261205-3, `tools/rotopt/druid_tank.go:131-148`). Drop the keep-up line or the
   `lacerateRefresh` knob, regenerate the presets, and drop "refreshes Lacerate under 14 s" from the Changes text.
   Scores should not move.

Not in scope: Righteous Fury stays multiplicative (x1.8 with Holy x1.9) until a source settles it. The Imp GW
Enhancement row waits for the user's call.

## Publish

`stale.mjs`, `pipeline.sh hydrate/run/publish`, `tools/tankbench` for the paladin and bear presets,
`build_data.py`, `changes.py`, one Changes entry with the per-build moves. Run the results, fairness, gear and
tank auditors on what moved and resolve what this round fixes. Merge to master, `make dps-report-deploy`, check the
live page.

## Hand back

One message to the parent, under 250 words: master commit, deploy check, each item's result with numbers before and
after (DPS, race ranks, tank scores, the seal picked), gear changes per Enhancement build, what's left open. Then
stop.
