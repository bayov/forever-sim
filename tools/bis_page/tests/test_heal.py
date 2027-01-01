"""Tests of the healer lists' side of the page: the bench settings, the consumables and the measured weights."""
import json
import os
import sys
import tempfile
import types
import unittest
from unittest import mock

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

import heal_weights  # noqa: E402
from bispage import bench, core, score  # noqa: E402
from bispage.steps import cons_sims  # noqa: E402

SPEC = core.load_spec('healing_priest')
with open(os.path.join(core.REPO, SPEC['consumables']['slots'])) as f:
    SLOTS = json.load(f)


def presets(work):
    return dict((p['key'], c) for p, c in core.Ctx(SPEC, work).presets())


class BenchTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.at = presets(tmp.name)

    def test_flags(self):
        """Holy heals tanks and the raid, with our race and professions on the raid request too."""
        f = bench.flags(self.at['holy'])
        self.assertEqual(f[f.index('-heal-roles') + 1], 'tank,raid')
        with open(f[f.index('-heal-raid-settings') + 1]) as fh:
            pl = json.load(fh)['raid']['parties'][0]['players'][0]
        self.assertEqual((pl['race'], [pl['profession1'], pl['profession2']]), (SPEC['race'], SPEC['professions']))
        f = bench.flags(self.at['discipline'])
        self.assertEqual(f[f.index('-heal-roles') + 1], 'tank')
        self.assertNotIn('-heal-raid-settings', f)
        self.assertEqual(f[f.index('-use-dur') + 1], '0')

    def test_heal_run(self):
        """One paired run scores every job, a job that changes nothing is the base, and Holy's go on both requests."""
        ctx, seen = self.at['holy'], {}

        def scores(_ctx, _base, variants, _iters, _work):
            seen.update(variants)
            return {n: {'dps': i, 'se': 0} for i, n in enumerate(['base', *variants])}
        with mock.patch.object(bench, 'heal_scores', scores):
            got = cons_sims.run(ctx, ctx.cache)
        self.assertNotIn('flask_FlaskOfDistilledWisdom', seen)
        self.assertEqual(got['flask_FlaskOfDistilledWisdom'], got['base'])
        for req in seen['flask_none']:
            self.assertFalse(req['raid']['parties'][0]['players'][0]['consumes'].get('flask'))


class ConsumablesTest(unittest.TestCase):
    def test_every_pick_of_the_presets_is_listed(self):
        """Each consumable of a preset's requests is one its slot marks, so the tab can't miss one."""
        with tempfile.TemporaryDirectory() as work:
            for key, ctx in presets(work).items():
                for req in filter(None, (cons_sims.bis_request(ctx), bench.raid_request(ctx))):
                    left = dict(req['raid']['parties'][0]['players'][0]['consumes'])
                    for s in SLOTS['slots']:
                        for it in s['items']:
                            job = SLOTS['jobs'][it['sim'][0]]
                            if cons_sims.in_request(req, job):
                                for path in job:
                                    left.pop(path.split('.')[2], None)
                    self.assertEqual(left, {}, key)

    def test_items_have_a_source(self):
        known = {}
        for p in SPEC['consumables']['items']:
            with open(os.path.join(core.REPO, p)) as f:
                known.update(json.load(f))
        for s in SLOTS['slots']:
            for it in s['items']:
                self.assertIn(str(it['id']), known)


class WeightsTest(unittest.TestCase):
    def test_weigh(self):
        res = {'base': {'dps': 100, 'se': 0}, **{s: {'dps': 100 + 2 * n, 'se': n} for s, n in heal_weights.STEPS.items()}}
        w, se = heal_weights.weigh(res)
        self.assertEqual((set(w.values()), set(se.values())), ({2.0}, {1.0}))
        self.assertEqual(w['SpellPower'], w['HealingPower'])

    def test_scorer(self):
        """A healer item scores its stats by the list's own weights: no hit, no procs."""
        with tempfile.TemporaryDirectory() as work:
            path = os.path.join(work, 'x.bis.json')
            with open(os.path.join(work, 'x.weights.json'), 'w') as f:
                json.dump({'score': 1000, 'weights': {'HealingPower': 0.05, 'SpellCrit': 2, 'MP5': 0.5},
                           'se': {'HealingPower': 0.01, 'SpellCrit': 0.5, 'MP5': 0.4}}, f)
            got = score.ListWeightsScorer.load_run(score.ListWeightsScorer, types.SimpleNamespace(list_path=path))
        self.assertEqual(got['weights'][score.ListWeightsScorer.names['HealingPower']], 0.05)
        self.assertEqual(len(got['weights']), 2)  # MP5 is lost in the noise
        self.assertEqual((got['hitBelow'], got['hitAbove'], got['dps']), (0, 0, 1000))


if __name__ == '__main__':
    unittest.main()
