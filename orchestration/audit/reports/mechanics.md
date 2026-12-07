# Mechanics pass 130 (2026-12-07, master 86100bc47, client 1.60.1.71309)

Why due: gate, 3 watched files changed since aae89c250 (sim/core/spell_outcome.go, sim/shaman/talents.go,
sim/testdata/report_hashes.txt). Findings: two new, both low.

## Get current

| Source | Newest | New? |
|---|---|---|
| Client (probe 300) | 1.60.1.71309 | no |
| Dev notes t/2360696 | 8 posts in the JSON stream, last 2026-11-04 19:35Z | no |
| Hotfixes t/2403040 | 17 posts, last 2026-12-05 02:13Z | no |
| Daily update / ledger | only 86e2e0f32 touched update_ledger.md (the Maelstrom line); no forever-update merge | read |

Blue tracker and wago.tools hotfix pushes were last read by pass 129 (about four hours earlier); not re-read.

## Commits triaged (`aae89c250..86100bc47`, sim Go and mksettings)

| Commit | Change | Verdict |
|---|---|---|
| 105545876 | sim/core: under Forever, Windfury Totem's strike (MH auto, IsWindfuryTotemAttack) takes outcomeMeleeSpecialHitAndCrit: no glance, no DW miss penalty, separate crit roll | Shared engine. Log-sourced (notes.md:67, settled 2026-12-07, user logs). From behind, which is every DPS preset, it's correct. From the front it uses the table where a block can land on a crit, though the engine's weapon-damage table stops the crit (mechanics-20261207-2, low). The old To Verify item at notes.md:186 is still there (mechanics-20261207-1, low). The only caller of OutcomeMeleeWhite is attack.go:601/636, so no other path skips the check. |
| ec95bcc0e | shaman: an item's chance-on-hit strike (SpellFlagSuppressEquipProcs) gives no Flurry under Forever | Class, log-sourced (user's Brain Hacker logs, 0/65). Matches the Maelstrom Weapon rule of 2026-12-06. No finding. |
| 86e2e0f32 | shaman: Maelstrom Weapon's Lightning Bolt damage is its own factor (1.05 x 1.75), not added to Concussion | Class. Client 71309: 408505 has only cost and cast-time aura 108 rows, so the damage bonus is server side. Concussion 16035 is aura 108 misc 0. Multiplying percent modifiers is the standing Forever rule. The OnStacksChange ratio update undoes itself cleanly when the stacks are spent. The per-stack value is still open as mechanics-20261205-4. |

## Knock-on

IsWindfuryTotemAttack is also read by the Flurry, Maelstrom, Unsealed Wrath, weapon-proc and dungeon-set code. None of them depends on the outcome function, and the Rage from a hit still follows the outcome, which now never glances.

## Open items

None new beyond the two findings.
