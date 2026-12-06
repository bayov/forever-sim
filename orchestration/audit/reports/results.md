# Results audit, pass 129 (master ba4bd132d)

Method: shared 20k seed-1 run (/tmp/audit-work/runs/master, 68 requests) against the metas and builds.json (caf43ea5b);
paired runs with the caf43ea5b binary on the same current requests for the classes whose requests did not change.

| Build | builds.json | now | caf43ea5b binary, same request | Cause |
|---|---|---|---|---|
| rogue combat swords | 945.1 | 986.8 | 945.5 | Dec 7 rogue tuning (8240672ce, c2e84a42a) |
| rogue subtlety | 1022.9 | 1003.3 | 1023.2 | same, -20 |
| rogue mutilate | 957.0 | 938.8 | 957.4 | same, -19 |
| priest shadow | 900.5 | 932.2 | 900.4 | Improved Mind Flay 18/35 (8db33fb83) |
| druid feral cat | 1045.0 | 1035.1 | 1035.1 | older Shadowmeld change, already open |
| warlock demonology | 891.5 | 922.5 | 922.5 | request gear re-rank (bded7595d), not sim |
| warriors, hunter MM, mage, Elemental, Enhancement | | +16..+33 / -11..-15 | | gear re-rank request edits |

Enhancement Level 60 sims 1044.0 against 1050.8 quoted by ba4bd132d (-6.8), not explained.
Conclusion: no unexplained move. Open finding results-20261206-1 now covers the stale metas and builds.json.
Not run: drift check, unread fields.
