"""Every request plays the APL file its meta names, with the meta's talents (req_apl.py), so a re-tuned rotation
reaches the report, and talents that a preset of its class has. After a class's presets script writes its APLs, `req_apl.py sync` copies them in.

Run: python3 -m unittest discover -s tools/dps_report/tests
No sims run.
"""
import os, sys, unittest

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
import req_apl  # noqa: E402


class ReqApl(unittest.TestCase):
    def test_requests_play_their_apl(self):
        self.assertEqual(req_apl.check(), [], 'run tools/dps_report/req_apl.py sync <id> (or the class presets script)')


if __name__ == '__main__':
    unittest.main()
