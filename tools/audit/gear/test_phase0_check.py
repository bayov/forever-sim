#!/usr/bin/env python3
"""Tests for phase0_check.py: python3 tools/audit/gear/test_phase0_check.py"""
import contextlib
import io
import json
import os
import sys
import tarfile
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import phase0_check  # noqa: E402


def write(path, data):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, 'w') as f:
        json.dump(data, f)


class Noise(unittest.TestCase):
    def test_dps_row(self):
        self.assertEqual(phase0_check.noise_of({'dir': 'x'}, 1.0), 1.0)

    def test_bench_row(self):
        # 0.1% of the scoreRef per 1.0 of noise
        self.assertAlmostEqual(phase0_check.noise_of({'bench': 'tank', 'scoreRef': 3000}, 1.0), 15.0)
        self.assertAlmostEqual(phase0_check.noise_of({'bench': 'heal', 'scoreRef': 130}, 2.0), 3.9)


def pool_file(items, excluded=()):
    """An item pool of rows {id: phase}, and the excluded ids."""
    return {'items': [{'id': i, 'name': f'Item {i}', 'phase': p, 'phaseWhy': 'raid' if p else 'open'} for i, p in items.items()],
            'excluded': [{'id': i, 'name': f'Item {i}', 'reason': 'not in Forever'} for i in excluded]}


class Run(unittest.TestCase):
    """A DPS and a tank spec, each picking one head item, checked against the item pool."""

    def run_check(self, picks, items, excluded=(), above=None, phase=None, tank_list=True):
        with tempfile.TemporaryDirectory() as d:
            specs = {'enh': {'dir': 'enh'},
                     'tank_a': {'dir': 'tank', 'bench': 'tank', 'scoreRef': 3000, 'reqFile': 'req/tank_a.json'}}
            write(f'{d}/tools/rotopt/phase0_specs.json', {'specs': specs})
            write(f'{d}/tools/rotopt/phase0_content.json', {str(i): {'name': f'Item {i}'} for i in list(items) + list(excluded)})
            write(f'{d}/tools/rotopt/item_pool.json', pool_file(items, excluded))
            write(f'{d}/tools/rotopt/phase0_enchants.json', {})
            for spec, iid in picks.items():
                if spec == 'tank_a' and not tank_list:
                    continue
                dr = specs[spec]['dir']
                rows = [{'id': iid, 'name': f'Item {iid}', 'loss': 0, 'bis': True}]
                if above:
                    rows.insert(0, {'id': above, 'name': f'Item {above}', 'loss': -5})
                write(f'{d}/ui/{dr}/bis/level60_phase{phase or 0}_{spec}.bis.json', {'slots': {'head': rows}})
                write(f'{d}/ui/{dr}/gear_sets/level60_phase{phase or 0}_{spec}.gear.json', {'items': [{'id': iid}]})
            write(f'{d}/req/tank_a.json', {'raid': {'parties': [{'players': [{'equipment': {'items': [{'id': picks['tank_a']}]}}]}]}})
            cwd, argv = os.getcwd(), sys.argv
            out = io.StringIO()
            try:
                os.chdir(d)
                sys.argv = ['phase0_check.py'] + (['--phase', str(phase)] if phase is not None else [])
                with contextlib.redirect_stdout(out):
                    phase0_check.main()
            finally:
                os.chdir(cwd)
                sys.argv = argv
            return [l for l in out.getvalue().splitlines() if l.startswith('!')]

    def test_phase_0_picks(self):
        self.assertEqual(self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 0}), [])

    def test_later_phase_pick(self):
        found = self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 1})
        self.assertEqual(found, ['! enh head: Item 2 (2) is phase 1 (raid), the lists are phase 0'])

    def test_phase_1_lists(self):
        self.assertEqual(self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 1}, phase=1), [])

    def test_excluded_pick(self):
        found = self.run_check({'enh': 2, 'tank_a': 1}, {1: 0}, excluded=[2])
        self.assertEqual(found, ['! enh head: Item 2 (2) is excluded from the pool: not in Forever'])

    def test_no_budget_exemption(self):
        # An item of the phase above the pick is a finding whatever it costs (no gold line, no infeasible, 2026-12-06)
        found = self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 0, 3: 0}, above=3)
        self.assertEqual(found, ['! enh head: open Item 3 (3) sits 5.00 above the pick'])

    def test_later_phase_above_the_pick(self):
        # A later phase's item may sit above the pick on a list made before it went
        self.assertEqual(self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 0, 3: 1}, above=3), [])

    def test_missing_bench_list(self):
        found = self.run_check({'enh': 2, 'tank_a': 1}, {1: 0, 2: 0}, tank_list=False)
        self.assertEqual(found, ['! tank_a: no list at ui/tank/bis/level60_phase0_tank_a.bis.json'])


HEADER = '| Healer | HPS | Carry | Death floor |\n|---|---|---|---|\n'


def pack(path, tables):
    """A Healing pack of healbench tables {file name: {stem: carry}}."""
    with tempfile.TemporaryDirectory() as d:
        for name, rows in tables.items():
            with open(f'{d}/{name}', 'w') as f:
                f.write('Boss, role ...\n\n' + HEADER + ''.join(f'| {s} | 700 | {c:.3f} | 0.0% tank, 0.0% other |\n' for s, c in rows.items()))
        with tarfile.open(path, 'w:gz') as tf:
            for name in tables:
                tf.add(f'{d}/{name}', arcname=name)


class HealBench(unittest.TestCase):
    """A healer list's score against the Healing pack's carries (the Holy priest list sat 1.4% over, 2026-11-27)."""

    ROW = {'dir': 'heal', 'bench': 'heal', 'scoreRef': 130, 'healRoles': 'tank,raid',
           'reqFile': 'tools/healbench/req/holy.json', 'raidReqFile': 'tools/healbench/req/holy_raid.json'}
    TABLES = {'tank_onyxia.txt': {'holy': 1.2, 'other': 2.0}, 'tank_ragnaros.txt': {'holy': 0.6},
              'raid_onyxia.txt': {'holy_raid': 1.0}, 'raid_ragnaros.txt': {'holy_raid': 1.4}}

    def test_score(self):
        with tempfile.TemporaryDirectory() as d:
            pack(f'{d}/heal.tgz', self.TABLES)
            tables = phase0_check.heal_tables(f'{d}/heal.tgz')
        self.assertEqual(tables[('tank', 'onyxia')], {'holy': 1.2, 'other': 2.0})
        # tank mean 0.9, raid mean 1.2: 105
        self.assertAlmostEqual(phase0_check.heal_bench_score(self.ROW, tables), 105.0)
        self.assertIsNone(phase0_check.heal_bench_score(dict(self.ROW, reqFile='x/none.json'), tables))

    def run_check(self, list_score):
        with tempfile.TemporaryDirectory() as d:
            write(f'{d}/tools/rotopt/phase0_specs.json', {'specs': {'holy': self.ROW}})
            write(f'{d}/tools/rotopt/phase0_content.json', {'1': {'name': 'Pick'}})
            write(f'{d}/tools/rotopt/item_pool.json', pool_file({1: 0}))
            write(f'{d}/tools/rotopt/phase0_enchants.json', {})
            write(f'{d}/ui/heal/bis/level60_phase0_holy.bis.json',
                  {'dps': list_score, 'slots': {'head': [{'id': 1, 'name': 'x', 'loss': 0, 'bis': True}]}})
            write(f'{d}/ui/heal/gear_sets/level60_phase0_holy.gear.json', {'items': [{'id': 1}]})
            os.makedirs(f'{d}/tools/dps_report/raw/bench')
            pack(f'{d}/tools/dps_report/raw/bench/heal.tgz', self.TABLES)
            cwd = os.getcwd()
            out = io.StringIO()
            try:
                os.chdir(d)
                with contextlib.redirect_stdout(out):
                    self._main()
            finally:
                os.chdir(cwd)
            return [l for l in out.getvalue().splitlines() if l.startswith('!')]

    def _main(self):
        argv = sys.argv
        try:
            sys.argv = ['phase0_check.py']
            phase0_check.main()
        finally:
            sys.argv = argv

    def test_within(self):
        # 0.9% over the bench's 105
        self.assertEqual(self.run_check(105.95), [])

    def test_over(self):
        found = self.run_check(106.5)
        self.assertEqual(len(found), 1)
        self.assertIn("holy: list score 106.5 is +1.4% off the Healing bench's 105.00", found[0])


if __name__ == '__main__':
    unittest.main()
