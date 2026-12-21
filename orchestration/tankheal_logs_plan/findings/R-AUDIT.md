# R-AUDIT: five rule leads from TB2, settled against the logs and the client

WCL points: 44 (caster ability tables of 44 AoD casters, 6 kills; `fetchc.py`, cached). Everything else from the cache.
Client data: ~/.cache/wow-data/wago/1.60.1.71346. Scripts and outputs in this folder. No sim or repo change (a local
outcome dump in wclsim and a stats printer were used and reverted).

## 1. Curse of Recklessness and Faerie Fire: SIM RIGHT (they share one slot, 505)

- Source of the rule: forever-wiki/classes/warlock.md:63/93 (client 70425: CoR's attack power effect gone, armor aura
  674 at 175/285/395/505), wowsims/forever's buff manifest, docs/raid_sim.md:400; notes.md:91 still lists the
  stacking as "To Verify". History is squashed (f2b608d0e, 2026-12-07), so no blame beyond that.
- Client 71346: CoR 11717 = aura 92 + aura 674 at -505; FF 9907 = aura 674 at -505. No 640 rank exists on Forever
  (640 is Classic's wowhead tooltip).
- Logs (per hit, `kept.py`/`within.py`): 2,775 physical normal hits of the log tanks on bosses, 30 s in, tagged with
  the boss's debuff bands (cached Debuffs tables, 29 kills, all 2026-12-12/13, one build):
  - Dusksong, same kill vpmdL9YRrHMZkgDb:12: CoR alone kept **0.8506** (n 49), FF + CoR **0.8506** (n 104). Pooled
    Dusksong: CoR 0.850 (92), FF 0.859 (134), FF+CoR 0.851 (110). Boss 3731 - Sunder 2250 - one 505 gives 0.849;
    both stacking at 505 would give 0.921, at 640 0.942.
  - Kathris: FF 0.860 (635), FF+CoR 0.863 (49). Anara: FF+CoR 0.957 (243), CoR 0.955 (9), FF 0.969 (7).
- TB2's "0.942 cluster" is boss armor, not CoR: Anara (kept ~0.955 with or without CoR, implied boss armor ~2900-3000)
  and Gharalis (0.95 to 1.02: a damage-taken multiplier over 1 in some phases). TB2 assumed 3731 on every boss.
- Fix: none in the rule. Correct the docstring/comment of tools/warcraftlogs/wcltank_hits.py:16 and :27-30 ("logs show
  CoR's 640 on top of FF") and TB2 finding 1. **Bench input lead**: tools/encounters/{anara,dusksong,gharalis,kathris}.json
  all set armor 3625 (stats[26]); logs say Dusksong/Kathris ~3720-3731 (bench +1.6% physical hits vs logs), Anara
  ~2900-3000 (bench ~10% below the logs' physical damage). DPS Report: no change.

## 2. Crit against level 63: melee rule RIGHT; spell suppression UNCLEAR; Holy Shield gap real, cause open

- Code: sim/core/spell_result.go:325-332 keeps Classic-sim's `// TODO: Classic verify crit suppression` with the
  2.1% (`target.go:494`) commented out; inherited from the fork, no Forever source; notes.md:552 lists "no crit cut"
  as To Verify.
- Melee, absolute crit per white swing (log tanks, `tcrit.py`): each tank's own-gear sheet (ComputeStats on its
  tankheal/tank/areq request) less 3% x (1 - LotP/Moonkin uptime) and 2% x (1 - Mongoose uptime) less the sim's 4.8%:
  warrior log 17.8% vs 18.5% (n 1,220, SE 1.1), paladin 14.7 vs 16.3 (1,019), bear 22.8 vs 24.6 (303, 2.4). Implied
  suppression 5.5 / 6.4 / 6.6 (pooled ~6.0 +- 0.7) against 4.8; the remainder fits Kings/Mark/other stat buffs kept
  at 100% in the sheet. TB2's 1-11 point gaps are the bench's 100% LotP + Mongoose, which the ruling keeps.
  Crit cap from glancing (40 + 8 + 4.6 + crit) is far from binding for any log player.
- Spell, DPS casters: 44 own-gear log-buffs sims (200 it.) vs their AoD tables, 806 direct-damage spell hits:
  log 26.9% vs sim 29.2%, -2.3 +- 1.6 (the log-buffs sim also keeps LotP/Moonkin at 100%). Can't separate 0 from
  2.1 suppression. Don't uncomment it on this evidence (it would cost every caster ~2 crit points in the Report).
- Holy Shield (OutcomeMagicCrit, holy_shield.go:93): log **8.5%** (n 259, 13 paladins) vs sheet spell crit 18.1%
  after the same buff adjustment: -9.6 +- 1.7, far beyond 2.1. Fits: no Conviction on it (12.1) plus 2.1 (10.0), or
  neither Conviction (6%, aura 290, curve 82985: 2/4/6) nor LotP/Moonkin/Mongoose reaching it (8.2). Not settled from
  logs (every log paladin has Conviction 3). Settles it: the user's paladin's sheet spell crit vs Holy Shield crits
  on a level 60 mob and a 63 boss. Bench effect small (Holy Shield's share x ~5% damage).

## 3. Glancing: SIM RIGHT

Glance share of all white swings: logs paladin 39.7%, warrior 39.2%, bear 40.2% (n 1,019 / 1,235 / 430, SE 1.5-2.4);
sim 40.0% each. TB2's 49 vs 45 is the denominator: log tanks are parried and blocked less. Lead for tank_rules:
boss parry on tanks' white swings logs 6.2% warrior / 7.5% paladin / 2.8% bear vs sim 10.1 / 13.0 / 10.0; boss
block 1.6-3.0% vs 5.0%; dodge 2.6 / 5.4 / 2.1 vs 1.0 / 3.7 / 0.8 (`avoid.py`). Weapon skill: Forever has no skill
racials, and skill above 300 doesn't lower glance in Classic either (cap uses min(skill, 5 x level)).

## 4. Paladin white 0.81 vs Windfury 0.92: POOLING ARTIFACT, sim right

Per paladin (`palw.py`), the 8 with both: white 0.873 vs WF 0.900 (WF's fixed AP dilutes the AP deficit). The 5
paladins without Windfury in the log (no shaman: no Strength of Earth/Grace of Air either) have white 0.807 and
no WF hits, which pulled TB2's pooled white down. Same class as TB2 item 6 (raid buffs): no fix.

## 5. Thorns and Retribution Aura: RULE GAP (raid copies take 0 spell power)

Client: Thorns 9910 base 18, Retribution Aura 10301 base 20, no Improved Thorns/Improved Ret Aura traits on Forever,
bonus coefficients not in the client. Logs: Thorns per-kill mean 17.6 to 60.2 (45 kills, median ~32), Ret Aura 33
to 66 (14 kills, median ~56); the 17.6-18.1 floor is the bare base, the spread is the caster's power. At the sim's
6% (buffs.go:798, 862-866) that is ~200 (median) to ~600 caster spell power for Thorns, ~500-650 for Ret Aura.
Fix (tank_rules): give the raid copies a nominal caster power, `ThornsAura` (buffs.go:868) and the raid
`RetributionAura` call (bonusCoefficient 0): e.g. 6% x 500 (+30) for Thorns and 6% x 600 (+36) for Ret Aura, an
ideal raid healer's power. Tank bench: +12 to +14 damage a proc, ~+4 to +5 DPS and its threat per tank; DPS
Report: ~0 (raid hits on DPS are 2 a minute).
