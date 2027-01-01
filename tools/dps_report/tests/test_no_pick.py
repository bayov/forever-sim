"""Tests for no_pick.py. Run: python3 -m unittest discover -s tools/dps_report/tests"""
import json, os, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import no_pick  # noqa: E402


def tree(files):
    d = tempfile.mkdtemp()
    base = {'tools/rotopt/phase0_content.json': {'7': {'name': 'Banned', 'noPick': 'why'}, '8': {'name': 'Fine'}}}
    for path, doc in {**base, **files}.items():
        os.makedirs(os.path.dirname(os.path.join(d, path)), exist_ok=True)
        with open(os.path.join(d, path), 'w') as f:
            json.dump(doc, f)
    return d


class NoPick(unittest.TestCase):
    def test_report_builds(self):
        self.assertEqual(no_pick.worn(), [])

    def test_finds_every_kind(self):
        player = lambda key: {'raid': {'parties': [{'players': [{key: {'items': [{'id': 8}, {}, {'id': 7}]}}]}]}}  # noqa: E731
        files = {'tools/dps_report/req/a.json': player('equipment'), 'tools/dps_report/req/b.json': player('itemSwap'),
                 'tools/dps_report/req/races/a.Orc.json': {'equipment': {'items': [{'id': 7}]}},
                 'tools/tankbench/req/t.json': player('equipment'), 'tools/healbench/req/h.json': player('equipment'),
                 'ui/enhancement_shaman/gear_sets/level60_phase1.gear.json': {'items': [{'id': 7}]},
                 'ui/warrior/gear_sets/level60_phase1_fury_alliance.gear.json': {'items': [{'id': 7}]}}
        self.assertEqual(sorted(f for f, _, _ in no_pick.worn(tree(files))), sorted(files))

    def test_leaves_alone(self):
        d = tree({'tools/dps_report/req/a.json': {'rotation': {'itemId': 7}, 'equipment': {'items': [{'id': 8}]}},
                  'ui/warrior/gear_sets/level60_phase0_fury.gear.json': {'items': [{'id': 7}]}})
        self.assertEqual(no_pick.worn(d), [])

    def test_lists(self):
        pick, swap = {'id': 7, 'bis': True}, {'id': 7, 'conditional': [{'label': 'vs Undead', 'bis': True}]}
        d = tree({'ui/warrior/bis/level60_phase1_fury.bis.json': {'slots': {'trinket': [{'id': 8, 'bis': True}, pick]}},
                  'ui/warrior/bis/level60_phase1_arms.bis.json': {'slots': {'trinket': [{'id': 8, 'bis': True}, swap]}},
                  'ui/warrior/bis/level60_phase0_arms.bis.json': {'slots': {'trinket': [pick]}}})
        self.assertEqual(no_pick.picked(d), [('ui/warrior/bis/level60_phase1_fury.bis.json', 7, 'Banned')])
        self.assertEqual(no_pick.worn(d), [])
        with self.assertRaises(SystemExit):
            no_pick.check(d)


if __name__ == '__main__':
    unittest.main()
