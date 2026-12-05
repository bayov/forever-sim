# Rotation audit: reference files

- `baseline_dcd34ff_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  dcd34ff4c (pass 94), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/dcd34ff4c758/wowsimcli`). Moves since
  fb177b9 are the Dec 4/7 class tuning round (rogue, hunter, Enhancement/Elemental, Shadow): see reports/rotations.md.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
