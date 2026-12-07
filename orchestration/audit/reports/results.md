# Results pass 130 (master 3d9be5f2b, 2026-12-07)

Why due: 44 watched files changed, all from the rogue gear re-rank (requests, race requests, gear sets, metas) plus one hidden_items.json line (Speedy Racer Goggles). `git diff ba4bd132d 3d9be5f2b -- sim proto tools/rotopt/mksettings` is empty, so no sim change.

Checked: shared 20k seed-1 run (68 requests) against the metas' verify.dps, published.dps and builds.json.

| Rogue build | mine | meta verify | published.dps / builds.json |
|---|---|---|---|
| Combat Swords | 1011.7 | 1010.9 | 945.1 |
| Seal Fate Swords | 1036.2 | 1035.7 | 983.4 |
| Combat Daggers | 950.4 | 950.1 | 899.6 |
| Seal Fate Daggers | 994.5 | 994.1 | 945.3 |
| Mutilate | 954.4 | 954.0 | 957.0 |
| Subtlety | 1020.1 | 1019.9 | 1026.3 / 1022.9 |

Conclusion: re-ranked requests reproduce within 0.8. The dashboard lags until the next republish (finding results-20261206-1, updated). Drift check and unread fields not rerun this pass.
