# Results pass, master d20ea619b (2026-12-07)

Shared 20k seed-1 run (/tmp/audit-work/runs/master, 69 rows) read against metas' published/verify dps.
No sim, proto, mksettings or database change since 3d9be5f2b: only gear re-rank requests, metas, notes and tools.

- Hunters (BM, LW, MM): metas current, mine within 0.4. Survival +0.6/+0.7.
- Balance (59c8c23bd legs re-rank): mine 856.8 vs verify 869.0 (verify predates the change); wrath 799.6, duty-ff 822.0.
- Stale published.dps (waiting on republish): rogues +49 to +67, Shadow Priest +30, warlocks +12 to +31, Elemental +24, warriors +16 to +22, mage +6 to +20.
- Stale verify.dps: Priest, Paladins (Shock Ret -31), Balance.
- Every move has a commit; none unexplained. Tracked under results-20261206-1.
- Not done: drift check and unread fields (no mksettings binary in the shared cache).
