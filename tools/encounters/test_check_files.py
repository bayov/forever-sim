"""The Forever boss files deal the logs' unmitigated damage a second, tank and non-tank, within 5% (check_files.py).

    python3 -m unittest tools/encounters/test_check_files.py
"""
import json, os, shutil, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_files  # noqa: E402
import raid_from_logs  # noqa: E402
from from_logs import BOSSES, is_forever, median, pctl  # noqa: E402


class TestFiles(unittest.TestCase):
    def test_damage_matches_logs(self):
        melee = shutil.which('go') is not None
        if not melee:  # said, not passed quietly: the tank side needs tankbench -boss-stats
            print('test_check_files: no go, the tank side is skipped', file=sys.stderr)
        for boss in BOSSES:
            if not is_forever(boss):
                continue
            for side, got, want in check_files.check(boss, 2000, melee):
                if side == 'tank abilities':
                    continue
                with self.subTest(boss=boss, side=side):
                    self.assertLessEqual(abs(got / want - 1), check_files.TOLERANCE,
                                         f'{boss} {side}: {got:.1f} unmitigated a second, the logs {want:.1f}')
        if not melee:
            self.skipTest('no go for tankbench -boss-stats: the tank side was not checked')


class TestRates(unittest.TestCase):
    def test_per_target_matches_the_simulation(self):
        # A DoT that the next cast restarts on a share of the raid, and a hit: the formula raid_from_logs.py solves
        # rates with against the engine's casts simulated.
        for ev in ({'minDamage': 100, 'maxDamage': 100, 'firstAt': 16, 'everySeconds': 40, 'randomTiming': True,
                    'ticks': 29, 'tickSeconds': 2},
                   {'minDamage': 100, 'maxDamage': 100, 'firstAt': 30, 'everySeconds': 25, 'randomTiming': True,
                    'share': 0.3, 'ticks': 6, 'tickSeconds': 1},
                   {'minDamage': 100, 'maxDamage': 100, 'firstAt': 60, 'everySeconds': 50, 'randomTiming': True}):
            want = raid_from_logs.per_target(ev['firstAt'], ev['everySeconds'], 200, ev.get('share', 0),
                                             ev.get('ticks', 0), ev.get('tickSeconds', 0)) * 100 / 200
            got = check_files.simulate([ev], 18, lambda rng: 200, 3000)
            self.assertAlmostEqual(got / want, 1, delta=0.03, msg=str(ev))

    def test_median(self):
        # Kathris's four tank times: the median is the two middle ones' mean, not the upper one.
        xs = [95.369, 62.533, 24.356, 34.675]
        self.assertAlmostEqual(median(xs), 48.604)
        self.assertAlmostEqual(pctl(xs, 10), 24.356 + 0.3 * (34.675 - 24.356))


class TestSchools(unittest.TestCase):
    # Every spell school the four Hyjal files model, as the 1.60.1.71427 client's SpellMisc SchoolMask has it
    # (wago.tools, compared with 71346 on 2026-12-16; only Rotting Spit 1263733 moved, Nature to Shadow). A file
    # whose event says another school, or a spell not listed here, fails until it is checked against the client.
    CLIENT = {
        'gharalis': {1263086: 'Physical', 1263129: 'Physical', 1263733: 'Shadow', 1263738: 'Shadow'},
        # Malady 1270427 and Aura of Fear 1294620, on the raid since the 71619 kills: SchoolMask 32 in 1.60.1.71619.
        'kathris': {1269404: 'Shadow', 1269546: 'Shadow', 1269554: 'Shadow', 1270427: 'Shadow', 1289433: 'Shadow',
                    1289435: 'Shadow', 1294620: 'Shadow'},
        'dusksong': {0: 'Physical', 1272606: 'Physical', 1272758: 'Physical', 1272771: 'Physical',
                     1272941: 'Physical', 1272962: 'Nature', 1272982: 'Physical', 1307008: 'Nature'},
        'anara': {1270650: 'Arcane', 1270651: 'Shadow', 1270830: 'Arcane', 1271008: 'Shadow', 1271047: 'Shadow',
                  1271100: 'Arcane', 1271351: 'Arcane', 1271352: 'Shadow', 1271414: 'Arcane', 1293991: 'Shadow',
                  1294728: 'Arcane', 1294848: 'Arcane', 1294914: 'Shadow', 1294928: 'Shadow'},
    }

    def test_schools_match_the_client(self):
        here = os.path.dirname(os.path.abspath(__file__))
        for boss, schools in self.CLIENT.items():
            with open(os.path.join(here, boss + '.json')) as f:
                events = json.load(f)['encounter']['raidDamage']
            for ev in events:
                with self.subTest(boss=boss, spell=ev['spellId'], who=ev.get('who')):
                    self.assertIn(ev['spellId'], schools)
                    self.assertEqual(ev['school'], 'SpellSchool' + schools[ev['spellId']])

    def test_no_school_overrides_left(self):
        # The override that made Rotting Spit Nature (from its tooltip text) is gone: the logs' school is the client's.
        self.assertFalse(BOSSES['gharalis'].get('schools'))


class TestClient71619(unittest.TestCase):
    # The four files are mined from kills of 2026-12-26 and 27, after client 1.60.1.71619 (live 2026-12-22), which cut
    # these spells' base points (old to new in the client's SpellEffect, the ratio in CUT). Before, the files dealt
    # these (the event's mid roll, or its DoT's, unmitigated), from the kills of 2026-12-12 to 16. The December 15
    # hotfix had already cut Boiling Scream's ticks 20% and Lunar Mark's 10%, so those are after it.
    BEFORE = {
        ('gharalis', 1263129, 'BossTarget', 'hit'): (11689 + 12341) / 2,
        ('gharalis', 1263129, 'BossTarget', 'dot'): (1371 + 1447) / 2,
        ('gharalis', 1263086, 'Tanks', 'tick'): (201 + 249) / 2,
        ('gharalis', 1263086, 'NotTanks', 'tick'): (199 + 251) / 2,
        ('gharalis', 1263086, 'NotTanks', 'hit'): (1224 + 1523) / 2,
        ('kathris', 1289435, 'NotTanks', 'hit'): (1863 + 3749) / 2,
        ('dusksong', 1272941, 'NotTanks', 'hit'): (2046 + 2770) / 2,
        ('dusksong', 1272758, 'NotTanks', 'hit'): 2233,
        ('dusksong', 1272962, 'NotTanks', 'hit'): 2791,
        ('anara', 1270830, 'NotTanks', 'hit'): (3641 + 3807) / 2,
        ('anara', 1271008, 'NotTanks', 'hit'): (3611 + 3896) / 2,
        ('anara', 1271100, 'NotTanks', 'hit'): 1675,
        ('anara', 1271352, 'NotTanks', 'tick'): (1677 + 1762) / 2,
        ('anara', 1294728, 'NotTanks', 'hit'): 3535,
        ('anara', 1271351, 'NotTanks', 'tick'): (685 + 720) / 2,  # its targets were cut (4 to 3), not its ticks
    }
    CUT = {1263129: {'hit': 189 / 315, 'dot': 20 / 40}, 1263086: 4.48 / 6.4, 1289435: 42 / 60, 1272941: 39 / 65,
           1272758: 36 / 60, 1272962: 52.5 / 75, 1270830: 80 / 100, 1271008: 80 / 100, 1271100: 35 / 45,
           1271352: 35 / 50, 1294728: 66.5 / 95, 1271351: 1}

    def test_mined_after_the_patch(self):
        here = os.path.dirname(os.path.abspath(__file__))
        for boss in ('gharalis', 'kathris', 'dusksong', 'anara'):
            with open(os.path.join(here, boss + '.json')) as f:
                d = json.load(f)
            self.assertEqual(d['warcraftLogs']['mined'], 'tools/encounters/logs/forever_hyjal_tank_dec23.json')
            for (b, spell, who, part), before in self.BEFORE.items():
                if b != boss:
                    continue
                evs = [ev for ev in d['encounter']['raidDamage'] if ev['spellId'] == spell and ev.get('who') == who
                       and (part != 'tick' or ev.get('ticks')) and (part != 'hit' or not ev.get('ticks') or
                                                                  ev.get('dotMinDamage'))]
                with self.subTest(boss=boss, spell=spell, who=who, part=part):
                    self.assertEqual(len(evs), 1)
                    ev = evs[0]
                    lo, hi = (ev['dotMinDamage'], ev['dotMaxDamage']) if part == 'dot' else (ev['minDamage'], ev['maxDamage'])
                    cut = self.CUT[spell]
                    cut = cut[part] if isinstance(cut, dict) else cut
                    self.assertAlmostEqual((lo + hi) / 2 / (before * cut), 1, delta=0.05)


if __name__ == '__main__':
    unittest.main()
