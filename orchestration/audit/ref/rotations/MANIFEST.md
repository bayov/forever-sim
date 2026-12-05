# Rotation audit: reference files

- `baseline_fb177b9_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  fb177b9cb (pass 93), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/fb177b9cbef5/wowsimcli`). Moves since
  39c0f8d are gear (Destiny on Arms and Ret, Blackhand's Breadth for Chained Essence, Enhancement rings) and sim changes
  (replenish category 30, Libram of Law on Judgement of Command, Oath of Light 60 min): see reports/rotations.md.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
