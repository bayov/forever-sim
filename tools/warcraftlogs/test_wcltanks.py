"""wcltanks.py on synthetic data: the sim's own white swings count glances as hits, measure counts the tank's own
swings while tanking, and the sheet's per-swing model (the boss's table, the tank's Agility and block at a swing).

    python3 -m unittest tools/warcraftlogs/test_wcltanks.py
"""
import json, os, sys, tempfile, unittest

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import wcl  # noqa: E402
import wclcli  # noqa: E402
import wcltanks as wt  # noqa: E402
from wclcli import WHITE  # noqa: E402


def sim_dump(own):
    """A tankbench -dump result: the boss swung 100 times at the tank; the tank's own melee is own."""
    boss_melee = {'id': {'otherId': 'OtherActionAttack'},
                  'targets': [{'unitIndex': 0, 'misses': 10, 'dodges': 20, 'parries': 10, 'blocks': 10, 'crits': 2,
                               'crushes': 15, 'hits': 33, 'damage': 100000}]}
    player = {'unitIndex': 0, 'actions': [{'id': {'otherId': 'OtherActionAttack'}, 'targets': [dict(own, damage=1)]}],
              'auras': [], 'tankSheet': {'bossParry': 0.1}}
    return {'raidMetrics': {'parties': [{'players': [player]}]},
            'encounterMetrics': {'targets': [{'actions': [boss_melee], 'auras': []}]},
            'avgIterationDuration': 100, 'iterationsDone': 1}


class TestSimGlances(unittest.TestCase):
    def test_glances_are_hits(self):
        own = {'casts': 100, 'misses': 2, 'dodges': 1, 'parries': 10, 'crits': 20, 'hits': 27, 'glances': 40}
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, 'warrior_protection_gharalis.json')
            json.dump(sim_dump(own), open(path, 'w'))
            enc = {'gharalis': {'encounter': {'targets': [{'swingSpeed': 2.0}], 'duration': 100}}}
            rec = wt.sim_record(path, {}, enc, {})
        mine = rec['own_white']
        self.assertEqual(sum(mine.values()), 100)
        self.assertEqual(mine['hit'], 67)
        # Crits are a share of every swing, glances in the denominator, as the logs' are.
        self.assertAlmostEqual(wt.share(mine, 'crit'), 0.20)


class TestMeasureOwnWhiteTanking(unittest.TestCase):
    def test_tanking_swings(self):
        tank, boss, start = 5, 100, 1000
        # The boss swings at the tank every 2 s from 0 to 60 s, so its stretch is 0-60 s.
        boss_evs = [{'type': 'damage', 'sourceID': boss, 'targetID': tank, 'abilityGameID': WHITE, 'hitType': 1,
                     'timestamp': start + 2000 * i, 'amount': 100, 'unmitigatedAmount': 200} for i in range(31)]
        # The tank swings at the boss every 2 s over 0-120 s: parried twice while tanking, once after.
        own = []
        for i in range(61):
            t = start + 2000 * i + 1000
            hit = 8 if i in (3, 10, 50) else (6 if i % 2 else 1)
            own.append({'type': 'damage', 'sourceID': tank, 'targetID': boss, 'abilityGameID': WHITE,
                        'hitType': hit, 'timestamp': t, 'amount': 50})
        fight = {'boss': boss_evs, 'names': {}, 'schools': {}, 'start': start, 'seconds': 122, 'encounter': 3345,
                 'date': 0, 'name': 'Gharalis', 'actors': {tank: {'name': 'T', 'subType': 'Warrior'}}}
        saved = (wclcli.tank_fight, wcl.report_meta, wcl.events)
        wclcli.tank_fight = lambda code, fid: fight
        wcl.report_meta = lambda code: {}
        wcl.events = lambda code, fid, data_type='All', source_id=None, target_id=None, **kw: \
            own if source_id == tank else []
        try:
            rec = wt.measure_kill('x', 1)[0]
        finally:
            wclcli.tank_fight, wcl.report_meta, wcl.events = saved
        self.assertEqual(sum(rec['own_white'].values()), 61)
        self.assertEqual(rec['own_white']['parry'], 3)
        tanking = rec['own_white_tanking']
        self.assertEqual(tanking['parry'], 2)
        # Its stretch runs a little past the boss's last swing (wclcli.tanking_windows): 30 or 31 swings, the
        # same ones own_white_per_min_tanking counts.
        self.assertIn(sum(tanking.values()), (30, 31))
        self.assertAlmostEqual(sum(tanking.values()), rec['own_white_per_min_tanking'] * rec['tanking_secs'] / 60)


class TestSheetModel(unittest.TestCase):
    sheet = {'miss': 0.08, 'dodge': 0.15, 'parry': 0.10, 'block': 0.12, 'crit': 0.03, 'crush': 0.15,
             'defense': 360}

    def test_table_fills_in_order(self):
        t = wt.swing_table(self.sheet, 'Warrior', block_add=0.75)
        self.assertAlmostEqual(t['block'], 1 - 0.08 - 0.15 - 0.10)
        self.assertEqual((t['crit'], t['crush'], t['hit']), (0, 0, 0))
        t = wt.swing_table(self.sheet, 'Warrior')
        self.assertAlmostEqual(t['crit'], 0.05 + 0.0004 * (315 - 360))
        self.assertAlmostEqual(sum(t.values()), 1)
        self.assertAlmostEqual(wt.swing_table(self.sheet, 'Warrior', crit_rule='forever')['crit'], 0)
        self.assertAlmostEqual(wt.swing_table(self.sheet, 'Warrior', hit_debuff=0.5)['miss'], 0.07)
        self.assertAlmostEqual(wt.swing_table(self.sheet, 'Warrior', defense_block=False)['block'], 0.12 - 0.024)
        self.assertAlmostEqual(wt.swing_table(self.sheet, 'Warrior', agi_delta=-20)['dodge'], 0.14)

    def state(self, events, pull=(wt.MONGOOSE,), ci_agility=300 * 1.1, talents=150):
        spans = wt.aura_spans(events, 1, 0, 100000, pull)
        return wt.TankState(spans, 0, ci_agility, talents, 'Warrior')

    def test_agility_follows_the_auras(self):
        evs = [{'type': 'removebuff', 'targetID': 1, 'sourceID': 1, 'abilityGameID': wt.MONGOOSE, 'timestamp': 50000}]
        # 300 before Kings = 150 talents + 16 Wild + 25 Mongoose + 77 Grace of Air (+ 32 unexplained, under 77/2).
        s = self.state(evs, ci_agility=(150 + 16 + 25 + 77 + 32) * 1.1)
        self.assertTrue(s.goa0)
        self.assertAlmostEqual(s.agility(0), (150 + 16 + 25 + 77 + 32) * 1.1)
        self.assertAlmostEqual(s.agility(60000), (150 + 16 + 77 + 32) * 1.1)
        self.assertAlmostEqual(s.agility(60000, 'without'), (150 + 16 + 32) * 1.1)
        self.assertAlmostEqual(s.agility(60000, 'with'), s.agility(60000))
        self.assertTrue(s.up('Mongoose', 10000))
        self.assertFalse(s.up('Mongoose', 60000))
        s = self.state(evs, ci_agility=(150 + 16 + 25 + 10) * 1.1)
        self.assertFalse(s.goa0)
        self.assertAlmostEqual(s.agility(0, 'with') - s.agility(0), 77 * 1.1)

    def test_block_auras(self):
        evs = [{'type': 'applybuff', 'targetID': 1, 'sourceID': 1, 'abilityGameID': 2565, 'timestamp': 1000},
               {'type': 'removebuffstack', 'targetID': 1, 'sourceID': 1, 'abilityGameID': 2565, 'timestamp': 2000},
               {'type': 'removebuff', 'targetID': 1, 'sourceID': 1, 'abilityGameID': 2565, 'timestamp': 3000}]
        s = self.state(evs)
        self.assertEqual(s.block_add(500), 0)
        self.assertAlmostEqual(s.block_add(2500), 0.75)
        self.assertAlmostEqual(s.block_add(3000), 0.75)  # the swing that spends the last charge
        self.assertEqual(s.block_add(3001), 0)
        self.assertTrue(s.up('Shield Block', 1500))

    def test_held_at_pull_is_the_snapshot(self):
        # Every buff held at its pull state gives what the sheet at the combatantinfo's Agility gives.
        s = self.state([], ci_agility=280)
        final = 320
        held = wt.swing_table(self.sheet, 'Warrior', s.agility(0) - final, s.block_add(0))
        snap = wt.swing_table(self.sheet, 'Warrior', 280 - final)
        self.assertEqual(held, snap)

    def test_refresh_after_remove(self):
        # A copy removed, then refreshed with no apply (a lost event): up from the refresh, not from the pull.
        evs = [{'type': 'applybuff', 'targetID': 1, 'sourceID': 2, 'abilityGameID': 7, 'timestamp': 1000},
               {'type': 'removebuff', 'targetID': 1, 'sourceID': 2, 'abilityGameID': 7, 'timestamp': 2000},
               {'type': 'refreshbuff', 'targetID': 1, 'sourceID': 2, 'abilityGameID': 7, 'timestamp': 5000}]
        self.assertEqual(wt.aura_spans(evs, 1, 0, 10000)[7], [[1000, 2000], [5000, 10000]])

    def test_redoubt_rank(self):
        self.assertEqual(wt.redoubt_rank('-05302102313501531-50233000201'), 5)
        self.assertEqual(wt.redoubt_rank(None), 0)


if __name__ == '__main__':
    unittest.main()
