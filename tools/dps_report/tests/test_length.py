"""Tests for the main fight length (dashpaths.py MAIN_SECS): every request has it, and one report never mixes two.

Run: python3 -m unittest discover -s tools/dps_report/tests
No sims run.
"""
import glob, json, os, sys, tempfile, unittest
from unittest import mock

TOOLS = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
os.environ.setdefault('DASH_DIR', tempfile.mkdtemp(prefix='dps_report_test_'))
sys.path.insert(0, TOOLS)
import asm_data  # noqa: E402
import parallel  # noqa: E402
import rawstore  # noqa: E402
from dashpaths import MAIN_SECS  # noqa: E402


def out(bid, secs):
    return {'id': bid, 'setup': {'encounter': {'duration': secs}}}


class RequestTest(unittest.TestCase):
    def test_every_request_has_the_main_length(self):
        reqs = [p for p in glob.glob(os.path.join(TOOLS, 'req', '*.json')) if not p.endswith('.meta.json')]
        self.assertTrue(reqs)
        for p in reqs:
            with open(p) as fh:
                self.assertEqual(json.load(fh)['encounter']['duration'], MAIN_SECS, os.path.basename(p))


class MixedLengthTest(unittest.TestCase):
    def test_main_secs_is_the_length_of_the_outs(self):
        # a report simmed before MAIN_SECS changed still rebuilds at its own length
        self.assertEqual(rawstore.main_secs([out('a', 180), out('b', 180)]), 180)
        self.assertEqual(rawstore.main_secs([]), MAIN_SECS)

    def test_main_secs_stops_on_two_lengths(self):
        with self.assertRaises(SystemExit):
            rawstore.main_secs([out('a', 180), out('b', MAIN_SECS)])

    def test_a_run_of_some_builds_stops_when_the_others_have_another_length(self):
        with tempfile.TemporaryDirectory() as d:
            os.makedirs(os.path.join(d, 'out'))
            for bid in ('a', 'b'):
                with open(os.path.join(d, 'out', bid + '.json'), 'w') as fh:
                    json.dump(out(bid, 180), fh)
            with mock.patch.object(rawstore, 'D', d), mock.patch.object(rawstore, 'all_ids', lambda: ['a', 'b']):
                rawstore.check_lengths(['a', 'b'])
                with self.assertRaises(SystemExit):
                    rawstore.check_lengths(['a'])

    def test_a_parallel_plan_of_some_builds_stops_too(self):
        with tempfile.TemporaryDirectory() as d:
            os.makedirs(os.path.join(d, 'ui', 'dps_report', 'data'))
            with open(os.path.join(d, 'ui', 'dps_report', 'data', 'builds.json'), 'w') as fh:
                json.dump([{'id': 'a', 'fightSecs': 180}, {'id': 'b', 'fightSecs': 180}], fh)
            with mock.patch.object(parallel, 'ROOT', d), mock.patch.object(parallel, 'req_ids', lambda: ['a', 'b']):
                parallel.check_partial(['a', 'b'])
                with self.assertRaises(SystemExit):
                    parallel.check_partial(['a'])


class AssumptionLengthTest(unittest.TestCase):
    def test_load_picks_the_better_rotation_at_the_length_asked_for(self):
        with tempfile.NamedTemporaryFile('w', suffix='.jsonl') as fh:
            for rot, secs, dps in (('x', 170, 10), ('y', 170, 20), ('x', 180, 40), ('y', 180, 30)):
                fh.write(json.dumps({'build': 'b', 'combo': '', 'rot': rot, 'secs': secs, 'dps': dps, 'se': 1, 'kind': 'base'}) + '\n')
            fh.flush()
            with mock.patch.object(asm_data, 'RES', fh.name):
                self.assertEqual(asm_data.load(170)[('b', '')][1], 'y')
                self.assertEqual(asm_data.load(180)[('b', '')][1], 'x')


if __name__ == '__main__':
    unittest.main()
