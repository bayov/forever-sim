# Rotation audit: reference files

- `baseline_a557c7f_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  a557c7f2e (pass 104), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/a557c7f2ec44/wowsimcli`). Moves
  against the 86100bc baseline (new reqs and new CLI together): Enhancement +2.6 to +3.2% (trinket and waist re-pick,
  Forever proc fixes), Ret/Shock Ret/Sub Holy about +1.5% (Goblin Land Mine, Holy Strength timing); casters flat.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
