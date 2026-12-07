# Gear pass 103 (master 86100bc47)

Changes since aae89c250: Hunter BM/MM/SV/LW lists, gear sets, requests and race rows re-ranked on every slot at 7% hit; Shadow/Smite requests; phase0_content.json (+20 hand checks, all phase 0 or doubtful with notes). No new standards rulings.

phase0_check.py: 20 flags, 7 DPS-relevant: Arms Darkmoon Maelstrom +2.0, Demonology Bonecreeper Stylus +1.4, Enhancement Unstoppable Force +3.9 and Dryad's Wrist Bindings +1.4, Subtlety Deep Jungle Rifle +1.2 (noise), Enhancement imp-gw request on older set (gear-20261206-4). Rest are tank/healer passes' (shaman warden, paladin prot, healer bench).

| list | dps | sim | report 180s | gap |
|---|---|---|---|---|
| Hunter BM | 1070.7 | f8bae4308 | 1058.1 | +1.2% |
| Hunter MM | 1061.9 | f8bae4308 | 1047.5 | +1.4% |
| Hunter LW | 1041.1 | f8bae4308 | 1028.4 | +1.2% |
| Hunter SV | 989.5 | 8158e1880+ | 1018.1 | -2.9% (gear-20261207-1) |
| Shadow | 963.5 | 79c14b673 | 949.0 | +1.5% |
| Smite | 708.4 | 339ef237d | 699.2 | +1.3% |

Not checked by hand: each new hunter pick's source and effects (relied on the check script and class notes). Shadow and Smite still dated 12-06; no excluded signets flagged.
