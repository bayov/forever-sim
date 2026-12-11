# Phase 1 crafted tier rerun, class workers (2026-12-11)

Your class's Phase 1 lists were ranked before master 70b76222 and the DB rebuild 9253c474. Before those, the 68
crafted Tier 1 pieces (273884 to 273951) had no set id, so no crafted piece counted toward its set bonus. The bonuses
themselves were right. Your job: rerank each of your class's Phase 1 specs on the fixed tree and update what changes.

Read first: CLAUDE.md, orchestration/round_notes_2026-11-11/briefs/phase1_rerank_1210.md (the original brief: tools,
premise, outputs) and your class's notes orchestration/round_notes_2026-11-11/phase1_rerank_<class>.md.

Premise (unchanged): end-of-phase Phase 1 BiS, all raid clears, all recipes and reputation unlocks, Tier 1 chest,
gloves and legs in, at most 2 Artisan's Tier pieces (ARTISAN_TIER_CAP=2, the default).

Steps:
1. Start from master (it holds every class's merged Phase 1 work). Check `tools/rotopt/item_pool.json` has Wild God's
   Favor 278487 and Idol of the Wild Court 278460. If not, rewrite it:
   `go run --tags=with_db ./tools/rotopt -item-pool-write tools/rotopt/item_pool.json -gear-content tools/rotopt/phase0_content.json`.
   A fresh container needs protoc and protoc-gen-go for the sim protos.
2. For each Phase 1 spec row of your class: `PHASE=1 RANK_ONLY=1 SPEC=<spec> tools/rotopt/bis_phase0.sh`. Start
   parallel runs a minute or two apart (they race on item_pool.json). Then a set trap for the crafted set: force 2
   crafted pieces plus raid pieces toward each bonus and compare to the rank.
3. Where a list changes: write the Phase 1 gear sets, requests and metas
   (`PHASE=1 python3 tools/dps_report/phase_gear.py <class>`), race rows (race_gear.py needs DASH_TREE=. and DASH_BIN
   from build_bins.py), faction copies, and refresh your class's goldens. Where nothing changes, say so and touch
   nothing but the notes.
4. Add a dated "Crafted tier rerun (2026-12-11)" section to your class notes with old and new list dps per spec.

Also flag any pick of Worldspine Maul, Vaelorian's Clutches, Wild God's Favor or Band of the Better Half (doubtful).
No publish or deploy. Commit on your branch with the trailers
Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
Claude-Session: https://claude.ai/code/session_01TXnjyRFPyrcjiD1fa7XFBV
Merge origin/master into it before you finish, push, and hand back to the coordinator (send_message to @parent):
branch, head, per spec old and new list dps, which lists changed, flags. Times in Israel time. Concise, no em dashes.
