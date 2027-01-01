#!/usr/bin/env python3
"""Tests for a spec with presets and the shortlist scorer: python3 tools/bis_page/tests/test_presets.py"""
import json
import os
import sys
import tempfile
import types
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import bislist, core, presets, score  # noqa: E402


class PresetsTest(unittest.TestCase):
    def ctx(self):
        cs = [({'key': k, 'label': k.title()}, types.SimpleNamespace(n=k)) for k in ('one', 'two')]
        return types.SimpleNamespace(presets=lambda: cs)

    def test_keys_get_the_preset_and_item_ids_stay_shared(self):
        h = '<a data-tip="123"></a><a data-tip="123|p:head:1"></a><a data-tip="b:hit:under"></a>'
        self.assertEqual(presets.prefix(h, 'one'), '<a data-tip="123"></a><a data-tip="123|one/p:head:1"></a>'
                                                   '<a data-tip="one/b:hit:under"></a>')

    def test_build_puts_every_preset_in_one_section_and_shows_the_first(self):
        mod = types.SimpleNamespace(build=lambda c, t: {
            'html': f'<section id="bis" role="tabpanel"><i data-tip="5|p:x:1">{c.n}</i></section>',
            'css': 'x', 'tips': {'5': 'item', 'e:x:1': c.n}, 'ranks': {'p:x:1:under': c.n}})
        r = presets.build(self.ctx(), {'id': 'bis'}, mod)
        self.assertEqual(r['html'].count('<section'), 1)
        self.assertIn('data-preset="one"><i', r['html'])
        self.assertIn('data-preset="two" hidden><i', r['html'])
        self.assertEqual(r['tips'], {'5': 'item', 'one/e:x:1': 'one', 'two/e:x:1': 'two'})
        self.assertEqual(r['ranks'], {'one/p:x:1:under': 'one', 'two/p:x:1:under': 'two'})
        self.assertEqual(r['css'], 'x')

    def test_a_preset_adds_to_the_spec_s_objects(self):
        s = core.preset_spec({'name': 'w', 'loss': {'unit': 'pts', 'label': 'S'}, 'list': 'a'},
                             {'key': 'k', 'list': 'b', 'loss': {'unit': 'x'}})
        self.assertEqual((s['name'], s['list'], s['loss']), ('w/k', 'b', {'unit': 'x', 'label': 'S'}))

    def test_specs_load(self):
        self.assertEqual(core.load_spec('protection_warrior')['name'], 'protection_warrior')
        self.assertTrue(core.load_spec('protection_warrior')['list'].endswith('_balanced.bis.json'))
        self.assertNotIn('presets', core.load_spec('enhancement_shaman'))


class ShortlistScorerTest(unittest.TestCase):
    def test_reads_the_shortlist_s_totals_at_each_side_of_the_cap(self):
        d = tempfile.mkdtemp()
        json.dump({'regimes': ['current', 'below 8% hit', 'above 8% hit'],
                   'weights': {'current': ['Stamina 0.5'], 'below 8% hit': ['Hit 8'], 'above 8% hit': ['Hit 1']},
                   'slots': {'head': [{'id': 7, 'total': [1, 2, 3]}]}}, open(os.path.join(d, 'l.shortlist.json'), 'w'))
        sc = score.ShortlistScorer.__new__(score.ShortlistScorer)
        run = sc.load_run(types.SimpleNamespace(list_path=os.path.join(d, 'l.bis.json'), list={'dps': 1000}))
        self.assertEqual((run['hitBelow'], run['hitAbove'], run['dpsPer'], run['dps']), (8, 1, 1.0, 1000))
        sc.items, sc.order, sc.suffixes = {7: {'stats': []}}, [], {}
        r = sc.score({'id': 7}, 'head')
        self.assertEqual((r['under'], r['over']), (2, 3))
        self.assertIsNone(sc.score({'id': 8}, 'head'))

    def test_enhancement_scorer_has_no_tank_stats(self):
        self.assertNotIn('Stamina', score.Scorer.names)
        self.assertIn('Stamina', score.ShortlistScorer.names)


class FightTextTest(unittest.TestCase):
    def test_the_spec_s_words_or_the_fight_lengths(self):
        c = types.SimpleNamespace(spec={}, dur=170, use_dur=90)
        self.assertEqual(bislist.fight_text(c), '170s, uses valued on a 90s fight')
        c.spec = {'fight': '4 bosses'}
        self.assertEqual(bislist.fight_text(c), '4 bosses')


if __name__ == '__main__':
    unittest.main()
