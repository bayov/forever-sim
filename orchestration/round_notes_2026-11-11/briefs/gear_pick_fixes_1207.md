# Gear pick rework: auditor fixes (2026-12-07)

Coordinator: session_01TXnjyQ3X5Gxv3LqN1WKyuN. Read CLAUDE.md and `orchestration/standards.md` 11, 42 and 43 first.
User ruling 2026-12-07: every spec has unlimited access to all Phase 0 gear, enchants and consumables, with no gold,
grind or rarity limit, and every spec gets the same consumable set where it applies (explosives only when they gain).

The audit findings are in `orchestration/audit/findings/{fairness,gear,tank_gear,tank_fairness,healer_gear,results}.md`
(ids below). Each part edits only its own files, merges to master (rebase on origin/master, no force-push, no PR) and
does NOT re-sim the report: the coordinator re-sims every build that moved in one parallel run afterwards.
Commits end with the trailer lines the coordinator uses. Don't put model names in files.

## Part A: melee consumables and the melee lists (Warrior, Rogue)

1. fairness-20261207-4: melee DPS requests take Elixir of Ferocity in the Strength slot, worth 18 Strength next to
   Mongoose or Cunning since the one-elixir-per-stat rule. Juju Power (30 Strength) gains +3 to +8 DPS. Set
   `strengthBuff` to Juju Power for every melee DPS build of every class (Warrior, Rogue, Paladin Ret/Shock Ret/Sub
   Holy, Shaman Enhancement, Druid Feral, Hunter if it gains), in the requests (`tools/dps_report/req/`), the
   class's `ui/*/presets.ts` and wherever the requests are generated, and fix the stale comments that justify
   Ferocity. Part A owns this change for every class: Part B leaves consumables alone.
2. fairness-20261125-2: give `fillerExplosive` Goblin Land Mine to Fury, Fury 2H, Mutilate, Combat Swords, Combat
   Daggers, Seal Fate Swords, Ret, Shock Ret and Sub Holy, each only if it gains on a paired run (Arms lost 1.2 last
   time: re-check it). Beast Mastery, Marksmanship and Lone Wolf: add the Goblin Sapper Charge where it gains.
3. gear-20261207-3: Fury DW, Fury 2H, Arms, Combat Swords and Seal Fate Swords were ranked on a sim before Windfury
   Totem's strike became a special and the item-proc change; the report now sits 2-4% above each list. After 1 and 2,
   re-rank their weapon, hit and trinket slots (`tools/rotopt/bis_phase0.sh`, RANK_ONLY/SLOTS) on current master,
   take any pick that moves, refresh the effects files (`go test --tags=with_db ./tools/rotopt` must pass) and the
   requests.

## Part B: Enhancement report list, Priest hit, Resto Shaman chest

1. gear-20261207-2: `enh_report` waist: Girdle of The Five Thunders 227018 scores 1.47 above the Cord 227008.
   Confirm at 20,000 iterations and take it if it holds.
2. results-20261207-3: without the 1% spell miss floor the spell hit cap against the level 63 boss is 17%, not 16%.
   `enh_report` sits at 16%; the Priest Shadow and Smite lists were ranked before the change. Re-rank their hit
   slots (and whatever trades for hit) against the new cap.
3. healer_gear (Resto Shaman Horde): the Horde list wears Chain of The Five Thunders 227024; the Alliance copy took
   Tunic of The Five Thunders 227016 (+0.46). Re-rank the Horde chest and copy the pick into both requests.
4. Don't touch `ui/enhancement_shaman/bis/level60_phase0.bis.json` (the character list, owned by the Enhancement
   session) or the consumables (Part A).

## Part C: bear faction sets

tank_gear-20261207-1 and tank_fairness-20261207-1: bear Max Threat wears Protector's Band 19514 (Alliance only) and
has no `_horde` set; Max Survival wears Darkspear Pauldrons 272105 (Horde only) and has no `_alliance` set, so the
race sims dress the other faction in gear it can't wear. Write
`level60_phase0_druid_bear_max_threat_horde.gear.json` and `level60_phase0_druid_bear_max_survival_alliance.gear.json`
the way the other faction copies are made (best legal replacement for the one slot), wire them so the race tables use
them, and pass the checks. If it is small, do the same for Holy Paladin's Horde shoulder (Darkspear Mantle 272107,
same stats as Theramore Mantle 271957).

## Hand-back

To the coordinator, under 200 words: master commit, each change with the DPS or score before and after on a paired
run, the requests and builds the coordinator must re-sim, and what is left open.
