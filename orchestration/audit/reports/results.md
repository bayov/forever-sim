# Results audit, pass 117 (master 1a6cd9c6e, 2026-12-02)

Shared run (68 requests, 20k, seed 1) vs published: 61 of 68 moved more than 0.5. All traced to commits since 3523065f4 by paired runs
(binaries cached under /tmp/audit-cache/cli/<sha>, same request, 20k seed 1).

| Build | 3523065 | 4ded70d/154ef2e | 027ee7d | 98574 (elixir) | 0d06d2 | 77f695 = master |
|---|---|---|---|---|---|---|
| Arms | 1011.1 | 942.8 | 942.8 | 935.2 | 935.2 | 935.2 |
| Lone Wolf | 1134.1 | 1134.2 | 1079.5 | 1063.8 | 1063.8 | 1063.8 |
| Marksmanship | 1081.8 | 1081.9 | 1042.6 | 1028.6 | 1028.6 | 1028.6 |
| Fury | 986.7 | 986.7 | 986.7 | 976.5 | 976.5 | 976.5 |
| Mutilate | 786.7 | 826.1 | 826.1 | 816.9 | 816.9 | 816.9 |
| Ret level_60 | 932.0 | 960.2 | 960.2 | 953.5 | 953.5 | 953.5 |
| Demonology | 866.9 | 866.9 | 891.4 | 891.4 | 891.4 | 891.4 |
| Feral cat | 1054.0 | 1054.0 | 1054.0 | 1040.1 | 1040.1 | 1040.1 |
| Enhancement | 972.6 | 971.7 | 971.8 | 966.2 | 966.2 | 946.6 |
| Balance Wrath (master request) | 641.3 | 641.3 | 641.3 | 641.3 | 780.4 | 780.4 |
| Shadow | 845.1 | all same | | | | 845.1 |

Causes: 4ded70d27 (suppressed hits reach no listener, Arms ~-68); hunter merge (ranged haste once, hawk, Iceblade); 98574786e (one elixir per stat, 1% for 42 builds);
SoC/Shank/Deadly Poison (Ret, rogues up); f53ec9230 Decimation (Demonology +21); c52117249 (Enhancement -19.6); Balance rework 8d1932fb5/780bf73c3.
Not run this pass: drift check (regen.py), unread-field output was empty. One new finding (results-20261202-1, low): metas and builds.json await the re-sim.
