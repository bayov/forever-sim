# Rotation audit: reference files

- `baseline_d7ac19d_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  d7ac19d25 (pass 96), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/d7ac19d259a3/wowsimcli`). Moves since
  001cdfc3c: feral -10 (Shadowmeld no longer opens Ravage, d3a6d1874); see reports/rotations.md.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
