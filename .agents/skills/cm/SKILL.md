---
name: cm
description: Commit all local changes with git in topic commits and push master. Use when the user runs /cm or says "commit" or "push".
---

# Commit and push all local changes

This is forever-sim's own `cm`, which takes the place of the user-level `cm` skill
(`~/.claude/skills/cm`) in this repo. That skill's rules for picking what goes in and for the
message hold here too (its list of allowed repos doesn't apply). Below are only the
forever-sim steps.

Run every command from the root of the git worktree or clone you work in ("Where to work" in
`CLAUDE.md`). A worktree sits on a detached HEAD, and that's fine: we push `HEAD:master`.

## 1. See what changed

```bash
git status --short
git diff HEAD --stat | tail -60
```

New files show as `??`. Besides the junk the user-level skill lists, look for build output,
binaries, big logs, rotopt result dumps and scratch scripts. Ask the user before committing
one. They usually want it deleted or added to `.gitignore`.

## 2. Commit by topic

Give each piece of work its own commit by listing its paths. `git add` is what takes in new
files, and naming the paths again in the commit leaves out anything else that was staged:

```bash
git add ui/core/components/saved_data_manager.tsx ui/core/components/preset_tree.tsx
git commit -m "Move custom presets into a Custom folder with a save modal" -m "<attribution>" -- \
	ui/core/components/saved_data_manager.tsx ui/core/components/preset_tree.tsx
```

Every message ends with the session's attribution lines (its `Claude-Session:` line), in a
paragraph of their own.

Some files go with the work that produced them:
- The generated item DB (`assets/database/*`) goes with the `assets/db_inputs/*` or
  `tools/database` change that regenerated it.
- A regear's `ui/*/gear_sets/*.json`, `ui/*/apls/*.apl.json` and `presets.ts` changes go
  together, with the `forever-wiki/` or `notes.md` lines that record the result.

Don't split a file that holds two topics. Put it in the commit it fits best.

Messages also have no semicolons, and say what changed in domain words, like "Give the
Level 30 PvP preset the High HP gear" or "Fix Healing Stream ticks under Forever".

When git says another process holds `index.lock`, wait and run the command again. Each worktree
has its own index, so the other process works in yours: find it before you delete the lock.

## 3. Push

Other sessions push `master` too, so rebase on origin's first:

```bash
git fetch origin master
git rebase origin/master
git push origin HEAD:master
git rev-parse HEAD origin/master
```

Origin is `git@github.com:bayov/forever-sim.git`, over SSH, since git has no credentials
for the https URL. Don't pipe the push into `tail`, since that hides a refused push.

The push is done when `HEAD` and `origin/master` print the same commit. Ignore the `upstream`
remote: that's the wowsims repo we forked, and we never push there.

The rebase stops when files are uncommitted. Commit them, or add `--autostash` for edits that
aren't finished. When it conflicts, fix the files, `git add` them, `git rebase --continue`, and
test before the push. When the push is refused because origin moved, fetch, rebase and push
again. Never force the push. When GitHub rejects it for another reason (a file over 100 MB,
say), tell the user what it said.

## 4. Report

Tell the user each commit's ID and message, and that origin's `master` matches.
