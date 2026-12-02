# healer_rotations: pass 34, master 1a6cd9c6e (2026-12-02)

Since 3523065f4: the Balance rework (8d1932fb5: Dreamstate on Moonfury's square, Starlight Wrath, Moonkin 10%),
98574786e (two elixirs of one stat count the stronger only), 179fa0c93 / 01cf2cc92 (haste counted once),
shaman Windfury/totem/proc changes (c52117249, b35c343b5, e59cadba3, 746cead3f), Seal of Command, hunter and mage
fixes. No healer APL, healbench request, heal spell, encounter file or healbench main.go changed.
The druid requests (`05302001--5253005153113051`) take no Moonfury/Dreamstate point and Innervate themselves,
so the Balance rework does not reach them (druid raid rows are byte-identical).

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, all 63 rows: 42 moved.

| group | rows | carry change vs ref | cause |
|---|---|---|---|
| tank-role, all 5 requests | 35/35 | -0.002 to -0.089, mean about -0.040; tank deaths +2 to +11 pts | 98574786e: bench tank (warrior_protection) loses Greater Fortitude's 400 Health beside Phalanx |
| shaman_restoration_raid | 7/7 | Chromaggus -0.025, rest -0.013 to +0.009 | mixed sign; shaman totem/Windfury commits reshuffling the stream |
| druid/paladin/priest raid | 21/21 | identical | - |

Largest tank-role moves: paladin_holy Magmadar 1.799 -> 1.710, Onyxia 1.227 -> 1.163; shaman_restoration Golemagg
1.850 -> 1.786; priest_discipline Golemagg 1.950 -> 1.888. Ragnaros and Chromaggus OOM points unchanged in kind
(Disc still OOMs at 106 s, Holy at 114 s on Chromaggus; findings 20261104-2 and 20261125-1 hold).

Cause confirmed by healbench built at 98574786e~1 vs 98574786e (shaman_restoration tank): Onyxia 1.328 -> 1.292,
Broodlord 0.926 -> 0.882, Vaelastrasz 0.861 -> 0.839; master 1.301 / 0.875 / 0.834.
New ref/healer_bench/summary.tsv written from this run.

## Rotation lines
No rotation line changed, so the step-3 checks from passes 28-33 still hold; no new one-line A/Bs this pass
(the move is in the shared tank, not in any healer's mana or overheal pattern: eh_per_mana and overheal moved
under 0.1 and 2 pts). Open findings 20261125-1, 20261124-1, 20261118-1, 20261115-1, 20261104-2 are not fixed.

## Findings
- healer_rotations-20261202-1 (low): tank-role bench moved with 98574786e; root cause is tank_mechanics-20261202-1.

(Setup note: `make sim/core/proto/api.pb.go` with ~/go/bin on PATH is still needed before the healbench build.)
