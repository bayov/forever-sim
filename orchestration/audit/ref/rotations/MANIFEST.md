# Rotation audit: reference files

- `baseline_1a6cd9c_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  1a6cd9c6e (pass 89), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/1a6cd9c6e03c/wowsimcli`). Moves since
  9c69e1c are sim changes (Balance rework 114344, haste rules, Windfury Totem rolls, poisons, Decimation, item procs): see reports/rotations.md.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
