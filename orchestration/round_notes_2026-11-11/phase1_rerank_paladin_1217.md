# Phase 1 re-rank after the Dec 14 raid hotfix: paladin (1217)

Branch `claude/gear-1217-paladin`. Brief: `briefs/phase1_rerank_1217.md`.
Guides: `bis_guides.json` kept (no newer Forever Phase 1 guide; RankedBoost Dec 15 is partial).

## Retribution (`ret`)

- dps 1059.71 → 1149.03 (list); request 1144.26±0.42 vs list 1144.51±0.19 at 20k (match).
- Slots: neck Great Bear's Mark → Locket of Forbidden Love; shoulder Auroral Epaulets → Mantle of Desire;
  hands Grips of Fading Life → Gloves of Distant Self; finger Don Julio's Band → Band of Fallen Ambition;
  trinket Chained Essence → Hand of Justice; MH Destiny → Abysswalker Greathammer.
- Recall: picks 16/16, required 179/179, exit 0.
- Set trap (RANK_ONLY starts, current 1149.03): Justice Battlegear 2106 at 3/4/5/6 pieces → 1149.03 / 1149.03 /
  1140.18 / 1150.64 (6pc re-checked: 1145.31 vs 1144.51±0.19, noise); 2107 6pc 1114.43; 2108 6pc 1101.62;
  Eskhandar 2pc 1149.81 (re-check 1144.85, noise); Scale of the Gods 2pc 1149.03. Keep the list.
  Skipped: 2106 at 0 pieces (that is the current list) and 2107/2108 at 2-5 pieces (6pc already far behind).
- Sub Holy request 1102.06±0.42. Dwarf race row re-spends 0.7% over the hit cap: +2.25±0.03 (1139.2 → 1141.5), kept.
  Shock Ret hit 4.7% Human / 5.7% Dwarf, no swap. No faction copies needed.
- Shock and Undead gear sets rebuilt by hand (Shock = Ret set; Undead = Ret with Rune of the Dawn for Hand of
  Justice); those two requests were not simmed.
- Flags: Gloves of Distant Self is cloth (legal, but check the guide); Mantle of Desire, Band of Fallen Ambition,
  Locket of Forbidden Love and Gloves of Distant Self sourced from master's rows (Locket/Gloves boss unknown).

## Protection (tank score, 4 Hyjal bosses, fair re-score at 3000-6000 iterations)

Old list numbers are not comparable (tank score changed since Dec 11), so before → after is a fair re-score of
the old and new lists with the current score.

| Build | Before | After | Recall |
|---|---|---|---|
| Balanced | 2196.6±1.4 | 2319.5±1.6 | picks 17/17, above-a-pick 1/1, required 175/175, exit 0 |
| Max threat | 2725.8±0.7 | 2771.9±0.6 | picks 17/17, exit 0 |
| Max survival | 928.3±3.8 | 1220.9±4.5 | picks 17/17, required 175/175, above-a-pick 9/12, exit 1 |

Max survival recall missed three rings above a pick (Band of the Bound Wyrm 278395, Initiate's Signet of
Vigilance 275971, Band of the Better Half 284716); last round such ring entries were within noise.

- Balanced: neck → Locket of Forbidden Love; chest → Warden's Resolve; hands Storm Gauntlets → Justice Handguards;
  legs Undertow → Justice Legguards; ring Band of the Better Half → Nordrassil's Ward; trinkets → Onyxia Blood
  Talisman + Frostwolf Insignia R6; MH → Blade of Necromancy.
- Max threat (after set trap): head → Justice Greathelm; neck → Locket of Forbidden Love; shoulder Soulforge
  Spaulders → Thundercrest Pauldrons; chest → Convergence Plate; hands Storm → Justice Handguards; legs Undertow →
  Justice Legguards; ring Band of the Better Half → Warden's Signet of Vigilance; libram Law → Steadfast Libram.
- Max survival: head Vanguard → Justice Greathelm; neck → Oath of Elune; back Astral Veil → Shifting Cloak;
  chest Convergence Plate → Justice Chestguard; waist Rootbound → Belt of Fallen Kingdoms; legs Soulforge →
  Justice Legguards; feet Justice Sabatons → Monolith Sabatons; rings → Basaltus' Seal + Nordrassil's Ward;
  trinkets → Onyxia Blood Talisman + Frostwolf Insignia R6; MH Hand of Edward the Odd → Blade of Necromancy.
- Set trap (Justice Battleplate 2108, RANK_ONLY from full set and from 0 pieces):
  - Balanced: full 2303.64, zero 2305.2, both below 2317.12; keep.
  - Max threat: full 2774.38 vs 2765.44; fair 6000 it 2771.9±0.6 vs 2763.2±0.5 → adopted. Zero skipped (only
    feet were a set piece).
  - Max survival: full 1192.54 (below); zero 1235.9, fair 1232.1±3.9 vs 1220.9±4.5 (<2σ) → keep.
- Flags: none of the three sets reaches 440 defense (414 / 398 / 349) and none is uncrushable; the score
  prefers threat/avoidance mix over the cap. Hit 7.3-8.4%. Warden's Resolve source is wowtbc.gg only.
  Legplates of Predatory Instinct 278411 and Warrior's Embrace 10845 (not picks) have no content row.
  Max survival's hands enchant is Holy Power (spell damage on a tank; ranked best, not checked by hand — doubtful).

## Holy (`paladin_holy`, healbench score)

**List kept unchanged (score 163.27 on the old score; 142.5±0.5 on the re-tuned APL).** The full rank ran
about 17 h (round 1 6h50m, round 2 4h25m, then the enchant passes) and was stopped by hand: the healer score
cannot tell gear apart.

- Round 1 found one swap, finger2 → Band of Bossman, +0.4 (SE 0.5): noise.
- The enchant passes called Mighty Intellect (MH) and Arcanum of Focus (head) "does nothing" and put Enchant
  Shield - Lesser Protection over Law of Nature.
- Probe (healbench -carry, 3000 it, Gharalis, current request + bonus stats), carry ± SE:
  base tank 1.311±.012 / raid 1.833±.007; +22 int 1.313 / 1.832; +60 healing 1.317 / 1.834;
  +200 healing 1.315 / 1.844. Tank role does not move at all; raid +0.6% for +3% hps.
- Cause (shared code, not changed): the score is damage carried at a fixed deaths-per-fight line
  (`tools/rotopt/healscore.go:20-25,69`). The tank role sits on a death floor of unhealable bursts
  (13-14% tank deaths at the carry, `healscore.go:64-66`), and no boss is mana limited (6300-7100 mana left,
  OOM at 2000-3600 s), so Intellect and healing power buy nothing. Gear ranking on this score is noise.
  Needs a lower line, a mana-limited or longer encounter, or a higher damage scale before Holy can be ranked.
- Recall, set trap, gear set and healbench requests: not run, since the list did not change. The gear set and
  `tools/healbench/req/paladin_holy{,_raid}.json` still point at the old list.

## Shared problems (not fixed here)

- `tools/audit/gear/phase0_check.py --phase 1` crashes in `heal_tables` on `tools/dps_report/raw/bench/heal.tgz`
  (ValueError on a '-' cell). With that table stubbed: 50 findings, none about the new rows.
- The Ret subagent's `pkill -f bis_phase0` killed the other running ranks once; relaunched. Workers sharing a
  container should only kill their own pids.
- Several bis_phase0 runs started at the same moment can hit a jq parse error (rank exit 5) on a shared file;
  staggered starts avoid it.
- A container restart killed the Holy rank 8 h in. The merge of origin/master changed the shortlist cache key
  without changing any values (only rotopt bis_sets/faction Go files and a quests json), so the old Holy cache was
  copied under the new key and reused.
- Band of the Better Half 284716 is still doubtful in phase0_content.json; Waistguard of Hidden Splendor 278916 added
  as doubtful.
