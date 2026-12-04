# Results pass (master bebbff3ab8)
Watched changes since c71804655: sim/core/racials_forever.go (Touch of the Grave: AOE-dot casts such as Consecration/Blizzard/Rain of Fire no longer roll; landed hits on the cast moment still do), sim/shaman/windfury_weapon.go (comment only, log evidence), sim/testdata/report_hashes.txt (paladin hashes follow the ToG change).
Shared run (68, 20k, seed 1) vs published: 46 of 68 over 0.5, max +6.2 (rogue combat-daggers), all +0.3 to +0.7% lifts from earlier master commits since the 4f9d0c887 re-sim. Undead paladin (+3.3) moves like the non-undead ones, so the ToG change is not distinguishable from noise.
No new findings. results-20261203-1 (Enhancement rings/boots) stays open.
