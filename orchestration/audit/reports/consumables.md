# Consumables pass 133 (master 3d9be5f2b)

Due: 10 rogue Phase 0 gear sets changed since ba4bd132d (two new alliance sets, swaps in the others). No presets.ts, mksettings or sim file moved; no new wago build (client 1.60.1.71309).

## Findings
None new.

## Checked
- scan.sh on master: banned list shows only the known Phase 0 Revelation / Arcanum of Focus 2544 lines (open as consumables-20261205-1); no rogue lines in it. Counts unchanged (minor-armor effects 3 as before, totems as ruled).
- Rogue sets' enchants: 1248599 Superior Agility bracer (Stratholme formula drop), 1248640 gloves Superior Strength, 1249059 neck Agility, 1219587 cloak Agility (Beneris vendor) all exist in forever_enchants.go and phase0_enchants.json with a launch source. Others (1508, 1891, 1887, 1900, 2543, 2564) are Era ids. Legality belongs to the gear pass; no Revelation or raid-only enchant on any rogue set.
- Open items consumables-20261206-1, -20261205-1, -20261205-2 and -20261202-1 still stand; the changed files do not touch them.
- Not done: no sims (none needed).

No open items beyond the findings file.
