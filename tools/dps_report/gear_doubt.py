"""gear_doubt.py: what the report says about gear it can't vouch for (standards 42, 43).

- doubts(tree): {item id: short reason} for the hand check's doubtful items (tools/rotopt/phase0_content.json, `"avail":
  "doubtful"`). Its `doubt` is the reason the page shows, else a generic one. build_data.py and tankheal.py put it on the
  gear rows of every build that wears the item (`doubt`), and the Specs page names those picks under the gear card.
- hidden_gear(tree): how many of Forever's own weapons and armor pieces still hide their stats, so no list can hold them:
  hidden_items.json's (tools/sources/hidden.py) Forever items with no stats in the sim plus those it has only partly.
"""
import json, os

CONTENT = 'tools/rotopt/phase0_content.json'
HIDDEN = 'assets/database/hidden_items.json'
DEFAULT = 'source not confirmed'


def _load(tree, rel):
    with open(os.path.join(tree, rel)) as f:
        return json.load(f)


def doubts(tree):
    out = {}
    for k, e in _load(tree, CONTENT).items():
        if isinstance(e, dict) and e.get('avail') == 'doubtful':
            out[int(k)] = e.get('doubt') or DEFAULT
    return out


def hidden_gear(tree):
    c = _load(tree, HIDDEN)['counts']
    return c['foreverNotInSim'] + c['inSimPartly']
