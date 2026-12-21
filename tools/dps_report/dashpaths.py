"""dashpaths.py: where the dashboard pipeline reads and writes. Every script imports these.

DASH_DIR   base directory: req/ (inputs), forever_tt_cache/, and the outputs out/, rv/, abl/, weights/,
           names/, icons/, data/. Default: this directory (tools/dps_report).
DASH_BIN   directory holding the binaries and their STAMP.json, built by build_bins.py: wowsimcli,
           dashstats, tankbench, healbench. Default: $DASH_DIR/bin.
DASH_TREE  the merged local tree every sim runs in (cwd for the binaries, source of db.json, talents,
           racials, ui/ presets ...). Default: a `w-dash` checkout next to this repository.
"""
import os

HERE = os.path.dirname(os.path.abspath(__file__))
D = os.path.abspath(os.environ.get('DASH_DIR') or HERE)
BIN = os.path.abspath(os.environ.get('DASH_BIN') or os.path.join(D, 'bin'))
# The sim options every report sim adds to its simOptions. useLabeledRands gives each kind of roll (a hit, a crit, a
# proc, ...) its own random stream, so two sims of the same seeds that differ in one setting (a race, a racial, a stat,
# a buff, an assumption) still share every other roll. Measured 2026-11-04 on five classes: the paired spread of a race
# against race comparison fell about 3x (N for the same error about 9x) for about 24% more time per fight. Fight i is
# still seed + i, so a top-up run from seed + N joins a shorter run bit for bit.
RNG = {'useLabeledRands': True}
# The length of the report's main fight, in seconds (plus or minus 20 s). It was 180 until 2026-12-21, when the user
# ruled 170 (2:50): Hyjal was nerfed about 2026-12-16, and the median kill on Warcraft Logs went down to 2:47. Every
# request (req/<id>.json) has this duration too, and run_build.py refuses one that doesn't. The datasets keep the
# length they were simmed at (rawstore.py main_secs), so a report made before a change still rebuilds as it was.
MAIN_SECS = 170
TREE = os.path.abspath(os.environ.get('DASH_TREE') or os.path.join(HERE, '..', '..', '..', 'w-dash'))
