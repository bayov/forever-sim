"""The Forever boss files deal the logs' unmitigated damage a second, tank and non-tank, within 5% (check_files.py).

    python3 -m unittest tools/encounters/test_check_files.py
"""
import os, shutil, sys, unittest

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


if __name__ == '__main__':
    unittest.main()
