# Results pass, master 001cdfc3c (Dec 5 2026, forced after the Dec 4/7 class tuning)

Shared run (68 requests, 20k, seed 1, CLI 001cdfc3c2fc) against builds.json and the metas: all within 1.1 DPS (noise). Open finding
results-20261205-1 is resolved (metas set in 662010109, 001cdfc3c). Drift and unread fields not rerun.

## Subtlety 795 -> 1026 (rank 3 of the default builds, behind Feral 1045 and Enhancement 1038)

Paired runs, 20k seed 1, current binary, the committed request with parts swapped:

| Request | DPS |
|---|---|
| old APL, old poisons (the 795 request) | 985.3 |
| new APL, old poisons | 1025.4 |
| old APL, new poisons (Instant main, Deadly off) | 986.0 |
| committed | 1026.5 |

So the new Garrote-from-Vanish/Shadowmeld line (and the 4-point Slice and Dice, 3-point Rupture, Hemorrhage swing timing) is +40; the
other +190 over the published 795 is sim code already on master (aab9b8573 and earlier: Hemorrhage 145/210%, x1.40 to Rupture and Garrote, Garrote and Rupture x1.18, Death Mark cap x1.5, poisons).

Damage breakdown (summ.py): autos 29.2% (main 15.8, off 7.9, Blade Flurry-class extras 5.5), Death Mark payout 19.0%, Hemorrhage 18.7%,
Deadly Poison 6.6%, Rupture 11.0% (ranks 3-5 by points), Garrote 3.3%, Instant Poison 3.2%, Eviscerate 2.9%, Ambush 2.0%.
Checks: 2 Vanish + 2 Shadowmeld a fight (10 s / 2 min cooldowns respected, standards 13); Garrote 1.9 a fight, Ambush 2.0; Death Mark
9.2 payouts a fight at avg 3,820, never stores its own hit and cannot crit; Hemorrhage's x1.40 and Garrote/Rupture x1.18 each applied once.
No double count found. Open risk: finding results-20261205-2 (Death Mark cap x1.5 read onto the whole cap, about 65 DPS, unverified).

## Others

- Enhancement 953 -> 1038: 6fa538cb2 (Maelstrom Weapon +15% a stack on the bolt at 5/5, spell hit +9%); Lightning Bolt 12.0%, Chain-style Lightning Shield and totem shares plausible. Imp GW is now bit-identical to Level 60 (finding -3, low).
- Lone Wolf 1089 -> 995: Arcane Shot x0.7 (Arcane is 16.9% of Lone Wolf, 14.5% MM), Lone Wolf 20 -> 15%, Mark 143 -> 90, Trueshot 100 -> 90; MM -40 and the BM/SV moves fit the same lines. Lone Wolf is rank 4.
- Rogue "low" settled note no longer holds (Mutilate 957 rank 7, Subtlety rank 3).
