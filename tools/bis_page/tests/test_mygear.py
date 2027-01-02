#!/usr/bin/env python3
"""Tests for the user's gear on the BiS tab (mygear.py, the BiS tab's rows) and reading it from the game
folder (gamegear.py): python3 tools/bis_page/tests/test_mygear.py"""
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import bislist, gamegear, mygear, score  # noqa: E402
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
    def test_gain_is_points_over_points_per_dps(self):
        # 52.7 points is 1% of our DPS: 26.35 points more reads +0.5%.
        self.assertAlmostEqual(mygear.gain_dps(126.35, 100, 0, 8.0, RUN, 52.7), 0.5)

    def test_gain_counts_hit_at_our_hit(self):
        # The new item's 1% hit is in its flat score at 75, but at the cap it is worth 15.
        self.assertAlmostEqual(mygear.gain_dps(175, 100, 1, 8.0, RUN, 50), (175 - 60 - 100) / 50)

    def test_texts_match_bayovcore(self):
        self.assertEqual(mygear.delta_text(6.84), '+6.8 DPS')
        self.assertEqual(mygear.delta_text(0.0), 'Same')
        self.assertEqual(mygear.delta_text(-0.04), 'Same')
        self.assertEqual(mygear.delta_text(-4.42), '−4.4 DPS')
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


class HitViewTest(unittest.TestCase):
    """The gains follow the hit toggle, not our hit now (user, 2026-12-28)."""

    def test_score_gain_counts_all_hit_on_the_views_side(self):
        # A neck with 1.1% hit (base 63) over a worn one with 1% hit (base 48.8 - 15 = 33.8). Under the cap
        # both hits are at 75, over it at 15. 50 points is 1%.
        under = mygear.side_gain(63, 1.1, 33.8, 1.0, 75, 50)
        over = mygear.side_gain(63, 1.1, 33.8, 1.0, 15, 50)
        self.assertAlmostEqual(under, (63 + 82.5 - 33.8 - 75) / 50)
        self.assertAlmostEqual(over, (63 + 16.5 - 33.8 - 15) / 50)

    def test_score_gain_of_an_item_without_hit_over_one_with_hit(self):
        # A neck without hit loses the worn neck's 1% at 75 under the cap, and only at 15 over it.
        self.assertAlmostEqual(mygear.side_gain(107, 0, 34.8, 1.0, 75, 50), (107 - 109.8) / 50)
        self.assertAlmostEqual(mygear.side_gain(107, 0, 34.8, 1.0, 15, 50), (107 - 49.8) / 50)

    def test_sim_at_the_cap_losing_hit(self):
        # Our gear sims at 8.0% hit, the cap. The swap takes 1% hit away, so the sim counted it as hit
        # under the cap. Over the cap it is worth k (14.2) less, so the swap gains that much more.
        self.assertAlmostEqual(mygear.sim_view(4.8, -1, 8.0, 8.0, 14.2, 'under'), 4.8)
        self.assertAlmostEqual(mygear.sim_view(4.8, -1, 8.0, 8.0, 14.2, 'over'), 4.8 + 14.2)

    def test_sim_at_the_cap_adding_hit(self):
        # The swap adds 0.1% hit past the cap, which the sim counted over the cap. Under it, it is
        # worth 0.1 * k more.
        self.assertAlmostEqual(mygear.sim_view(6.3, 0.1, 8.0, 8.0, 14.2, 'under'), 6.3 + 1.42)
        self.assertAlmostEqual(mygear.sim_view(6.3, 0.1, 8.0, 8.0, 14.2, 'over'), 6.3)

    def test_sim_under_the_cap_crossing_it(self):
        # At 7.5% hit a swap with 1% more hit lands half under the cap and half over it.
        self.assertAlmostEqual(mygear.sim_view(10, 1, 7.5, 8.0, 20, 'under'), 10 + 20 * 0.5)
        self.assertAlmostEqual(mygear.sim_view(10, 1, 7.5, 8.0, 20, 'over'), 10 - 20 * 0.5)

    def test_sim_view_mirrors_the_bis_views_loss(self):
        # A gain is a negative loss, and the two views agree with score.view_loss on every side.
        for d in (-1.5, -0.3, 0, 0.4, 2):
            for H in (6.0, 7.7, 8.0, 9.2):
                for v in ('under', 'over'):
                    self.assertAlmostEqual(mygear.sim_view(3.0, d, H, 8.0, 14.2, v),
                                           -score.view_loss(-3.0, d, H, 8.0, 14.2, v))

    def test_an_item_with_the_same_hit_is_the_same_in_both_views(self):
        for v in ('under', 'over'):
            self.assertAlmostEqual(mygear.sim_view(3.2, 0, 8.0, 8.0, 14.2, v), 3.2)
        self.assertAlmostEqual(mygear.side_gain(60, 1, 40, 1, 75, 50), mygear.side_gain(60, 1, 40, 1, 15, 50))


class RowTest(unittest.TestCase):
    SC = {'under': 107.14, 'over': 100.0, 'hit': 1}

    def test_worn_row_has_no_gain_but_its_score(self):
        html = bis.mine_right({'have': 'worn', 'base': True, 'gain': None, 'sim': None}, self.SC, ('under', 'over'), 'DPS')
        self.assertIn('<b class="gain"></b>', html)
        self.assertIn('Score <span class="vu">107.1</span><span class="vo">100.0</span>', html)

    def test_sim_big_in_sim_sort_and_score_gain_big_in_score_sort(self):
        html = bis.mine_right({'have': None, 'base': False, 'gain': {'under': 0.84}, 'sim': {'under': 6.3}}, self.SC, ('under',), 'DPS')
        sim, score = html.split('<span class="byc">')
        self.assertIn('+6.3 DPS', sim)
        self.assertIn('<b class="gain good">+0.8 DPS</b>', score)

    def test_rows_past_the_bulk_ranks_are_not_simmed(self):
        html = bis.mine_right({'have': None, 'base': False, 'gain': {'under': -0.4}, 'sim': None}, self.SC, ('under',), 'DPS')
        self.assertIn('Not simmed', html)
        self.assertIn('<b class="gain bad">−0.4 DPS</b>', html)

    def test_gains_in_both_hit_views(self):
        g = {'have': None, 'base': False, 'gain': {'under': 0.66, 'over': 0.54}, 'sim': {'under': 7.7, 'over': 6.3}}
        sim, sc = bis.mine_right(g, self.SC, ('under', 'over'), 'DPS').split('<span class="byc">')
        self.assertIn('<span class="vu"><b class="gain good">+7.7 DPS</b></span><span class="vo"><b class="gain good">+6.3 DPS</b></span>', sim)
        self.assertIn('<span class="vu"><b class="gain good">+0.7 DPS</b></span><span class="vo"><b class="gain good">+0.5 DPS</b></span>', sc)

    def test_one_gain_when_both_views_agree(self):
        g = {'have': None, 'base': False, 'gain': {'under': 0.37, 'over': 0.37}, 'sim': {'under': 3.2, 'over': 3.2}}
        html = bis.mine_right(g, self.SC, ('under', 'over'), 'DPS')
        self.assertNotIn('class="vu"><b', html)
        self.assertIn('<b class="gain good">+3.2 DPS</b>', html)

    def test_badges(self):
        self.assertIn('>Worn<', bis.have_chip({'have': 'worn'}))
        self.assertIn('ch-hv">Bags<', bis.have_chip({'have': 'bags'}))
        self.assertIn('>Bank<', bis.have_chip({'have': 'bank'}))
        self.assertEqual(bis.have_chip({'have': None}), '')

    def test_gear_day(self):
        self.assertEqual(bis.gear_day('2026-12-11 19:12:37'), 'Dec 11')


class ExpertiseGainTest(unittest.TestCase):
    """Expertise follows the cap toggle like hit when the weights run has an expertise cap (2026-12-30)."""

    class SC:
        hit_views = True
        caps = {'Hit': {'below': 75.0, 'above': 15.0, 'cap': 8.0, 'k': 15.0, 'set': 8.0, 'flat': 75.0},
                'Expertise': {'below': 50.0, 'above': 0.0, 'cap': 4.6, 'k': 12.5, 'set': 4.1, 'flat': 50.0}}
        # 100 base points, plus a hit and an expertise value by item id
        ITEMS = {1: (100, 0, 1), 2: (100, 0, 0), 3: (100, 1, 0)}

        def score(self, x, slot):
            b, h, e = self.ITEMS[x['id']]
            return {'under': b + h * 75 + e * 50, 'over': b + h * 15, 'hit': h, 'exp': e, 'fx': None}

    def gear(self, worn_id, sim=None):
        g = mygear.MyGear.__new__(mygear.MyGear)
        g.SC = self.SC()
        g.caps, g.per, g.views = g.SC.caps, 50.0, ('under', 'over')
        g.run = {'cap': 8.0, 'below': 75.0, 'above': 15.0, 'flat': 75.0}
        g.worn = [{} for _ in bislist.EQUIP_SLOTS]
        g.worn[1] = {'id': worn_id}
        g.have, g.cur_caps = {}, {'Hit': 8.0, 'Expertise': 4.1}
        g.sim = sim or {}
        return g

    def test_score_gain_counts_expertise_on_the_views_side(self):
        g = self.gear(2).entry('neck', {'id': 1})
        self.assertAlmostEqual(g['gain']['under'], 50 / 50)
        self.assertAlmostEqual(g['gain']['over'], 0)
        self.assertAlmostEqual(g['score']['under'], 150)

    def test_hit_for_expertise_in_both_views(self):
        g = self.gear(3).entry('neck', {'id': 1})
        self.assertAlmostEqual(g['gain']['under'], (150 - 175) / 50)
        self.assertAlmostEqual(g['gain']['over'], (100 - 115) / 50)

    def test_sim_gain_moves_by_the_expertise_too(self):
        # The sim ran at 4.1% expertise. The swap adds 1%, 0.5 of it under the 4.6% cap. Under the caps
        # the other 0.5 is worth 12.5 more a percent, over them the 0.5 under the cap is worth 12.5 less.
        g = self.gear(2, sim={('neck', 1): (5.0, 1)}).entry('neck', {'id': 1})
        self.assertAlmostEqual(g['sim']['under'], 5.0 + 12.5 * 0.5)
        self.assertAlmostEqual(g['sim']['over'], 5.0 - 12.5 * 0.5)

    def test_each_cap_has_its_own_side(self):
        # Four views, hit's side then expertise's. Item 1 (1% expertise) replaces item 3 (1% hit).
        g = self.gear(3)
        g.views = score.CAP_VIEWS
        e = g.entry('neck', {'id': 1})
        self.assertAlmostEqual(e['gain']['uu'], (150 - 175) / 50)
        self.assertAlmostEqual(e['gain']['uo'], (100 - 175) / 50)
        self.assertAlmostEqual(e['gain']['ou'], (150 - 115) / 50)
        self.assertAlmostEqual(e['gain']['oo'], (100 - 115) / 50)


class NotedEnchantTest(unittest.TestCase):
    def test_reads_logchecks_notes(self):
        self.assertEqual(mygear.noted_enchants([
            'enchant 1893 on Spiritcaller Armor (Intellect +10) taken from the client data as +10 Intellect',
            'enchant 8737 on Treads of The Five Thunders (Speed Increase) does more than add stats, left off',
            "not in the sim's database, left off: Primitive Mantle (154)"]),
            {'Spiritcaller Armor': (1893, 'Intellect +10'), 'Treads of The Five Thunders': (8737, 'Speed Increase')})
        self.assertEqual(mygear.noted_enchants(None), {})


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
