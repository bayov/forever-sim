# Consumables pass 139 (master cf33db4164, client 1.60.1.71346)

Result: quiet. No new findings; the open ones (20261206-1, 20261205-1, 20261205-2) stand.

## Checked
- Watched files (ui presets/gear sets, mksettings, sim/core consumes/buffs/debuffs, sim/common, forever_enchants.go, assumptions_def.py) have no diff between bbf7b67419 and master.
- Client 71309 -> 71346 (builddiff.py): 16 consumable spell changes, 0 of 62 Forever enchants changed.
  - Instant Poison I-VI hits (18/28/40/61/85/106) and Deadly Poison I-V ticks (8/12/19/24/31) rose; sim/rogue/class_tuning_1207.go already holds the same values (Deadly V has no Forever rank).
  - Potion of Demon Slaying and Potion of Beast Slaying gained a second effect (aura 131); no preset uses them.
  - Maelstrom Weapon, Lone Wolf (20 -> 15) and Feral 3P bonus are class talent or set spells, not this pass's.
- scan.sh: only the known Phase 0 Revelation / Arcanum of Focus hits (see 20261205-1); counts unchanged.
- Class branches report huge "ahead" counts from stale diverged history; none has new commits in audited spec files.

## Open items
None new.
