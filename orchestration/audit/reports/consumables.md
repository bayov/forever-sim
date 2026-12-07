# Consumables pass 134 (master d20ea619b)

Due: 21 Phase 0 gear sets changed since 3d9be5f2b (balance, ele, feral, hunter, plus bear/resto sets out of scope). No presets.ts, mksettings or sim file moved; no new wago build (client 1.60.1.71309).

## Findings
None new.

## Checked
- scan.sh on master: banned list shows only the known Phase 0 Revelation 1248805 / Arcanum of Focus 2544 lines on casters (open as consumables-20261205-1). Counts as pass 133 (minor-armor effects 3: Curse of Recklessness, Faerie Fire, Tallstrider Dust Cloud; the pet cloud shares the slot by design).
- Enchant ids per DPS set, old vs new: balance, ele, feral unchanged. Hunter BM/BM alliance swapped 2543 for 1508, LW/LW horde swapped 2543 for 1508; MM, SV unchanged. 1508 and 2543 are Era ids already used by other Phase 0 sets; no Revelation, no raid-only enchant on hunter or feral.
- Open items consumables-20261206-1, -20261205-1, -20261205-2 and -20261202-1 still stand; the changed files do not touch them.
- Not done: no sims (none needed).
