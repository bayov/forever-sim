#!/usr/bin/env python3
"""Tests for a tank list's scoring (bench.py), its consumables and its stat weights:
python3 tools/bis_page/tests/test_tank.py"""
import json
import os
import re
import sys
import types
import unittest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import tank_parts  # noqa: E402
import tank_weights  # noqa: E402
from bispage import bench, core, tankparts  # noqa: E402
from bispage.steps import cons_sims  # noqa: E402
from bispage.tabs import consumables  # noqa: E402

SLOTS = os.path.join(core.TOOL, 'data', 'protection_warrior', 'consumables', 'slots.json')


def ctx(spec, durs=(0, 1, 2, 3)):
    return types.SimpleNamespace(list={'spec': spec, 'durations': list(durs)}, dur=durs[0])


def request(consumes):
    return {'raid': {'parties': [{'players': [{'consumes': consumes}]}]}}


class BenchTest(unittest.TestCase):
    def test_flags(self):
        f = bench.flags(ctx('warrior_protection_max_threat'))
        self.assertEqual(f[f.index('-tank') + 1], 'max-threat+dps')
        for b in f[f.index('-tank-encounter') + 1].split(','):
            self.assertTrue(os.path.exists(os.path.join(core.REPO, b)), b)
        self.assertIsNone(bench.flags(ctx(None, (170,))))

    def test_lengths(self):
        self.assertEqual(bench.lengths(ctx(None, (170,))), [170])
        got = bench.lengths(ctx('warrior_protection_balanced'))
        self.assertEqual(len(got), len(bench.bosses()))
        self.assertGreater(min(got), 10)


class PartsTest(unittest.TestCase):
    """Each item's survival, threat and DPS (tank_parts.py, tankparts.py)."""

    def test_variants(self):
        items = [{'id': i + 1, 'enchant': 50 + i} for i in range(len(cons_sims.ITEM_SLOTS))]
        lst = {'slots': {'head': [{'id': 1, 'loss': 0, 'bis': True}, {'id': 90, 'loss': 2, 'suffix': 7}, {'id': 91, 'loss': 1}],
                         'finger': [{'id': 11, 'loss': 0, 'bis': True}, {'id': 12, 'loss': 0, 'bis': True}, {'id': 92, 'loss': 3}]}}
        got = [(s, k, [i for i, (a, b) in enumerate(zip(items, its)) if a != b]) for s, k, its in tank_parts.variants(lst, items, 2)]
        self.assertEqual(got, [('head', '91', [0])], 'only the first two of a slot, picks left out')
        got = tank_parts.variants(lst, items, 5)
        self.assertEqual([(s, k) for s, k, _ in got], [('head', '91'), ('head', '90:7'), ('finger', '92'), ('finger', '92')])
        self.assertEqual(got[1][2][0], {'id': 90, 'randomSuffix': 7, 'enchant': 50})
        self.assertEqual([got[2][2][10]['id'], got[3][2][11]['id']], [92, 92], 'a ring is tried in both places')

    def test_rows(self):
        parts = {'base': {'healing': 307.2, 'safeDps': 1708, 'dps': 576}, 'items': {'5': [4.2, -8.0, 0.2]}}
        self.assertIn('Healing <span class="bad">+4</span> · Threat <span class="bad">\u22128</span> · DPS <span class="dim">0</span>',
                      tankparts.line(parts, {'id': 5}))
        self.assertEqual(tankparts.line(parts, {'id': 5, 'bis': True}), '', 'a pick is the baseline')
        self.assertEqual(tankparts.line(None, {'id': 5}), '', 'a DPS list has none')
        self.assertEqual(len(tankparts.tip_rows(parts, {'id': 5})), 3)
        self.assertEqual(len(tankparts.sheet(parts)), 3)


class ConsumablesTest(unittest.TestCase):
    def setUp(self):
        self.data = json.load(open(SLOTS))

    def test_jobs_and_groups(self):
        for n in cons_sims.sim_jobs(self.data):
            self.assertIn(n, self.data['jobs'])
        keys = [k for _, ks in self.data['groups'] for k in ks]
        self.assertEqual(sorted(keys), sorted(s['key'] for s in self.data['slots']))

    def test_every_pick_of_the_presets_is_listed(self):
        """Each consumable of a preset's request is the one its slot marks, so the tab can't miss one."""
        for p in core.load_spec('protection_warrior')['presets']:
            req = json.load(open(os.path.join(core.REPO, p['request'])))
            left = dict(req['raid']['parties'][0]['players'][0]['consumes'])
            for s in self.data['slots']:
                for it in s['items']:
                    job = self.data['jobs'][it['sim'][0]] if it.get('sim') else None
                    if cons_sims.in_request(req, job):
                        for path in job:
                            left.pop(path.split('.')[2], None)
            self.assertEqual(left, {}, p['key'])

    def test_in_request(self):
        req = request({'flask': 'A'})
        self.assertTrue(cons_sims.in_request(req, {'player.consumes.flask': 'A'}))
        self.assertFalse(cons_sims.in_request(req, {'player.consumes.flask': 'B'}))
        self.assertFalse(cons_sims.in_request(req, {}))

    def test_cast(self):
        mine, sapper = {'itemId': 4395}, {'itemId': 10646}
        rows = lambda *ids: [{'action': {'castSpell': {'spellId': i}}} for i in ids]
        rot = {'priorityList': rows({'spellId': 2687}, sapper, {'spellId': 23925})}
        req = {'raid': {'parties': [{'players': [{'rotation': rot}]}]}}
        got = lambda r: r['raid']['parties'][0]['players'][0]['rotation']['priorityList']
        added = cons_sims.apply_job(req, {'cast': {'spellId': mine, 'condition': {'not': 1}}})
        self.assertEqual([r['action']['castSpell']['spellId'] for r in got(added)],
                         [{'spellId': 2687}, sapper, mine, {'spellId': 23925}])
        self.assertEqual(got(added)[2]['action']['condition'], {'not': 1})
        # One the rotation has already isn't added twice: only its condition changes.
        timed = cons_sims.apply_job(req, {'cast': {'spellId': sapper, 'condition': {'not': 1}}})
        self.assertEqual((len(got(timed)), got(timed)[1]['action']['condition']), (3, {'not': 1}))
        self.assertEqual(len(got(req)), 3)

    def test_uses(self):
        self.assertEqual(consumables.uses_of({'id': 1}, {'uses': {'every': 60, 'src': 'x'}}, {}, [27, 124]), (2.0, 'x'))

    def test_goal(self):
        self.assertEqual(consumables.goal({}, 'DPS'), '1% DPS')
        self.assertEqual(consumables.goal({'gold_points': 10}, 'pts'), '10 pts')

    def test_scoped(self):
        self.assertEqual(consumables.scoped(consumables.JS, 'consumables', None), consumables.JS)
        js = consumables.scoped(consumables.JS, 'consumables', 'balanced')
        self.assertFalse(re.search(r"'cs-(gp-data|range|val|live)'", js))
        self.assertNotIn("'#consumables .es", js)
        self.assertIn('cs-gold', js)


class WeightsTest(unittest.TestCase):
    def test_indices(self):
        at = tank_weights.indices()
        for s in [*tank_weights.STEPS, 'MeleeHit']:
            self.assertIn(s, at)
        self.assertEqual(at['MainHandDps'][0], 'pseudoStats')
        self.assertEqual(at['Dodge'][0], 'stats')  # the pseudo stat of the same name loses

    def test_with_bonus(self):
        req = tank_weights.with_bonus(request({}), ('stats', 2, 4), 20)
        again = tank_weights.with_bonus(req, ('stats', 2, 4), 5)
        row = lambda r: r['raid']['parties'][0]['players'][0]['bonusStats']['stats']  # noqa: E731
        self.assertEqual((row(req), row(again)), ([0, 0, 20, 0], [0, 0, 25, 0]))

    def test_weigh(self):
        res = {'base': (100, 0), **{s: (100 + 2 * n, 0) for s, n in tank_weights.STEPS.items()},
               'hit_under': (90, 3), 'hit_at': (97, 4), 'hit_over': (98, 0)}
        w, se, caps = tank_weights.weigh(res)
        self.assertEqual(set(w.values()), {2.0, 7})
        self.assertEqual((caps['hitBelow'], caps['hitAbove'], se['MeleeHit']), (7, 1, 5))


if __name__ == '__main__':
    unittest.main()
