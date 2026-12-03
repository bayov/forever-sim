# Dec 1 hotfix round and the daily PR backlog (2026-12-03)

The user approved one round that lands the Dec 1 hotfix (Blizzard post, https://us.forums.blizzard.com/en/wow/raw/2403040/17)
and the daily update PRs that are still open. Other sessions push to master often (audit loop, compare-wowsims-forever),
so fetch and merge master before each merge and before publishing. Never force-push.

## Do

1. Merge the open daily PRs into master, oldest first: #137, #138, #139, #140, #141, #142. Read each PR body,
   review its diff, resolve conflicts against current master, and run `go test ./sim/...` (and the tests the PR
   touches) after each one. If a PR is wrong or no longer applies, say why in your hand-back and leave it open,
   don't merge it. After merging, close each PR with a short comment that names the merge commit, ending with the
   footer from the session rules.
2. Don Julio's Band (19325) and Don Rodrigo's Band (21563) share a unique-equip category (push 114407, Dec 1 post).
   Add that category to the item data (proto field, `tools/database/gen_db`), the UI gear check (`gear.ts`) and
   `tools/rotopt/gear.go`, so no set or search can wear both. Add a test.
3. Re-rank the Phase 0 lists that the hotfix opened new items to:
   - Magician's Cord (272393) for Shadow Priest, Smite and every Warlock build;
   - Don Rodrigo's Band (21563) is now every class's, so check the ring slots of every build where it
     could compete (caster and healer first).
   Use `tools/rotopt/bis_phase0.sh` with `SLOTS=`. Update lists, gear sets, report requests and race rows where it
   wins. Standards 41 and 42 apply.
4. The five open Dec 1 items (user, 2026-12-03: yes to all, unless the data needs verifying, then add it to notes.md
   "Need to Verify"):
   - +20% outdoor world enemy damage: apply it in the leveling sim, re-tune the 5 tests it breaks, re-run leveling-opt
     where it moves.
   - Blizzard Clearcasting at lower ranks: apply it if the client tables or the post settle it, else keep it and add
     it to Need to Verify.
   - Succubus/Incubus crit: keep the warlock's crit and add it to Need to Verify.
   - Fingers of Frost once per cast on every area spell: apply it and add it to Need to Verify.
   - Pets keep 10 health per Stamina: keep it and add it to Need to Verify.
   Record the rulings and close the TASKS.md items.
5. Order (user, 2026-12-03): every sim logic fix (steps 1, 2 and 4) goes to master before any re-rank or re-sim.

## Publish

Stamina at 15 moves every health number, so re-sim the whole Tank/Heal tab (all tank and healer presets and race
rows, `tools/tankbench`) and every DPS build whose inputs moved (`stale.mjs`). `pipeline.sh hydrate/run/publish`,
`build_data.py`, `changes.py`, one Changes entry naming the hotfix and the per-build moves. Run the gear, fairness,
results, tank and healer auditors on what moved and resolve what this round fixes. Record the Dec 1 post and its
pushes in `orchestration/update_ledger.md`. Merge to master, `make dps-report-deploy`, check the live page.

## Hand back

One message to the parent, under 300 words: master commit, deploy check, each PR merged or left open (why),
the band rule, the re-rank results (what won where, DPS before and after), the tank and healer moves (score
before and after per preset, any race rank change), what's left open. Then stop.
