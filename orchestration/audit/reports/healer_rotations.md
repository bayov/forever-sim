# healer_rotations: pass 37, master fb177b9cb (2026-12-05)

Since bebbff3ab, the watched changes (13 files, commits 9855e5fac and f430903bd):
- `sim/shaman/healing.go`: Riptide costs 150 / 180 / 230 (client 70790) instead of round(0.6 x old) = 147 / 180 / 231.
- `sim/paladin/holy_talents.go`: Oath of Light lasts 60 min under Forever (was 5 min; matters only past 300 s).
- `sim/paladin/items.go`, `soc.go`: Libram of Law raises Judgement of Command (Retribution; no heal path).
- `tools/healbench/req/paladin_holy{,_raid}.json`: ring 18103 (Band of Rumination) -> 22433 (Don Mauricio's Band
  of Domination), the Phase 0 ring re-rank (+0.3 EHPS-scale per its commit); bis lists of every healer re-ranked
  (finger slot only; no other healer request changed).
- Also on master, not watched but reaching the bench: `sim/mage/mana_gem.go` and `sim/core/consumes.go` give mana
  gems, Demonic Rune and Healthstones spell category 30's shared 60 s cooldown; the camp Mana Well's mp5 is now an
  EnergizeMP5 (healbench isn't a camp fight).
No healer APL, encounter file or healbench main.go changed.

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, 63 rows: 22 byte-identical (every tank row
of druid, Disc and Holy priest), 41 moved. Ref `ref/healer_bench/summary.tsv` rewritten on fb177b9cb.

| group | rows moved | over 0.02 | cause |
|---|---|---|---|
| raid rows, all 4 requests | 28 | 10 | Frost mage filler's mana gem now on the 60 s category CD (confirmed, below) |
| paladin_holy tank | 7 | 0 (max +0.014 Golemagg) | ring swap; Oath 60 min |
| shaman_restoration tank | 6 | 0 (max +0.002) | Riptide cost +3 / -1 mana |

Raid moves over 0.02 carry: druid Magmadar 2.226 -> 2.292, Vaelastrasz 1.372 -> 1.413; priest Golemagg
3.240 -> 3.188, Broodlord 1.194 -> 1.146, Ragnaros 1.747 -> 1.720; shaman Golemagg 3.069 -> 3.023, Onyxia
1.255 -> 1.226, Magmadar 2.237 -> 2.216; paladin Broodlord 1.106 -> 1.140, Golemagg 3.052 -> 3.084.
No death floor verdict flipped (raid other deaths 0-2.6%).

Confirmation: master built with the pre-9855e5fac `sim/mage/mana_gem.go` (scratch worktree) gives the old ref
exactly on druid raid Magmadar 2.226, priest raid Golemagg 3.240, shaman raid Golemagg 3.069; paladin raid
Broodlord 1.117 (ref 1.106, rest = its ring). Filed as an update on 20261124-1 (filler moves the raid bench).

Still failing at the fight's own length: paladin_holy Chromaggus tank deaths 29.9% (673 mana left,
projected OOM 124 s), shaman Chromaggus 5.4% tank deaths, every tank healer on Ragnaros (88-95%); Disc and
Holy priest tank Chromaggus rows unchanged (20261104-2, 20261125-1).

## Rotation lines
No rotation line changed. The Riptide cost change is 1-3 mana a cast (shaman tank rows within 0.002), and the
Oath duration can't matter inside 300 s, so the earlier A/B results stand (Wild Growth gate x0.75 +0.014 mean,
20261115-1). Nothing new tried.

## Findings
No new findings. 20261124-1 updated (fourth filler-driven move, through the mage's code this time). No open
finding fixed on master.

Note: a fresh session needs `make sim/core/proto/api.pb.go` before the healbench build.
