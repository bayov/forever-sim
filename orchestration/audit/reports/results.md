# Results pass, master a557c7f2e (2026-12-08)

Shared 20k seed-1 run (68 requests) on a557c7f2e. Sim changes since 86100bc47: no 1% spell miss floor (17% cap), item proc strikes, Juju Power/Flurry, Rage potions, Goblin Land Mine for melee and rogues, Sapper/Juju for hunters, Enhancement and Phase 0 re-ranks.

- Against builds.json (report re-sim d4e003ab1, de5ff48e7): 67 of 68 within 1.2; Destruction 899.8 vs 898.6 (+1.2). The dashboard is current.
- Against metas' published.dps: 65 of 68 differ by over 0.5 (rogue Combat Swords +104, Seal Fate Swords +90, Fury +83, Shadow Priest +49); only the metas lag (results-20261206-1).
- Drift vs reference: Enhancement now 0 (reference had 2 gear diffs, fixed); new: Seal Fate/Subtlety poison order (results-20261208-1), APL spell-id diffs on Feral and rogues (no DPS effect measured: Combat Daggers 977.1 vs 977.1, Mutilate 979.9 vs 979.9, Feral 1067.5 vs 1066.9), Affliction Shadow Bolt enchant 1248805 vs 2568 (not measured).
- Unread fields: script printed nothing (not verified against the expected "notes" line).
