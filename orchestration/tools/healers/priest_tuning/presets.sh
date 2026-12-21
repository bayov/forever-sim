#!/bin/bash
# Writes the healing priest's shipped rotations and healbench requests from rots.py (run from the repo root).
set -e
P=orchestration/tools/healers/priest_tuning
HOLY_TANK="pi=0 target=mosthurt pws=0 fh=7 emergency=0.5 share=0.8 mh_enchant=1248757 cons_mainHandImbue=LesserManaOil cons_flask=FlaskOfDistilledWisdom"
HOLY_RAID="pi=0 pws=0.45 order=ifpoh,fh fh=6 share=0.8 emergency=0.45 mh_enchant=1248757 cons_flask=FlaskOfDistilledWisdom"
DISC_TANK="fhfirst=1 pace=1 target=mosthurt fh=7 emergency=0.5 gate=0.85 share=0.5 mh_enchant=1248757 cons_mainHandImbue=LesserManaOil cons_flask=FlaskOfDistilledWisdom"
(cd $P && python3 rots.py holy_tank ../../../../ui/healing_priest/apls/holy_tank_healer.apl.json $HOLY_TANK)
(cd $P && python3 rots.py holy_raid ../../../../ui/healing_priest/apls/holy_raid_healer.apl.json $HOLY_RAID)
(cd $P && python3 rots.py disc_tank ../../../../ui/healing_priest/apls/discipline_tank_healer.apl.json $DISC_TANK)
python3 $P/mk.py tools/healbench/req/priest_holy.json holy_tank holy $HOLY_TANK
python3 $P/mk.py tools/healbench/req/priest_holy_raid.json holy_raid holy_raid $HOLY_RAID
python3 $P/mk.py tools/healbench/req/priest_discipline.json disc_tank disc $DISC_TANK
