# Healer mechanics, pass 47

- Master: d20ea619b (from 3d9be5f2b). Run: 2026-12-07. Result: quiet (no new findings).
- Client: 1.60.1.71309 (unchanged; gate `client_build`). Blizzard: nothing newer than t/2438971 (checked
  2026-12-07T00:57Z). `orchestration/update_ledger.md`: no content change in 3d9be5f2b..d20ea619b.

## What changed (watched files, 3d9be5f2b..d20ea619b)

Only the four healbench requests, from the Restoration gear re-rank (b27b63e31, 9b910ab67, merged in c16717cec).
No heal, talent, rotation or engine file moved.

| File | Change | Mechanic reached |
|---|---|---|
| `tools/healbench/req/druid_restoration{,_raid}.json` | Feralheart Vest/Wraps -> Embrace/Bindings (same set 1667, still 6 pieces); Staff of Metanoia + 2H Spellblasting (1219580, +65 SP, tested in `sim/core/forever_enchants_test.go`); Drape of Recovery, Elderwild Waistcord, Blessed Band of Light, Rune Band of Wizardry, Orb of the Darkmoon; head Arcanum of Focus (2544); cloak Minor Resistance (2), chest Thick Armor Kit (18) | none: all plain stat items, set count unchanged, enchants are stat-only |
| `tools/healbench/req/shaman_restoration{,_raid}.json` | Pauldrons -> Mantle of The Five Thunders (same set 1679, still 6 pieces); Jeweled Amulet of Cainwyn, Hide of the Wild (cloak Resistance 903), Fordring's Seal, Band of Mending, Gift of the Elven Magi | none: plain stat items, set count unchanged |

None of the new items carries an on-use, proc or item-specific code in `sim/` (grep of every new id).
The cloak and chest enchant choices (resistance, armor kit on a healer) are a gear-ranking question for the gear
auditors, not a mechanic; noted here only.

## Spec tables

No spell, talent or set bonus changed for any healer; verdicts in `ref/healer_mechanics/verdicts.md` stand as of
pass 46.

## Engine

No engine file changed; pass 46's engine checks stand.

## Tests

No new heal or talent, so no new untested mechanic.
