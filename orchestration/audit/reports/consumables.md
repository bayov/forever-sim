# Consumables pass 127 (master b15ab7057)

Client build 1.60.1.71139 -> 1.60.1.71309. No watched file moved on master since fb177b9cb (changes.sh lists none). Class branches show only stale "ahead" counts (old divergence, gotcha 1), not audited.

| Check | Result |
|---|---|
| builddiff.py 71139 -> 71309 | 68 consumable spell changes, 0 of 62 Forever enchants changed |
| Changed spells | bulk food, drink, healing potion, bandage and discolored-potion value raises (Deprecated/low-level items); none is in a preset or mksettings |
| Well Fed 1319310 (armor aura 465 -> 674) | generic eat-armor aura, hotfix 114440, already in TASKS.md; no preset food uses it |
| Eclipse 408248 | new effect 4 (aura 107, value 20, misc 7) in 71309; Balance druid mechanic, not a consumable. Passed to the mechanics pass as a note, unverified against the sim |
| Dreamstate 408258 | effect 0 base 50 -> 100; sim uses the 20%/point curve 85335 from hotfix 114344 (innervate.go:91), so no change needed on the face of it |
| scan.sh | banned section lists only Phase 0 2544/1248805 (gear pass, standards 43); counts as before |

Open items: consumables-20261205-1 (low, docs) stays open. No new findings.
