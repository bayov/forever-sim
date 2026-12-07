# Rotation audit: reference files

- `baseline_86100bc_3000it_seed424242.tsv`: DPS of every `tools/dps_report/req/*.json` preset on master
  86100bc47 (pass 103), all 68 rows, 3000 it, seed 424242 (CLI `/tmp/audit-cache/cli/86100bc47acd/wowsimcli`). Moves since
  aae89c250 (same reqs, old vs new CLI): Windfury Totem's strike as a special (105545876), +0.4% to +5% on every melee
  build with the totem; Enhancement also Maelstrom Weapon x Concussion and no Flurry from item proc crits; see reports/rotations.md.

## Not committed (kept locally, re-create as needed)

- Built CLIs. Re-create with
  `AUDIT_TREE=<checkout> AUDIT_WORK=<scratch> tools/audit/rotations/build_cli.sh cli_<sha>`.
  - Keep the previous pass's CLI for `regress.py`. To rebuild an old one, use
    `git worktree add --detach <dir> <old-sha>`, then run `build_cli.sh` with `AUDIT_TREE=<dir>`.
- Generated Go protos (`sim/core/proto/*.pb.go`). `build_cli.sh` regenerates them with protoc.
- No client db2 tables are used by this audit.
