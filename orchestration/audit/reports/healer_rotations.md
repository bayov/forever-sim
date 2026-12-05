# healer_rotations: pass 38, master dcd34ff4c (2026-12-05)

Since b15ab7057, the watched changes (11 files; the Dec 4 Blizzard class tuning, live Dec 7, t/2438971):
- `sim/paladin/holy_shock.go`, `holy_talents.go` (00e0ab66f): Holy Shock's base heal x1.2 and Oath of Light's
  per-level bonus x1.5 under Forever (600 Holy Light / 172.5 Flash of Light / 345 Holy Shock at 60).
- `sim/paladin/holy_shield.go`, `righteous_fury.go`, `seal_of_fury.go` (5f986aae7): Protection only.
- `sim/druid/bear*.go`, `talents.go` (6fe526031): bear tuning (Natural Reaction, Thick Hide defense); no heal path.
- `sim/priest/talents.go` (22419e204): Shadow Weaving, Improved Mind Flay; no heal path.
- `sim/shaman/talents.go`, `item_sets_pve.go` (6fa538cb2): Maelstrom Weapon, Call of Thunder, Lightning Mastery,
  Elemental T1 5P; no heal path.
- Also on master: mage T1 5P and talents (0b5449ddb); the Frost mage filler's raid rows did not move, so they
  don't reach it.
No healer APL, healbench request, encounter file or healbench main.go changed.

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, 63 rows: 49 byte-identical, 14 moved, all
Holy paladin (cause: 00e0ab66f by elimination, the only change on a paladin heal path; not bisected). Ref
`ref/healer_bench/summary.tsv` rewritten on dcd34ff4c.

| row | carry ref -> now | mana left | oom_at | tank / other deaths |
|---|---|---|---|---|
| paladin_holy golemagg | 1.870 -> 1.953 | 4823 -> 4954 | (408) -> (481) | 0 / 0 |
| paladin_holy magmadar | 2.000 -> 2.073 | 4988 -> 5022 | | 0 / 0 |
| paladin_holy chromaggus | 0.879 -> 0.931 | 673 -> 913 | (124) -> (136) | 29.9 -> 9.4% / 24.7 -> 6.3% |
| paladin_holy onyxia | 1.400 -> 1.448 | | | 0 / 0 |
| paladin_holy ragnaros | 0.615 -> 0.642 | 3126 -> 2919 | | 92.3 -> 85.8% / 87.0 -> 78.6% |
| paladin_holy broodlord | 0.996 -> 1.017 | | | 2.2 -> 1.1% / 1.9 -> 1.0% |
| paladin_holy vaelastrasz | 0.895 -> 0.912 | | | 12.7 -> 9.5% / 3.6 -> 1.8% |
| paladin_holy_raid ragnaros | 1.585 -> 1.608 | | | 0 / 0 |
| paladin_holy_raid (other 6) | within 0.013 | | | unchanged |

A Blizzard-settled buff that raises carry with no rotation change: no finding. Paladin tank Chromaggus other
deaths drop to 6.3% (still over the 5% floor, down from 24.7%).

## Rotation lines tried (paired, 1,000 it, default seed, own boss lengths)
Holy Shock is the line the tuning touched; its gate is "whoever is under 50% health".

| variant | paladin_holy tank (onyx/brood/chrom/golem/mag/rag/vael) | paladin_holy_raid |
|---|---|---|
| now (50%) | 1.448 / 1.017 / 0.931 / 1.953 / 2.073 / 0.642 / 0.912 | 1.244 / 1.139 / 1.426 / 3.097 / 2.038 / 1.608 / 1.216 |
| under 70% | 1.470 / 0.965 / 0.923 / 1.916 / 2.058 / 0.622 / 0.893 | 1.185 / 1.094 / 1.423 / 3.076 / 2.047 / 1.577 / 1.223 |
| under 90% | 1.423 / 0.984 / 0.920 / 1.917 / 2.062 / 0.625 / 0.920 | 1.205 / 1.075 / 1.424 / 3.066 / 2.075 / 1.543 / 1.217 |

Both lose on most bosses in both roles: the 50% gate stands after the +20%.

Mana side, paladin_holy tank: Chromaggus -dur 180 0.795 (OOM 137 s), 300 0.690 (OOM 144 s); Golemagg 180 1.275
(3439 left), 300 1.127 (2548 left). Chromaggus past its own 115 s is a long heavy tank fight that every tank
healer loses (see -20261104-2, -20261125-1); no new finding.

## Findings
None new. Open findings unchanged by this pass (no request, APL or filler change touched them).
