#!/usr/bin/env python3
"""Tests for bis_source.py: python3 tools/rotopt/test_bis_source.py"""
import os
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import bis_source  # noqa: E402

KNOWN = set(bis_source.ZONES)


def split(note, sources=None, avail=None):
    e = {'id': 1, 'note': note}
    if avail:
        e['avail'] = avail
    row = {'sources': sources} if sources is not None else None
    return bis_source.split(e, row, KNOWN)


class Split(unittest.TestCase):
    def test_raid_boss_drop(self):
        got = split('Barrow Deeps, Ravus and Darlissa (wowtbc.gg) · revealed 2026-12-15, stats from the client (build 71427)')
        self.assertEqual(got, ('Barrow Deeps - Ravus and Darlissa', '', 'revealed 2026-12-15 · stats from client build 71427'))

    def test_site_stats_go(self):
        got = split('Hyjal Summit, Nythus the Dreambound (AllTheThings) · revealed by 2026-12-10, stats from foreverchanges.pro')
        self.assertEqual(got, ('Hyjal Summit - Nythus the Dreambound', '', 'revealed by 2026-12-10'))

    def test_boss_not_known(self):
        got = split('The Barrow Deeps, boss not known yet (foreverchanges.pro) · revealed 2026-12-16, stats from the client (build 71427)')
        self.assertEqual(got[0], 'Barrow Deeps')

    def test_pool_source_when_no_note(self):
        got = split('', [{'kind': 'raid', 'where': 'Barrow Deeps, Boss not known yet'}])
        self.assertEqual(got, ('Barrow Deeps', '', ''))
        got = split('', [{'kind': 'dungeon', 'where': 'Scholomance, Darkmaster Gandling'}])
        self.assertEqual(got[0], 'Scholomance - Darkmaster Gandling')

    def test_unknown_raid_loot(self):
        got = split('Forever raid loot by its item ID (among Hyjal, Barrow and Onyxia loot), source not known yet: no boss, '
                    'trash, quest, craft or vendor on foreverchanges.pro, Wowhead Forever or the client (2026-12-11) · '
                    "stats from Wowhead's Forever listing (2026-12-10)", avail='doubtful')
        self.assertEqual(got, ('Raid loot', 'source unknown', ''))

    def test_caveats_stay_short(self):
        self.assertEqual(split('Defilers Exalted · Rutherford Twing · Arathi Basin in Forever unconfirmed'),
                         ('Defilers Exalted', 'AB unconfirmed', 'Rutherford Twing'))
        self.assertEqual(split('Pix Xizzix · 125 Reals · unique with ACA'), ('Pix Xizzix', '125 Reals · unique with ACA', ''))
        self.assertEqual(split('Leatherworking 300 · pattern on AH ~33g · Sewing Machine on AH ~14g'),
                         ('Leatherworking 300', 'pattern ~33g · Sewing Machine ~14g', ''))
        self.assertEqual(split('Lord Valthalak · Dungeon Set 2 chain (patch 1.10), summon unconfirmed in Forever · '
                               'the Forever class sets from the same chain are in (standards 42)'),
                         ('Lord Valthalak', 'summon unconfirmed', 'Dungeon Set 2 chain (patch 1.10)'))

    def test_tier_token(self):
        got = split('Hyjal Summit tier set (item level 65, set 2111) · token: Onyxia\'s Lair, Onyxia (Corrupted Helm token)')
        self.assertEqual(got[:2], ("Onyxia's Lair - Onyxia", 'token'))
        got = split('Hyjal Summit tier set (item level 65, set 2110) · token for this slot not known yet · Tier 1 chest, '
                    'gloves and legs: no confirmed Phase 1 source (tokens 279024-26), in at phase 1 by the user ruling of '
                    '2026-12-10 (Phase 1 BiS premise). Switch: t1Unsourced')
        self.assertEqual(got, ('Hyjal Summit tier set', 'token source unknown', ''))

    def test_boss_then_zone(self):
        self.assertEqual(split('The Beast · Blackrock Spire')[0], 'Blackrock Spire - The Beast')
        self.assertEqual(split('Drop: Pyroguard Emberseer, Upper Blackrock Spire')[0], 'Upper Blackrock Spire - Pyroguard Emberseer')
        self.assertEqual(split('General Drakkisath (Upper Blackrock Spire)')[0], 'Upper Blackrock Spire - General Drakkisath')

    def test_bookkeeping_goes(self):
        got = split('Skipped for now (user, 2026-11-12) · Warsong Gulch Exalted')
        self.assertEqual(got, ('Warsong Gulch Exalted', '', ''))
        got = split('price restored 2026-11-24 (warlock step 4): the Enhancement price pass of 5e556ff1e dropped it',
                    [{'kind': 'quest', 'where': 'For All To See'}])
        self.assertEqual(got, ('Quest: For All To See', '', ''))

    def test_no_site_names_anywhere(self):
        for note in ['Hyjal Summit, Council of Thorns (foreverchanges.pro, Wowhead Forever\'s Elder Sendariel)',
                     'Barrow Deeps, Khalith the Dreadspinner (wowtbc.gg, Wowhead Forever), AllTheThings says Well of Sorrow',
                     'The Barrow Deeps, Umbrinoth (wowtbc.gg only, 2026-12-17), not confirmed elsewhere yet',
                     'item_pool.json says world drop · unsure, its siblings are Pix Xizzix Reals belts']:
            for field in split(note):
                self.assertIsNone(bis_source.SITE.search(field), (note, field))
        self.assertEqual(split('The Barrow Deeps, Umbrinoth (wowtbc.gg only, 2026-12-17), not confirmed elsewhere yet')[:2],
                         ('Barrow Deeps - Umbrinoth', 'unconfirmed'))


if __name__ == '__main__':
    unittest.main()
