# tank_fairness pass 46

Master 001cdfc3c (last: dcd34ff4c, pass 45). Due: forced, after the Dec 4 / Dec 7 class tuning round
(c871ce50b..001cdfc3c). Tank inputs that moved since pass 45: the paladin re-tune (1756f280c) and the bear re-tune
(92cb8bcfe). No tank sim code changed in the range (`sim/` diff: only tests and elemental shaman), so the warrior and
Warden rows are pass 45's (3,000 iterations, seed 1). Re-benched the changed requests, six scoring bosses, 1,000
iterations, seed 1 (machine shared): paladin Max threat (= Balanced) and Max survival, bear Max threat and Balanced, and
a Seal of Fury variant of paladin Balanced. Note: tankbench needs `go build -tags with_db`, or every request fails with
"No item with id".

Not quiet: one new finding, two resolved.

## What changed (step 1, same terms)

| change | reaches a tank preset? | fair? |
|---|---|---|
| 1756f280c paladin Max threat: Seal of Righteousness (was Fury) | yes, +159 at w 1/3 (worker, paired 10k) | rotation choice, equal |
| 1756f280c paladin Balanced: Max threat's whole request and gear file, byte for byte | yes | equal terms; but see -20261205-2 |
| 1756f280c paladin Max survival: talents `05005-25300102413001531-5023` (old Balanced's), Seal of Fury, own gear | yes, +32 at w 3 | equal |
| 92cb8bcfe bear Max threat: Primal Bite / Lacerate timed to Windfury Totem, Lacerate under 14 s, no Barkskin | yes, +38 at w 1/3 | rotation choice, equal |
| 92cb8bcfe bear Balanced | notes only; 3834.7 against 3836.2 | - |

Consumables, raid buffs, races, levels and reaction time untouched in every request.

## Ranking (six-boss mean, own weight)

| weight | order | scores |
|---|---|---|
| Max threat (w 1/3) | Bear, Paladin, Warrior, Warden | 5301 / 5224 / 4823 / 3409 |
| Balanced (w 1) | Paladin, Bear, Warrior, Warden | 4491 / 3835 / 3658 / 2156 |
| Max survival (w 3) | Paladin, Bear, Warrior, Warden | 2787 / 2075 / 1893 / -283 |

Paladin and bear: pass 46, 1,000 iterations, seed 1 (bear Max survival pass 45). Pass 45: 5267 / 5065 / 4823 / 3409,
4356 / 3841 / 3658 / 2156, 2745 / 2067 / 1893 / -283. Order unchanged; the bear's Max threat lead fell from 4% to 1.5%.

Balanced TPS: bear 2600, paladin 2479, warrior 2193, Warden 1673. Healing needed: warrior 389, paladin 387, bear 585,
Warden 598 (the paladin's Balanced now takes Max threat's SoR build, so its healing needed rose 276 -> 387).

## Spread (step 2)

- Paladin leads Balanced by 17% over the bear, 23% over the warrior; Max survival by 34% over the bear, 47% over the
  warrior. Cause unchanged from pass 45: Blizzard's Dec 7 tuning (Righteous Fury 80% threat, Improved Righteous Fury
  12%, Seal of Fury absorbing the whole hit), sourced, taken as real; the re-tune added +159 / +117 / +25. Finding
  -20261104-2 (paladin damage taken) stands. The Anniversary logs (no paladin main tank on any boss file) predate the
  tuning, so they neither confirm nor contradict it.
- Bear: second at Balanced and Max survival, first at Max threat by 77 (1.5%).
- Warden: last everywhere (standards 40, real class gap).

## Each preset at its own weight (step 3)

| spec | w 1/3: MT / Bal / MS build | w 1 | w 3 |
|---|---|---|---|
| paladin | **5224** (MT = Bal) / 4101 | **4491** (MT = Bal) / 3773 | 2291 (MT = Bal) / **2787** |
| paladin, Balanced on Seal of Fury | 5065 | 4475 | 2706 |
| bear | **5301** / 4942 | 3747 / **3835** | -914 / 512 / **2075** (pass 45) |
| warrior, Warden | as pass 45, each wins its weight | | |

- Paladin Max survival now wins w 3 by 81 over the best other build: -20261205-1 resolved (1756f280c).
- Paladin Balanced is Max threat's build, so -20261126-3 is resolved by construction, but the paladin now ships two
  presets that are one build (new -20261205-2). Its Seal of Righteousness wins w 1 by +15.5 here (worker: +27 / +24
  paired 10k), all of it Vaelastrasz (+241); Seal of Fury wins Broodlord, Chromaggus, Golemagg and Onyxia (-9 to -76).
- Bear: each preset wins its weight (Max threat's new WF timing keeps Balanced ahead at w 1, +88).

## Findings

- New: tank_fairness-20261205-2 (low) paladin Balanced = Max threat byte for byte; its seal rests on Vaelastrasz alone.
- Resolved: -20261205-1 (paladin Balanced beat Max survival at w 3), -20261126-3 (paladin Max threat beat Balanced at w 1).
- Updated: -20261105-1 (potion action still absent after the re-tune; decides no place).
- Still open, unchanged: -20261126-2 (price coverage), -20261124-1 (Stoneform), -20261104-2 (paladin damage taken,
  user calls), -20261104-5 (legacy request).

Baseline `ref/tank_fairness/summary.tsv`: paladin and bear Max threat / Balanced and paladin Max survival rows replaced
with this pass's (1,000 iterations, seed 1); the others stay pass 45's (3,000, seed 1).
