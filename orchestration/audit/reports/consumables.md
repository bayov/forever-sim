# Consumables pass 122 (master 1a6cd9c6e, previous 3523065f4)

Moved (11 files): standards.md, enchant_effects.go, forever_item_procs.go, item_effects.go, crafted.go, forever_dungeon_sets.go, buffs.go, consumes.go, assumptions_def.py, balance_druid/presets.ts, enhancement_shaman level60_phase0 gear.

## Findings
- consumables-20261202-1 (medium, estimated): consumes.go now counts only the strongest elixir per stat (user ruling 2026-12-01). Ferocity's 18 Agility adds nothing beside Mongoose or Cunning (25), in rogue, warrior, feral, hunter, Ret and Enhancement presets. Not sim-measured (no sims this pass).

## Verified
- consumes.go: Phalanx health 400 and the health elixirs take the max; Intellect now max(Cunning 25, elixir); values unchanged (Mongoose 25, Greater Agility 25, Giants 25, Juju 30, Ferocity 18/18, Fortitude 120/200/400). Arithmetic matches the earlier per-elixir values.
- buffs.go: Windfury Totem roll rules (comments plus Shank flag); no buff value changed. Standards 17 and 44 match the code.
- enchant_effects.go: Revelation (Lightning Overload copies, missile spend) is mechanics only; no value changed.
- item procs: Shimmering Platinum Warhammer 2.05 PPM, Soul Breaker 1.85, Shell Launcher 3.75 (EV-cited); crafted 2-piece adds 2% spell hit under Forever. Not consumables.
- Balance druid presets.ts: talent strings and comments only; its consumes unchanged.
- Enhancement phase 0 gear: boots 22240 -> 14616, ring 275977 -> 19325; enchants unchanged. Item legality belongs to the gear pass.
- assumptions_def.py: Seal of Command and Windfury rewording only; natural_flask_zone desc still stale (open consumables-20261125-1).
- scan.sh: banned list is the Phase 0 gear 2544/Revelation items (gear pass owns), no Revelation outside shamans, no multi-crit elixir presets, no non-synthetic trinket changes beyond the known Phase 0 real trinkets. Counts: minor-armor effects 3 (known, consumables-20261125-2). Note: the pass doc's Salvation count line is stale (Salvation removed 2026-10-30, mksettings main.go:72), and the enhancement raid's weapon totem is Flametongue per the 2026-10-16 ruling.
- Client still 1.60.1.71139 (state note); no wago probe run this pass.

## Open items
consumables-20261202-1, 20261125-2, 20261125-1, 20261110-1.
