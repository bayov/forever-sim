"""mk.py OUT ROT TALENTS [race=RaceHuman] [knob=value ...]: a healbench priest request with that rotation."""
import json, sys, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from rots import ROTS
TALENTS = {
    'holy': '00500503113-03505103030121531',
    'holy_raid': '00500503113-33505100030121531',  # Twilight Focus for Inspiration (healer_fairness-20261112-1)
    'disc': '005005031330011531-0350510303',
}
out, rot, talents = sys.argv[1], sys.argv[2], sys.argv[3]
talents = TALENTS.get(talents, talents)
knobs = dict(a.split('=', 1) for a in sys.argv[4:])
race = knobs.pop('race', 'RaceHuman')
# The committed request is its own base (consumables, StopCast, gear), as paladin_holy_requests.py's, so another
# healer's re-tune doesn't move it; a new file starts from the Restoration shaman's request and the synthetic set.
fresh = not os.path.exists(out)
base = json.load(open('tools/healbench/req/shaman_restoration.json' if fresh else out))
p = base['raid']['parties'][0]['players'][0]
p['class'] = 'ClassPriest'
p['race'] = race
p['talentsString'] = talents
p.pop('restorationShaman', None)
p['healingPriest'] = {'options': {}}
p['rotation'] = ROTS[rot](knobs)
if fresh:
    p['equipment'] = json.load(open('ui/healing_priest/gear_sets/level60_phase1_synthetic.gear.json'))
# mh_enchant=ID: the main hand's enchant (2568 Mighty Intellect, 1248757 Insight).
if 'mh_enchant' in knobs:
    p['equipment']['items'][14]['enchant'] = int(knobs.pop('mh_enchant'))
for key in list(knobs):
    if key.startswith('cons_'):
        p['consumes'][key[5:]] = knobs.pop(key)
open(out, "w").write(json.dumps(base, indent=2) + "\n")
