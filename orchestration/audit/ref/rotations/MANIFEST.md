# Rotation audit: reference files

- `baseline_bdc5bc0_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  bdc5bc098 (pass 105), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/bdc5bc098fb5/wowsimcli`). Moves
  against the a557c7f baseline (same reqs, new sim only, the six log rules of 5d35304c4): Fury -1.4 to -1.6%,
  Arms and Fury two-hand -0.2 to -0.6%, warlocks with a Succubus +0.7%; every other row within 0.5 DPS.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
