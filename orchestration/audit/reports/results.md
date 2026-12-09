# Results pass (master bdc5bc098)

- Shared run (20k, seed 1) vs builds.json: all 68 builds within 1.3 DPS (max warlock__destruction +1.3, hunter__survival-wolf +0.9). No unexplained gap.
- Moves vs previous shared run (17 builds), explained by 5d35304c4 (six rules from the user's Forever logs) and the re-sim 9380ad279, sizes equal to the commit message:
  - Fury -15.7 (3 builds), Fury 2H -2.6 to -5.5, Arms -3.6 to -5.2 (Rage and Unbridled Wrath/Flurry rules).
  - Demonology +6.9, Destruction +6.1, Affliction Shadow Bolt +6.2 (demon melee crit = warlock spell crit).
  - All other builds moved under 0.5, as expected (rules reach only Rage users and demons).
- vs_published.txt (metas) still shows the known meta lag (results-20261206-1), unchanged.
- Open findings unchanged (results-20261208-1, -20261207-3, -20261207-2).
