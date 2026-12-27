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
