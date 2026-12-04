# Dec 1 hotfix follow-up round (2026-12-04)

The user approved a follow-up to the Dec 1 hotfix round (brief `hotfix_1201_round_1203.md`, master 30f899428,
report e77925a2c). Leveling is out of scope: don't re-search the warrior leveling plans and don't run a leveling
auditor round (user, 2026-12-04). Other sessions push to master often, so fetch and merge master before each merge.
Never force-push.

## Do

Sim logic first: land every fix from steps 1 to 3 on master before any re-rank or re-sim (user, 2026-12-03).

1. Paladin tank Max survival dropped 1722 -> 1660 in the hotfix re-sim while every other tank's rose with the
   15 health per Stamina. Find why (matched seeds, before and after 30f899428's parent, component by component:
   health, healing needed, death floor, the preset's gear and rotation). Fix it if it's a bug; if it's real, say why
   in the Paladin tank notes.
2. Don Rodrigo's Band (21563) is tagged Horde only, but its data lists a Stormpike source. Settle its faction from
   the client tables and its sources (standards 41), fix the tag if wrong.
3. Undead now tops 8 specs' race tables, mostly through Touch of the Grave. Check the racial against the client
   data and the logs we have (proc chance, damage, the 5% health drain, the Dec 1 rule that it can't fire on
   crowd-controlled or rooted targets). Fix it if the sim overvalues it, otherwise record that the lead is real.
4. Re-rank the ring slots the hotfix round skipped, now that Don Rodrigo's Band is every class's: Resto Shaman,
   Resto Druid, the four tanks, every warrior build, and every Alliance build if step 2 opens it to them. Run long
   ranks in the background or split them, so no single run hits a time limit.
5. The 4 Enhancement report requests still on old gear: regenerate them from their gear sets with their race rows.
6. Blackhand's Breadth vs Chained Essence of Eranikus: settle the open finding with a matched-seed comparison per
   build that wears either, and put the winner in the lists, gear sets and requests.
7. Run the full auditor passes the hotfix round skipped (gear, fairness, results, rotations, tank, healer, mechanics)
   on the current master and resolve what this round fixes.

## Publish

Re-sim what moved (`stale.mjs`, `pipeline.sh hydrate/run/publish`, the tank and healer benches if steps 1 to 4 move
them), `build_data.py`, `changes.py`, one Changes entry with the per-build moves. Merge to master,
`make dps-report-deploy`, check the live page.

## Hand back

One message to the parent, under 300 words: master commit, deploy check, each step's finding and fix with numbers
before and after, any race or gear rank changes, what's left open. Then stop.
