#!/usr/bin/env python3
"""Tests for the tabs' pure helpers (BiS rows, hit views, talents, consumables):
python3 tools/bis_page/tests/test_tabs.py"""
import os
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import bislist, score  # noqa: E402
from bispage.tabs import consumables, talents  # noqa: E402


class BisListTest(unittest.TestCase):
    def test_picks_top_up_with_ties_when_the_list_marks_too_few(self):
        lst = [{'id': 1, 'loss': 0, 'bis': True}, {'id': 2, 'loss': 0.001}, {'id': 3, 'loss': 4}]
        self.assertEqual([x['id'] for x in bislist.picks_of('finger', lst)], [1, 2])
        self.assertEqual([x['id'] for x in bislist.picks_of('head', lst)], [1])

    def test_source_line_is_short_with_the_caveat_dim(self):
        line = bislist.src_line({'source': 'Barrow Deeps - Umbrinoth', 'caveat': 'unconfirmed', 'note': 'long · text'})
        self.assertTrue(line.startswith('Barrow Deeps - Umbrinoth <span class="dim"'))
        self.assertIn('· unconfirmed', line)
        # no short fields: the note's first part stands in
        self.assertEqual(bislist.src_line({'note': 'Quest: X · revealed 2026-12-15'}), 'Quest: X')

    def test_rank_text(self):
        self.assertEqual(bislist.rank_text(3, 0, True, 1000), 'BiS')
        self.assertEqual(bislist.rank_text(3, 10, False, 1000), '#3 · 1.0% behind')
        self.assertEqual(bislist.rank_text(3, -5, False, 1000), '#3 · 0.5% over BiS')


class SortRightTest(unittest.TestCase):
    """The row's big number follows the Sort toggle: the DPS delta in Sim, the Score in Score."""
    V2 = ('under', 'over')

    def test_sim_shows_the_dps_big_and_score_score_big(self):
        html = bislist.sort_right(('under',), {'under': 13.0}, {'under': 107.14, 'over': 107.14, 'hit': 1.1}, False)
        sim, score = html.split('<span class="byc">')
        self.assertIn('<b class="gain bad">\u221213.0 DPS</b>', sim)
        self.assertIn('<span class="sub2 sc">Score 107.1</span>', sim)
        self.assertIn('<b class="gain">Score 107.1</b>', score)
        self.assertIn('<span class="sub2 sc">\u221213.0 DPS</span>', score)
        # the item's hit is in its tooltip, not on the row
        self.assertNotIn('hit', html)

    def test_a_pick_is_bis_in_sim_and_its_score_in_score(self):
        html = bislist.sort_right(('under',), {'under': 0}, {'under': 50.0, 'over': 50.0, 'hit': 0}, True)
        sim, score = html.split('<span class="byc">')
        self.assertIn('<b class="gain gold">BiS</b>', sim)
        self.assertEqual(score, '<b class="gain gold">Score 50.0</b></span>')

    def test_hit_views_split_only_where_they_differ(self):
        html = bislist.sort_right(self.V2, {'under': 2.0, 'over': -3.0}, {'under': 80.0, 'over': 80.0, 'hit': 1}, False)
        sim, score = html.split('<span class="byc">')
        self.assertIn('<span class="vu"><b class="gain bad">\u22122.0 DPS</b></span><span class="vo"><b class="gain good">+3.0 DPS</b></span>', sim)
        self.assertIn('Score 80.0</span>', sim)
        self.assertIn('<b class="gain">Score 80.0</b>', score)
        self.assertIn('<span class="vu">\u22122.0 DPS</span><span class="vo">+3.0 DPS</span>', score)
        two = bislist.sort_right(self.V2, {'under': 1, 'over': 1}, {'under': 80.0, 'over': 79.0, 'hit': 1}, False)
        self.assertIn('Score <span class="vu">80.0</span><span class="vo">79.0</span>', two)

    def test_no_score(self):
        html = bislist.sort_right(('under',), {'under': 0}, None, False)
        self.assertIn('<span class="sub2 sc">no score</span>', html)
        self.assertIn('<b class="gain">No score</b><span class="sub2 sc">Same</span>', html)


class HasteScoreTest(unittest.TestCase):
    def test_haste_counts_as_bayovcore_attack_and_cast_speed(self):
        # Enchant Gloves - Minor Haste (effect 931) in db.json: 1% melee and spell haste. BayovCore reads
        # it as AttackSpeed and CastSpeed, and scored it 0 before the weights had haste (2026-12-29).
        order = ['Strength', 'Agility'] + ['X'] * 13 + ['SpellHaste'] + ['X'] * 4 + ['MeleeHaste']
        stats = [0] * 21
        stats[15] = stats[20] = 1
        st = score.item_stats({'stats': stats}, order)
        self.assertEqual(st, {'AttackSpeed': 1, 'CastSpeed': 1})
        self.assertAlmostEqual(score.base_score(st, {'AttackSpeed': 26.0, 'Strength': 2.2}), 26.0)


class HitViewTest(unittest.TestCase):
    def test_hit_under_the_cap_is_worth_more_in_the_over_view(self):
        # the set sits at 7%: an item with 1% more hit gains 1% under an 8% cap
        self.assertAlmostEqual(score.view_loss(5, 1, 7, 8, 10, 'over'), 15)
        # in the under view, hit past the cap is worth k less: 2% more hit, 1% of it past the cap
        self.assertAlmostEqual(score.view_loss(5, 2, 7, 8, 10, 'under'), -5)

    def test_rank_views_keep_list_order_on_ties(self):
        r = score.rank_views({'under': [0, 3, 3, 1]}, [0], views=('under',))['under']
        self.assertEqual(r['rank'], [1, 3, 4, 2])
        self.assertEqual(score.hit_label(8.0, 'over'), 'Hit 8%+')


class TalentsTest(unittest.TestCase):
    TREES = [{'name': 'A', 'talents': [0] * 4}, {'name': 'B', 'talents': [0] * 3}, {'name': 'C', 'talents': [0] * 2}]

    def test_short_parts_and_missing_trees_fill_with_zeros(self):
        self.assertEqual(talents.parse_build('0530-21', self.TREES), [[0, 5, 3, 0], [2, 1, 0], [0, 0]])

    def test_a_part_longer_than_its_tree_is_an_error(self):
        with self.assertRaises(ValueError):
            talents.parse_build('-0123', self.TREES)


class ConsumablesTest(unittest.TestCase):
    def test_values(self):
        self.assertAlmostEqual(consumables.stat_value({'Agility': 25}, {'Agility': 2.0}, 0.1), 5.0)
        g, se = consumables.sim_value({'a': {'dps': 110, 'se': 3}, 'b': {'dps': 100, 'se': 4}}, ('a', 'b'))
        self.assertEqual((g, se), (10, 5))

    def test_buff_length_from_the_tooltip(self):
        tip = '<span class="q2">Use: Increases agility by 25 for 1 hour.</span>'
        self.assertEqual(consumables.buff_secs(tip), 3600)
        self.assertIsNone(consumables.buff_secs('<span>Use: Restores 900 mana.</span>'))


if __name__ == '__main__':
    unittest.main()
