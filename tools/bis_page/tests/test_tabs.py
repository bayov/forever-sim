#!/usr/bin/env python3
"""Tests for the tabs' pure helpers (BiS rows, hit views, talents, consumables):
python3 tools/bis_page/tests/test_tabs.py"""
import json
import os
import shutil
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import ahprice, bislist, score  # noqa: E402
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

    def test_score_places_follow_the_score_with_ties_and_no_score_in_sim_order(self):
        # sim ranks 1..5, scores: 10, None, 30, 10, 20
        self.assertEqual(bislist.sort_places([10, None, 30, 10, 20], [1, 2, 3, 4, 5]), [3, 5, 1, 4, 2])

    def test_by_sort_spans(self):
        self.assertEqual(bislist.by_sort('#2', '#2', '#2'), '#2')
        self.assertEqual(bislist.by_sort('#2', '#5'), '<span class="bys">#2</span><span class="byc">#5</span>')
        self.assertEqual(bislist.by_sort('#2', '#5', '#4'), '<span class="bys">#2</span><span class="byc">'
                         '<span class="bb">#5</span><span class="bm">#4</span></span>')

    def test_rank_text(self):
        self.assertEqual(bislist.rank_text(3, 0, True), 'BiS')
        self.assertEqual(bislist.rank_text(3, 10, False), '#3 · 10.0 DPS behind')
        self.assertEqual(bislist.rank_text(3, -5, False), '#3 · 5.0 DPS over BiS')


class SwapTest(unittest.TestCase):
    """Chained Essence of Eranikus (10455) is a swap: first in the list, but never one of the two worn."""
    LST = [{'id': 10455, 'name': 'E', 'loss': -6.0}, {'id': 1, 'name': 'A', 'loss': 0.0, 'bis': True},
           {'id': 2, 'name': 'B', 'loss': 0.0, 'bis': True}, {'id': 3, 'name': 'C', 'loss': 2.0}]

    def test_it_goes_on_for_its_use_and_two_others_stay_on(self):
        self.assertIn(10455, bislist.swap_ids())
        entries, cut = bislist.prio_entries(self.LST)
        self.assertEqual([e['when'] for e in entries[:cut]], ['use ready', 'always', 'always'])
        self.assertEqual(bislist.never_on(self.LST), {3})

    def test_the_picks_leave_it_out(self):
        self.assertEqual([x['id'] for x in bislist.picks_of('trinket', self.LST)], [1, 2])


class AhPriceTest(unittest.TestCase):
    def test_the_real_lowest_is_the_price(self):
        self.assertEqual(ahprice.price('1000,50000,900,40000,3,1000;2500,,50000,3'), (50000, 1000))

    def test_a_later_higher_raw_lowest_wins(self):
        # as for Pristine Black Diamond: the real lowest is old, the raw lowest a month newer and higher
        self.assertEqual(ahprice.price('1794942479,140000,1798392850,149999,332,1798392850'), (149999, 1798392850))

    def test_a_later_lower_raw_lowest_may_be_bait(self):
        self.assertEqual(ahprice.price('1000,50000,1100,10000,3,1100'), (50000, 1000))
        self.assertEqual(ahprice.price('1000,50000,100000,10000,3,1100'), (10000, 100000))

    def test_no_price(self):
        self.assertIsNone(ahprice.price(',,1000,,9,1000;2509,,28399,263'))

    def test_newest_over_files_and_note_fix(self):
        import re
        import tempfile
        with tempfile.TemporaryDirectory() as d:
            paths = []
            for n, row in enumerate(('1000,92098,1000,92098,4,1000', '2000,140000,2000,140000,3,2000')):
                p = os.path.join(d, f'{n}.lua')
                open(p, 'w').write('BayovAuctionDataDB = {\n["items"] = {\n["18335"] = "%s",\n["7"] = "1,1,1,1,1,1",\n}}\n' % row)
                paths.append(p)
            g, day = ahprice.latest(18335, paths)
            self.assertEqual(g, 14.0)
            self.assertRegex(day, r'^1970-01-01$|^\d{4}-\d\d-\d\d$')
            self.assertIsNone(ahprice.latest(99, paths))
        self.assertEqual(ahprice.fmt_g(14.0), '14')
        self.assertEqual(ahprice.fmt_g(5.1), '5.1')

    def test_notes_get_the_scan_prices(self):
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, 'a.lua')
            t = 1798392850
            rows = {'18335': 150000, '279945': 120000, '252939': 800000, '16253': 3000000, '16673': 52000,
                    '18332': 4400, '12036:12742': 61000, '12036:12743': 49000, '12036:12744': 1000}
            with open(p, 'w') as f:
                f.write('BayovAuctionDataDB = {\n["items"] = {\n')
                for k, c in rows.items():
                    # an old cheap roll of 12036 (12744) is a month older than the rest
                    at = t - 40 * 86400 if k == '12036:12744' else t
                    f.write(f'["{k}"] = "{at},{c},{at},{c},1,{at}",\n')
                f.write('}}\n')
            names = {'Pristine Black Diamond': [18335], 'Sewing Machine': [279945],
                     'Pattern: Black Dragonscale Helm': [252939], 'Formula: Enchant Chest - Greater Stats': [16253],
                     'Cord of Elements': [16673], 'Libram of Rapidity': [18332]}
            P = ahprice.Prices([p], names)
        helm = {'id': 252605, 'name': 'Black Dragonscale Helm'}
        self.assertEqual(P.fix('On AH ~296g · or Leatherworking 300 · pattern on AH ~91g', helm),
                         'On AH ~296g · or Leatherworking 300 · pattern on AH ~80g')
        self.assertEqual(P.fix('pattern ~91g · Sewing Machine ~14g', helm), 'pattern ~80g · Sewing Machine ~12g')
        self.assertEqual(P.fix('Azerothian Diamond (~1g) + Pristine Black Diamond (~75g on AH)', helm),
                         'Azerothian Diamond (~1g) + Pristine Black Diamond (~15g on AH)')
        five = {'id': 227006, 'name': 'Gauntlets of The Five Thunders'}
        self.assertEqual(P.fix('Gauntlets of Elements (Emberseer, UBRS) + Cord of Elements (BoE ~6g) · or 47g at Mokvar after', five),
                         'Gauntlets of Elements (Emberseer, UBRS) + Cord of Elements (BoE ~5.2g) · or 47g at Mokvar after')
        self.assertEqual(P.fix('or ~9g at Mokvar after · ~25g mats', five), 'or ~9g at Mokvar after · ~25g mats')
        # the cheapest roll seen lately, not the month old one
        neck = {'id': 12036, 'suffix': 951, 'name': 'Granite Necklace of the Gorilla'}
        self.assertEqual(P.fix('Random world drop · other suffixes on AH ~5.8g', neck), 'Random world drop · other suffixes on AH ~4.9g')
        # a roll's own price needs the game's bonus ID
        self.assertEqual(P.fix('On AH ~9g', neck), 'On AH ~9g')
        self.assertEqual(P.fix('On AH ~9g', dict(neck, bonus=12742)), 'On AH ~6.1g')
        gs = {'id': 1891, 'name': 'Enchant Chest - Greater Stats'}
        self.assertEqual(P.fix('Formula on AH ~351g', gs, slot=False), 'Formula on AH ~300g')
        # an enchant's "On AH" isn't its own item
        self.assertEqual(P.fix('On AH ~9g', gs, slot=False), 'On AH ~9g')
        arc = {'id': 2543, 'name': 'Arcanum of Rapidity'}
        self.assertEqual(P.fix('Libram ~0.5g · Pristine Black Diamond ~75g on AH', arc, slot=False),
                         'Libram ~0.44g · Pristine Black Diamond ~15g on AH')
        self.assertIn(('Sewing Machine', 279945, 14.0, 12.0, ahprice.day(t)), P.summary())
        self.assertEqual(ahprice.fmt_g(0.44), '0.44')

    def test_snapshot_prices(self):
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, 'ah_prices.json')
            with open(p, 'w') as f:
                json.dump({'made': 'x', 'items': {'252605': [950000, 1798392850]}}, f)
            P = ahprice.Prices.from_snapshot(p, d)
            self.assertEqual(len(ahprice.Prices.from_snapshot(os.path.join(d, 'none.json'), d)), 0)
        self.assertEqual(P.fix('On AH ~296g', {'id': 252605, 'name': 'Black Dragonscale Helm'}), 'On AH ~95g')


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


# ---------------------------------------------------------------- the expertise cap (2026-12-30)
STATS_GO = ('package stats\nconst (\n\tStrength Stat = iota\n\tAgility\n\tMeleeHit\n\tExpertise\n\tAttackPower\n'
            '\tLen\n)\n')
ORDER = ['Strength', 'Agility', 'MeleeHit', 'Expertise', 'AttackPower']
HIT_RUN = {'weights': {'Strength': 2.0, 'Hit': 72.0, 'Expertise': 49.0, 'AttackPower': 1.0}, 'hitBelow': 72.0,
           'hitAbove': 0.0, 'hitCap': 8.0, 'dpsPer': 0.25, 'dps': 1000.0}
EXP_RUN = dict(HIT_RUN, expertiseBelow=49.0, expertiseAbove=0.0, expertiseCap=4.6)


def stats(strength=0, hit=0, exp=0):
    return [strength, 0, hit, exp, 0]


class FakeCtx:
    """What Scorer reads from a build: statweights.json, db.json and stats.go in a temp folder, the
    spec, the item db and the list (neck: a pick with 1% expertise, one with 1% hit, one with both)."""

    def __init__(self, tmp, run, toggle=True):
        os.makedirs(os.path.join(tmp, 'bayovui/generated'), exist_ok=True)
        os.makedirs(os.path.join(tmp, 'assets/database'), exist_ok=True)
        os.makedirs(os.path.join(tmp, 'sim/core/stats'), exist_ok=True)
        for rel, text in (('bayovui/generated/statweights.json', json.dumps({'run': run})),
                          ('assets/database/db.json', '{}'), ('sim/core/stats/stats.go', STATS_GO)):
            with open(os.path.join(tmp, rel), 'w') as f:
                f.write(text)
        self.tmp = tmp
        self.spec = {'weights_run': 'run', 'hit_toggle': toggle}
        self.effects_path = os.path.join(tmp, 'none.effects.json')
        self.db = {1: {'stats': stats(strength=10, exp=1)}, 2: {'stats': stats(strength=10, hit=1)},
                   3: {'stats': stats(strength=10, hit=1, exp=1)}, 4: {'stats': stats(strength=40)},
                   5: {'stats': stats(exp=2)}}
        neck = [{'id': 1, 'name': 'A', 'loss': 0, 'bis': True}, {'id': 2, 'name': 'B', 'loss': 3.0}]
        self.list = {'slots': {'neck': neck, 'head': [{'id': 5, 'name': 'C', 'loss': 0, 'bis': True}]}, 'enchants': {}}

    def wow_path(self, rel):
        return os.path.join(self.tmp, rel)

    path = wow_path


class ExpertiseCapTest(unittest.TestCase):
    def scorer(self, run, toggle=True, set_hit=7.8):
        tmp = tempfile.mkdtemp()
        self.addCleanup(shutil.rmtree, tmp)
        return score.Scorer(FakeCtx(tmp, run, toggle), set_hit)

    def test_caps_loss_adds_one_correction_per_stat(self):
        caps = {'Hit': {'set': 7.8, 'cap': 8.0, 'k': 10.0}, 'Expertise': {'set': 4.1, 'cap': 4.6, 'k': 5.0}}
        # 1% hit past 7.8%: 0.2 lands under the cap. 1% expertise past 4.1%: 0.5 lands under it.
        self.assertAlmostEqual(score.caps_loss(2.0, {'Hit': 1, 'Expertise': 1}, caps, 'over'), 2.0 + 10 * 0.2 + 5 * 0.5)
        self.assertAlmostEqual(score.caps_loss(2.0, {'Hit': 1, 'Expertise': 1}, caps, 'under'), 2.0 - 10 * 0.8 - 5 * 0.5)
        # only expertise: the hit correction stays out
        self.assertAlmostEqual(score.caps_loss(2.0, {'Expertise': 1}, caps, 'over'), 2.0 + 2.5)
        # a stat we can't tell (rings that differ in it) keeps the list's loss for that stat
        self.assertAlmostEqual(score.caps_loss(2.0, {}, caps, 'over'), 2.0)

    def test_caps_loss_with_hit_alone_is_view_loss(self):
        caps = {'Hit': {'set': 7, 'cap': 8, 'k': 10}}
        for d in (-1.5, 0, 0.4, 2):
            for v in ('under', 'over'):
                self.assertAlmostEqual(score.caps_loss(5, {'Hit': d}, caps, v), score.view_loss(5, d, 7, 8, 10, v))

    def test_views_name_each_stats_side(self):
        self.assertEqual([score.side(v, 'Hit') for v in score.CAP_VIEWS], ['under', 'under', 'over', 'over'])
        self.assertEqual([score.side(v, 'Expertise') for v in score.CAP_VIEWS], ['under', 'over', 'under', 'over'])
        self.assertEqual(score.side('over', 'Expertise'), 'over')
        self.assertEqual(score.flip('uu', 'Expertise'), 'uo')
        self.assertEqual(score.flip('uo', 'Hit'), 'oo')
        self.assertEqual(score.flip('under', 'Hit'), 'over')

    def test_labels_name_the_stats_side_in_the_view(self):
        caps = {'Hit': 8.0, 'Expertise': 4.6}
        self.assertEqual(score.side_label(caps, 'Hit', 'ou'), 'Hit 8%+')
        self.assertEqual(score.side_label(caps, 'Hit', 'uo'), 'Hit <8%')
        self.assertEqual(score.side_label(caps, 'Expertise', 'uo'), 'Exp 4.6%+')
        self.assertEqual(score.side_label(caps, 'Expertise', 'ou'), 'Exp <4.6%')
        # a run with only the hit cap names hit, as before
        self.assertEqual(score.side_label({'Hit': 8.0}, 'Hit', 'over'), 'Hit 8%+')
        self.assertEqual(score.cap_label('Exp', 5.75, 'under'), 'Exp <5.75%')

    def test_score_views_count_expertise_like_hit(self):
        sc = self.scorer(EXP_RUN)
        self.assertEqual(sc.views_list, score.CAP_VIEWS)
        s = sc.score({'id': 3}, 'neck')
        self.assertAlmostEqual(s['uu'], 20 + 72 + 49)
        self.assertAlmostEqual(s['uo'], 20 + 72)
        self.assertAlmostEqual(s['ou'], 20 + 49)
        self.assertAlmostEqual(s['oo'], 20)
        self.assertAlmostEqual(s['under'], s['uu'])
        self.assertAlmostEqual(s['over'], s['oo'])
        self.assertEqual((s['hit'], s['exp']), (1, 1))
        self.assertEqual(sc.label('Expertise', 'under'), 'Exp <4.6%')
        self.assertEqual(sc.label('Hit', 'over'), 'Hit 8%+')
        self.assertEqual(sc.side_label('Expertise', 'uo'), 'Exp 4.6%+')
        # the set's expertise is the picks': 1% on the neck and 2% on the head
        self.assertAlmostEqual(sc.E, 3.0)

    def test_run_without_expertise_fields_is_unchanged(self):
        sc = self.scorer(HIT_RUN)
        self.assertEqual(list(sc.caps), ['Hit'])
        s = sc.score({'id': 3}, 'neck')
        # expertise is in the base at its flat weight in both views
        self.assertAlmostEqual(s['under'], 20 + 49 + 72)
        self.assertAlmostEqual(s['over'], 20 + 49)
        self.assertEqual(s['exp'], 0)
        self.assertEqual(sc.views_list, score.VIEWS)
        self.assertEqual(sc.label('Hit', 'over'), 'Hit 8%+')
        self.assertEqual(sc.side_label('Hit', 'over'), 'Hit 8%+')
        neck = [{'id': 1, 'loss': 0, 'bis': True}, {'id': 2, 'loss': 3.0}, {'id': 3, 'loss': 5.0}]
        vw = sc.views('neck', neck, neck[:1])
        # only hit moves the losses: k = 72 * 0.25 = 18, 0.2 of the 1% lands under the 8% cap
        self.assertEqual([round(x, 6) for x in vw['over']['loss']], [0, 3.0 + 18 * 0.2, 5.0 + 18 * 0.2])
        self.assertEqual([round(x, 6) for x in vw['under']['loss']], [0, 3.0 - 18 * 0.8, 5.0 - 18 * 0.8])

    def test_views_move_losses_by_hit_and_expertise(self):
        sc = self.scorer(EXP_RUN)
        neck = [{'id': 1, 'loss': 0, 'bis': True}, {'id': 2, 'loss': 3.0}, {'id': 3, 'loss': 5.0},
                {'id': 4, 'loss': 1.0}]
        vw = sc.views('neck', neck, neck[:1])
        kh, ke = 72 * 0.25, 49 * 0.25
        # set at 7.8% hit and 3% expertise (cap 4.6). Item 2 swaps 1% expertise for 1% hit, item 4
        # loses the pick's 1% expertise, all of it under the cap. Each stat moves by its own side.
        over = [0, 3.0 + kh * 0.2 - ke * 1, 5.0 + kh * 0.2, 1.0 - ke * 1]
        under = [0, 3.0 - kh * 0.8, 5.0 - kh * 0.8, 1.0]
        hit_over = [0, 3.0 + kh * 0.2, 5.0 + kh * 0.2, 1.0]
        exp_over = [0, 3.0 - kh * 0.8 - ke * 1, 5.0 - kh * 0.8, 1.0 - ke * 1]
        for v, want in (('oo', over), ('uu', under), ('ou', hit_over), ('uo', exp_over)):
            self.assertEqual([round(x, 6) for x in vw[v]['loss']], [round(x, 6) for x in want], v)
        self.assertEqual(vw['oo']['rank'], [3, 2, 4, 1])
        self.assertEqual(vw['ou']['rank'], [1, 3, 4, 2])

    def test_enchant_score_counts_expertise_under_the_cap(self):
        sc = self.scorer(EXP_RUN)
        sc.enchants = {9: [{'effectId': 9, 'stats': stats(exp=1)}]}
        self.assertAlmostEqual(sc.enchant_score({'id': 9}), 49)

    def test_no_toggle_keeps_one_view(self):
        sc = self.scorer(EXP_RUN, toggle=False)
        neck = [{'id': 1, 'loss': 0, 'bis': True}, {'id': 2, 'loss': 3.0}]
        self.assertEqual(sc.views('neck', neck, neck[:1])['under']['loss'], [0, 3.0])


if __name__ == '__main__':
    unittest.main()
