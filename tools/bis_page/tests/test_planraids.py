#!/usr/bin/env python3
"""Tests for the Plan and Raids helpers: python3 tools/bis_page/tests/test_planraids.py"""
import os
import re
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import raidcands, swapsim  # noqa: E402
from bispage.steps import bulk, raids_sim, trinkets  # noqa: E402
from bispage.tabs import plan, raids  # noqa: E402


def row(id, slot='waist', idx=7, rank=0, dps=None, owned=False, avail=None):
    return dict(slot=slot, idx=idx, rank=rank, id=id, name=f'Item {id}', dps=dps, se=0.5, unsourced=None, avail=avail, owned=owned)


class SwapSim(unittest.TestCase):
    def test_owned_ids(self):
        worn = [{'id': 1, 'enchant': 5}, {}, {'id': 2}]
        self.assertEqual(swapsim.owned_ids(worn, ['3', 4]), {1, 2, 3, 4})

    def test_padded(self):
        p = swapsim.padded([{'id': 1}])
        self.assertEqual(len(p), 17)
        self.assertEqual(p[0], {'id': 1})
        self.assertEqual(p[16], {})

    def test_group_gain_counts_best_of_each_slot(self):
        ps = [dict(slot='waist', id=1, gain=5), dict(slot='waist', id=2, gain=3),
              dict(slot='finger', id=3, gain=4), dict(slot='finger', id=4, gain=2), dict(slot='finger', id=5, gain=1)]
        # one belt, two rings
        self.assertEqual(swapsim.group_gain(ps), 5 + 4 + 2)

    def test_weaker_index(self):
        rows = [dict(idx=10, dps=1000), dict(idx=11, dps=1010), dict(idx=11, dps=1004), dict(idx=10, dps=None)]
        self.assertEqual(swapsim.weaker_index(rows, [10, 11]), 11)
        self.assertEqual(swapsim.weaker_index([], [10, 11]), 10)

    def test_indexes(self):
        self.assertEqual(swapsim.INDEXES['finger'], [10, 11])
        self.assertEqual(swapsim.INDEXES['trinket'], [12, 13])
        self.assertEqual(swapsim.INDEXES['ranged'], [16])


class BestTrinkets(unittest.TestCase):
    def on(self, pair, worn=(1, 2)):
        items = swapsim.with_trinkets([{}] * 12 + [{'id': w} for w in worn], pair)
        return [items[i].get('id') for i in swapsim.INDEXES['trinket']]

    def test_pair_replaces_the_worn_trinkets(self):
        self.assertEqual(self.on([3, 4]), [3, 4])
        self.assertEqual(self.on([3, 2]), [3, 2])  # a worn one keeps its slot
        self.assertEqual(self.on([1, 3]), [1, 3])
        self.assertEqual(self.on([2, 1]), [1, 2])

    def test_a_slot_the_pair_does_not_fill_keeps_its_trinket(self):
        self.assertEqual(self.on([3]), [3, 2])
        self.assertEqual(self.on([]), [1, 2])

    def test_only_owned_ranked_trinkets_count(self):
        lst = {'slots': {'trinket': [{'id': 5}, {'id': 6}, {'id': 7, 'avail': 'out'}, {'id': 8}]}}
        self.assertEqual(trinkets.owned_ranked(lst, {8, 7, 5, 99}), [5, 8])


class Bulk(unittest.TestCase):
    LIST = {'slots': {'waist': [{'id': 10, 'name': 'A', 'enchant': 7}, {'id': 11, 'name': 'B'}, {'id': 12, 'name': 'C'}],
                      'finger': [{'id': 20, 'name': 'R', 'suffix': 99}]}}

    def test_swaps(self):
        worn = [{}] * 7 + [{'id': 11, 'enchant': 3}] + [{}] * 9
        jobs = bulk.swaps(self.LIST, worn, own={12}, max_rank=1)
        names = [n for n, _, _ in jobs]
        # B is worn, C is past the rank limit but owned, the ring goes in both ring slots
        self.assertEqual(names, ['waist_7_0_10', 'waist_7_2_12', 'finger_10_0_20', 'finger_11_0_20'])
        items = dict((n, c) for n, c, _ in jobs)
        self.assertEqual(items['waist_7_0_10'][7], {'id': 10, 'enchant': 3})  # the worn enchant wins
        self.assertEqual(items['finger_10_0_20'][10], {'id': 20, 'randomSuffix': 99})
        self.assertTrue(jobs[1][2]['owned'])


class RaidsSim(unittest.TestCase):
    def test_from_bulk_keeps_best_row(self):
        rows = [row(1, idx=12, dps=1000), row(1, idx=13, dps=1003), row(2, dps=None)]
        self.assertEqual(raids_sim.from_bulk(rows), {1: [1003, 0.5, 13]})

    def test_slot_indexes(self):
        rows = [row(1, slot='finger', idx=11, dps=1010), row(2, slot='finger', idx=10, dps=1000)]
        self.assertEqual(raids_sim.slot_indexes('finger', rows), [11])
        self.assertEqual(raids_sim.slot_indexes('trinket', rows), [12, 13])
        self.assertEqual(raids_sim.slot_indexes('head', rows), [0])


class Plan(unittest.TestCase):
    def entry(self, ids):
        return {i: ('waist', n, {'id': i, 'name': f'Item {i}', 'loss': n}) for n, i in enumerate(ids, 1)}

    def test_gain_pieces_min_gain_and_best_row(self):
        e = self.entry([1, 2, 3])
        rows = [row(1, dps=1010), row(1, dps=1012, idx=6), row(2, dps=1000.3), row(3, dps=None)]
        ps = plan.gain_pieces(rows, 1000, 0.5, e)
        self.assertEqual(list(ps), [1])
        self.assertAlmostEqual(ps[1]['gain'], 12)
        self.assertEqual(ps[1]['idx'], 6)
        self.assertEqual(ps[1]['rank'], 1)

    def test_add_situational(self):
        e = self.entry([1, 2, 3])
        e[3][2]['avail'] = 'out'
        rows = [row(2, dps=990), row(2, dps=995)]
        ps = plan.add_situational({}, rows, 1000, {2: [('vs Undead', 3.0)], 3: [('vs Undead', 1.0)]}, e)
        self.assertEqual(list(ps), [2])
        self.assertTrue(ps[2]['sit_only'])
        self.assertEqual(ps[2]['gain'], 0.0)
        self.assertEqual(ps[2]['gen'], -5)

    def test_texts(self):
        p = {'rank': 3, 'e': {'loss': 4.9}}
        self.assertEqual(plan.rank_text(p), '#3 · 4.9 DPS behind')
        self.assertEqual(plan.rank_text({'rank': 2, 'e': {'loss': 0.04}}), '#2')
        self.assertIsNone(plan.rank_text({'rank': 1, 'e': {'loss': 0, 'bis': True}}))
        self.assertEqual(plan.chance_text({'chance': 0.4}), '0.4% drop')
        self.assertEqual(plan.chance_text({'chance': 12.6}), '13% drop')
        self.assertIsNone(plan.chance_text({'chance': 0}))
        self.assertEqual(plan.price_text({'kind': 'ah', 'gold': 12.4}), '~12g')
        self.assertEqual(plan.price_text({'kind': 'reals', 'cost': 30}), '30 Reals')
        self.assertEqual(plan.signed(-1.25), '−1.2')


class Raids(unittest.TestCase):
    def test_with_state_and_order(self):
        sim = {'1': [1010, 0.5, 3], '2': 'worn', '3': None, '4': [1000.2, 0.5, 3]}
        cs = [raids.with_state(dict(id=i, name=f'I{i}', insim=i != 5), sim, 1000) for i in (1, 2, 3, 4, 5)]
        self.assertEqual([c['state'] for c in cs], ['sim', 'worn', 'nosim', 'sim', 'nosim'])
        got = [c['id'] for c in sorted(cs, key=lambda c: raids.order(c, 0.5))]
        self.assertEqual(got, [1, 2, 4, 3, 5])


class RaidCands(unittest.TestCase):
    U = {'class_id': 7, 'class': 'shaman', 'armor': [1, 2, 3], 'weapon_types': [1, 4], 'weapon_names': ['axe', 'mace'],
         'off_hand': False, 'ranged_types': [7], 'ranged_names': ['totem']}

    def test_usable_db(self):
        db = {1: {'type': 5, 'armorType': 4}, 2: {'type': 5, 'armorType': 3}, 3: {'type': 13, 'weaponType': 9},
              4: {'type': 13, 'weaponType': 1, 'handType': 3}, 5: {'type': 2, 'factionRestriction': 2},
              6: {'type': 11, 'classAllowlist': [1]}, 7: {'type': 14, 'rangedWeaponType': 7}}
        got = {i: raidcands.usable(i, db, {}, self.U, 'Horde') for i in db}
        self.assertEqual(got[1], (None, 'plate'))
        self.assertEqual(got[2], ('chest', None))
        self.assertEqual(got[3], (None, 'weapon type'))
        self.assertEqual(got[4], (None, 'off hand only'))
        self.assertEqual(got[5], (None, 'Alliance'))
        self.assertEqual(got[6], (None, 'class'))
        self.assertEqual(got[7], ('ranged', None))

    def test_usable_raidloot(self):
        rl = {'1': {'slot': 'two-hand', 'type': 'mace'}, '2': {'slot': 'legs', 'type': 'plate'},
              '3': {'slot': 'relic', 'type': 'idol'}, '4': {'slot': 'token'}}
        got = {i: raidcands.usable(i, {}, rl, self.U, 'Horde') for i in (1, 2, 3, 4)}
        self.assertEqual(got, {1: ('mainhand', None), 2: (None, 'plate'), 3: (None, 'ranged'), 4: (None, 'slot token')})

    def test_raid_names(self):
        raids_ = [{'key': 'BarrowDeeps', 'name': 'The Barrow Deeps'}, {'key': 'OnyxiasLair', 'name': "Onyxia's Lair"},
                  {'key': '?', 'name': 'Raid unknown'}]
        self.assertEqual(raidcands.raid_aliases(raids_), {'The Barrow Deeps': 'BarrowDeeps', 'Barrow Deeps': 'BarrowDeeps',
                                                          "Onyxia's Lair": 'OnyxiasLair'})
        r = re.compile(raidcands.raid_note_re(raids_))
        self.assertEqual(r.match('Barrow Deeps, Umbrinoth (x)').group(1), 'Barrow Deeps')
        self.assertEqual(r.match('The Barrow Deeps').group(1), 'The Barrow Deeps')
        self.assertIsNone(r.match('Raid unknown'))


if __name__ == '__main__':
    unittest.main()
