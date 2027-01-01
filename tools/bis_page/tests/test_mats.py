#!/usr/bin/env python3
"""Tests for the reagent prices on the enchant rows (mats.py): python3 tools/bis_page/tests/test_mats.py"""
import os
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))
from bispage import ahprice, mats  # noqa: E402

DATA = '''  recipes = {
      [100] = { 320, 360, 1, 2, 1, 0, 1, { 1, 4, 2, 10 }, "Enchant Chest - Test", { 377 }, 2495 },
      [200] = { 1, 2, 1, 2, 1, 0, 1, { 1, 1, 3, 2 }, "Enchant Weapon - Test", { 377 }, 2495 },
  }
  teach = {
    [16253] = { 100, 300, 30000, "Formula: Enchant Chest - Test" },
'''
NAMES = {1: 'Big Shard', 2: 'Dust', 3: 'Rare Blood'}


class MatsTest(unittest.TestCase):
    def setUp(self):
        p = ahprice.Prices([])
        p.best = {(1, None): (20000, 1), (2, None): (5000, 1)}
        self.m = mats.Mats(mats.read_reagents(DATA), p, NAMES.get)

    def test_reads_recipes_only(self):
        self.assertEqual(self.m.reagents, {100: [(1, 4), (2, 10)], 200: [(1, 1), (3, 2)]})

    def test_row_shows_the_reagents_not_the_recipe(self):
        self.assertEqual(self.m.row_note(100, 'Formula on AH ~406g'), 'Reagents ~13g')
        self.assertEqual(self.m.row_note(100, ''), 'Reagents ~13g')

    def test_a_reagent_without_a_scan_is_named(self):
        self.assertEqual(self.m.row_note(200, ''), 'Reagents ~2g + 2 Rare Blood')

    def test_keeps_what_is_not_made_from_reagents(self):
        self.assertEqual(self.m.row_note(300, 'Libram ~18g'), 'Libram ~18g')

    def test_keeps_no_known_source(self):
        self.assertEqual(self.m.row_note(100, 'No known source'), 'Reagents ~13g · No known source')

    def test_tooltip(self):
        self.assertEqual(self.m.lines(200), ['1 Big Shard · ~2g', '2 Rare Blood'])
        self.assertEqual(self.m.tip_note(100, 'Formula on AH ~406g · ~25g mats'), 'Formula on AH ~406g')


if __name__ == '__main__':
    unittest.main()
