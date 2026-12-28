#!/usr/bin/env python3
"""Tests for the user's gear on the BiS tab (mygear.py, the BiS tab's rows) and reading it from the game
folder (gamegear.py): python3 tools/bis_page/tests/test_mygear.py"""
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import gamegear, mygear  # noqa: E402
from bispage.tabs import bis  # noqa: E402

RUN = {'cap': 8.0, 'below': 75.0, 'above': 15.0, 'flat': 75.0}


class HitFixTest(unittest.TestCase):
    def test_hit_under_the_cap_keeps_its_flat_weight(self):
        self.assertAlmostEqual(mygear.hit_fix(1, 6.0, 8.0, 75, 15, 75), 0)

    def test_hit_over_the_cap_counts_at_the_over_weight(self):
        # At the cap, 1% more hit is worth 15 points, not 75.
        self.assertAlmostEqual(mygear.hit_fix(1, 8.0, 8.0, 75, 15, 75), -60)

    def test_half_under_half_over(self):
        self.assertAlmostEqual(mygear.hit_fix(1, 7.5, 8.0, 75, 15, 75), -30)

    def test_losing_hit_at_the_cap_costs_the_under_weight(self):
        # A swap from a ring with 1% hit to one without, at exactly 8%: we drop to 7%, so it costs 75.
        self.assertAlmostEqual(mygear.hit_fix(-1, 8.0, 8.0, 75, 15, 75), 0)


class GainTest(unittest.TestCase):
    def test_gain_is_points_over_points_per_percent(self):
        # 52.7 points is 1% of our DPS: 26.35 points more reads +0.5%.
        self.assertAlmostEqual(mygear.gain_pct(126.35, 100, 0, 8.0, RUN, 52.7), 0.5)

    def test_gain_counts_hit_at_our_hit(self):
        # The new item's 1% hit is in its flat score at 75, but at the cap it is worth 15.
        self.assertAlmostEqual(mygear.gain_pct(175, 100, 1, 8.0, RUN, 50), (175 - 60 - 100) / 50)

    def test_texts_match_bayovcore(self):
        self.assertEqual(mygear.percent_text(0.84), '+0.8%')
        self.assertEqual(mygear.percent_text(0.03), '<0.1%')
        self.assertEqual(mygear.delta_text(0.84), '+0.8%')
        self.assertEqual(mygear.delta_text(0.0), 'Same')
        self.assertEqual(mygear.delta_text(-0.04), 'Same')
        self.assertEqual(mygear.delta_text(-0.42), '−0.4%')
        self.assertEqual(mygear.delta_text(None), '')

    def test_total_takes_the_best_of_each_slot(self):
        pieces = [{'slot': 'neck', 'gain': 0.5, 'score': 0}, {'slot': 'neck', 'gain': 0.3, 'score': 0},
                  {'slot': 'head', 'gain': 1.0, 'score': 0}, {'slot': 'back', 'gain': -0.2, 'score': 0}]
        self.assertAlmostEqual(mygear.total_gain(pieces, {'neck': [50]}, 50), 1.5)

    def test_second_ring_counts_only_over_the_stronger_worn_ring(self):
        # Worn rings score 40 and 60. The best ring gains 1.0% over the 40, the second scores 70, so over
        # the 60 it adds 10 points, 0.2%.
        pieces = [{'slot': 'finger', 'gain': 1.0, 'score': 90}, {'slot': 'finger', 'gain': 0.6, 'score': 70}]
        self.assertAlmostEqual(mygear.total_gain(pieces, {'finger': [40, 60]}, 50), 1.2)


class RowTest(unittest.TestCase):
    SC = {'under': 107.14, 'over': 100.0, 'hit': 1}

    def test_worn_row_has_no_gain_but_its_score(self):
        html = bis.mine_right({'have': 'worn', 'gain': None, 'sim': None}, self.SC, ('under', 'over'), 'DPS')
        self.assertIn('<b class="gain"></b>', html)
        self.assertIn('Score <span class="vu">107.1</span><span class="vo">100.0</span>', html)

    def test_sim_big_in_sim_sort_and_score_gain_big_in_score_sort(self):
        html = bis.mine_right({'have': None, 'gain': 0.84, 'sim': 6.3}, self.SC, ('under',), 'DPS')
        sim, score = html.split('<span class="byc">')
        self.assertIn('+6.3 DPS', sim)
        self.assertIn('<b class="gain good">+0.8%</b>', score)

    def test_rows_past_the_bulk_ranks_are_not_simmed(self):
        html = bis.mine_right({'have': None, 'gain': -0.4, 'sim': None}, self.SC, ('under',), 'DPS')
        self.assertIn('Not simmed', html)
        self.assertIn('<b class="gain bad">−0.4%</b>', html)

    def test_badges(self):
        self.assertIn('>Worn<', bis.have_chip({'have': 'worn'}))
        self.assertIn('ch-hv">Bags<', bis.have_chip({'have': 'bags'}))
        self.assertIn('>Bank<', bis.have_chip({'have': 'bank'}))
        self.assertEqual(bis.have_chip({'have': None}), '')

    def test_gear_day(self):
        self.assertEqual(bis.gear_day('2026-12-11 19:12:37'), 'Dec 11')


class GameGearTest(unittest.TestCase):
    def test_bags_win_over_the_bank(self):
        inv = {'bags': {'11815': 1}, 'bank': {'11815': 1, '22150': 1}, 'bankBags': {'13376': 1}, 'mail': {'1': 1}}
        self.assertEqual(gamegear.owned_items(inv), {11815: 'bags', 22150: 'bank', 13376: 'bank'})

    def test_registered_name_by_guid(self):
        text = ('BayovLedgerDataDB = {\n["reg"] = {\n{\n["g"] = "Player-1-AAA",\n["k"] = "Other-Realm",\n},\n'
                '{\n["k"] = "Shaman Name-EU PvP",\n["g"] = "Player-1-BBB",\n},\n},\n}\n')
        with tempfile.NamedTemporaryFile('w', suffix='.lua', delete=False) as f:
            f.write(text)
        try:
            self.assertEqual(gamegear.registered_name(f.name, 'Player-1-BBB'), 'Shaman Name-EU PvP')
            self.assertIsNone(gamegear.registered_name(f.name, 'Player-1-CCC'))
        finally:
            os.unlink(f.name)


if __name__ == '__main__':
    unittest.main()
