# healer_rotations: pass 36, master bebbff3ab (2026-12-04)

Since 39c0f8df0 (state's last.master c71804655): the only watched change is a comment in
`sim/shaman/windfury_weapon.go` (log evidence for the 20% imbue chance; no code change). Also on master:
Touch of the Grave rolls nothing on area casts (`sim/core/racials_forever.go`, a2fd6e654; damage racial, no heal
path), report hashes, item faction tags. No healer APL, healbench request, encounter file or healbench main.go
changed.

## Baseline
`tools/audit/healer_rotations/baseline.sh`, 1,000 it, default seed, all 63 rows (9 requests x 7 boss files, own
role, `-carry`): 63 of 63 byte-identical to `ref/healer_bench/summary.tsv` (pass 35). Ref unchanged.

Still failing at the fight's own length (unchanged from pass 35): Disc tank Chromaggus OOM 103 s (0.902), Holy
priest tank Chromaggus OOM 109 s (0.939, other deaths 7.0%), paladin_holy Chromaggus tank deaths 28.5%, every
tank healer on Ragnaros (tank deaths 88-95%).

## Rotation lines
No rotation line changed, and no input to the healers moved, so the pass-35 A/B results stand (Wild Growth gate
x0.75 +0.014 mean, 20261115-1). Nothing new tried.

## Findings
No new findings. All open findings unchanged; none fixed on master.

Note: a fresh session needs `protoc -I=./proto --go_out=./sim/core ./proto/*.proto` before the healbench build
(setup.sh installs protoc but doesn't generate the Go protos).
