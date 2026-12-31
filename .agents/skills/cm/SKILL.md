---
name: cm
description: Commit all local changes with jj in topic commits and push master. Use when the user runs /cm or says "commit" or "push".
---

# Commit and push all local changes

This is forever-sim's own `cm`, which takes the place of the user-level `cm` skill
(`~/.claude/skills/cm`) in this repo. That skill's rules for picking what goes in and for the
message hold here too (its list of allowed repos doesn't apply). Below are only the
forever-sim steps.

Run every command from the root of the jj workspace or clone you work in.

## 1. See what changed

```bash
jj diff --stat | tail -60
jj diff --summary
```

jj tracks every file that isn't ignored. Besides the junk the user-level skill lists, look
for build output, binaries, big logs, rotopt result dumps and scratch scripts. Ask the user
before committing one. They usually want it deleted or added to `.gitignore`.

## 2. Commit by topic

Give each piece of work its own commit by listing its paths:

```bash
jj commit -m "Move custom presets into a Custom folder with a save modal" \
	ui/core/components/saved_data_manager.tsx ui/core/components/preset_tree.tsx \
	ui/scss/core/components/_saved_data_manager.scss
```

Some files go with the work that produced them:
- The generated item DB (`assets/database/*`) goes with the `assets/db_inputs/*` or
  `tools/database` change that regenerated it.
- A regear's `ui/*/gear_sets/*.json`, `ui/*/apls/*.apl.json` and `presets.ts` changes go
  together, with the `forever-wiki/` or `notes.md` lines that record the result.

Don't split a file that holds two topics. Put it in the commit it fits best. Skip a commit
when `jj diff --stat <paths>` prints "0 files changed", or you push an empty commit.

Messages also have no semicolons, and say what changed in domain words, like "Give the
Level 30 PvP preset the High HP gear" or "Fix Healing Stream ticks under Forever".

When a commit fails with "Could not acquire lock for index file" (another workspace's jj
command holds `.git/index.lock`), it usually went through anyway, but jj leaves a second,
divergent copy of the change. Check with `jj log -r 'master@origin..@'`. When the extra copy
has no description and `jj diff --from <its commit> --to @` shows no changes, `jj abandon` it.

## 3. Push

Other sessions push `master` too, so rebase on origin's first:

```bash
jj git fetch
jj rebase -b @- -d master@origin
jj bookmark set master -r @-
jj git push --remote origin --bookmark master
jj bookmark list --all master
```

Origin is `git@github.com:bayov/forever-sim.git`, over SSH, since git has no credentials
for the https URL. Don't pipe the push into `tail`, since that hides a refused push.

The push is done when `master` and `master@origin` show the same commit. Ignore
`master@upstream`: that's the wowsims repo we forked, and we never push there.

When the rebase conflicts, resolve it in that commit and test before the push. When the
push is refused because origin moved, fetch, rebase and push again. When jj refuses to move
`master` backwards or sideways, stop and tell the user. Don't pass `--allow-backwards`.
When GitHub rejects the push (a file over 100 MB, say), tell the user what it said.

## 4. Report

Tell the user each commit's ID and message, and that origin's `master` matches.
