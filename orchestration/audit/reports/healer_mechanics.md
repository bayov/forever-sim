# Healer mechanics, pass 49

- Master: 86100bc47 (from aae89c250). Run: 2026-12-07. Result: quiet (no new findings).
- Client: 1.60.1.71309 (unchanged; `wago.py latest` and gate `client_build`). Blizzard: nothing newer than t/2438971
  (pass 48 checked 2026-12-07 13:07Z; not re-fetched). No new client build, so no verdict reopens.

## What changed (watched files, aae89c250..86100bc47)

| File | Change | Mechanic reached |
|---|---|---|
| `sim/shaman/talents.go` (ec95bcc0e) | Flurry: under Forever an item's chance-on-hit strike (`SpellFlagSuppressEquipProcs`) gives no Flurry when it crits | none: melee haste (Enhancement DPS), not a heal |
| `sim/shaman/talents.go` (86e2e0f32) | Maelstrom Weapon's damage per stack now a separate multiplier on Lightning Bolt (`DamageMultiplier`), not additive with Concussion | none: Lightning Bolt damage only; the loop at talents.go:710 touches `shaman.LightningBolt` only. Healing Wave / Lesser Healing Wave still only consume Maelstrom Ready! (unchanged) |
| `tools/healbench/req/priest_discipline.json` (11148d47d) | Devout Robe (16690) chest enchant 1254966 -> 1891 (Greater Stats) | none: stat-only enchant; Devout pieces unchanged, so the set count is the same |
| `tools/healbench/req/priest_holy{,_raid}.json` (1235c99bb) | Cloak 18510 enchant 1888 (Greater Resistance) -> 884 (Greater Defense); wand 15283 (random suffix) -> 22408 | none: stat-only enchant and a plain stat wand |

None of the new item or enchant ids (22408, 884, 1891) has item-specific code in `sim/` (grep of non-test Go).

## Spec tables

No spell, talent or set bonus changed for any healer; verdicts in `ref/healer_mechanics/verdicts.md` stand as of
pass 46.

## Engine

No engine file changed; pass 46's engine checks stand.

## Tests

Finding -10 (untested mechanics) stays open, unchanged this pass.
