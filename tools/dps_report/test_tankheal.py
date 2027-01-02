#!/usr/bin/env python3
"""Tests for tankheal.py's per-preset race reuse: python3 tools/dps_report/test_tankheal.py (no sims run)."""
import contextlib, io, json, math, os, re, sys, tempfile, unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import tankheal  # noqa: E402

HEAD = '| Healer | HPS | Carry |\n|---|---|---|\n'


def heal_texts(rows, races=None):
    """A heal pack's files: every boss file of both roles with rows {stem: 'cells'}, and races.jsonl."""
    files = {}
    for role in ('tank', 'raid'):
        for b in tankheal.BOSSES:
            files[f'{role}_{b}.txt'] = 'Kathris the Haunted, role ...\n' + HEAD + ''.join(f'| {s} | {c} |\n' for s, c in rows.items() if tankheal.heal_role(s) == role)
    if races is not None:
        files['races.jsonl'] = ''.join(json.dumps({'build': s, 'race': r, 'variant': 'race'}) + '\n' for s, r in races)
    return files


class Reuse(unittest.TestCase):
    stems = ['paladin_holy', 'priest_holy', 'shaman_restoration_raid']
    rows = {'paladin_holy': '177 | 1.018', 'priest_holy': '284 | 0.988', 'shaman_restoration_raid': '293 | 0.946'}
    races = [('priest_holy', 'Human'), ('paladin_holy', 'Human'), ('priest_holy', 'Dwarf'), ('shaman_restoration_raid', 'Orc')]

    def test_same_rows_kept(self):
        old = heal_texts(self.rows, self.races)
        keep = tankheal.reusable('heal', self.stems, set(), old, heal_texts(self.rows))
        self.assertEqual(sorted(keep), self.stems)
        self.assertEqual(len(keep['priest_holy']), 2)

    def test_stale_preset_resimmed(self):
        old = heal_texts(self.rows, self.races)
        keep = tankheal.reusable('heal', self.stems, {'priest_holy'}, old, heal_texts(self.rows))
        self.assertEqual(sorted(keep), ['paladin_holy', 'shaman_restoration_raid'])

    def test_moved_main_rows_resimmed(self):
        # one byte of one boss file's row differs: the preset's sims moved, so its race rows are simmed again
        old = heal_texts(self.rows, self.races)
        new = heal_texts(self.rows)
        new['tank_kathris.txt'] = new['tank_kathris.txt'].replace('| 284 | 0.988 |', '| 284 | 0.989 |')
        keep = tankheal.reusable('heal', self.stems, set(), old, new)
        self.assertEqual(sorted(keep), ['paladin_holy', 'shaman_restoration_raid'])

    def test_missing_rows_resimmed(self):
        old = heal_texts(self.rows, [r for r in self.races if r[0] != 'paladin_holy'])
        self.assertNotIn('paladin_holy', tankheal.reusable('heal', self.stems, set(), old, heal_texts(self.rows)))
        old = heal_texts({k: v for k, v in self.rows.items() if k != 'paladin_holy'}, self.races)
        self.assertNotIn('paladin_holy', tankheal.reusable('heal', self.stems, set(), old, heal_texts(self.rows)))

    def test_no_pack(self):
        self.assertEqual(tankheal.reusable('heal', self.stems, set(), None, heal_texts(self.rows)), {})

    def test_tank_rows(self):
        txt = 'Healing: ...\n| Build | Max threat |\n|---|---|\n| druid_bear_balanced | 3038 ± 23 |\n| druid_bear_max_threat | 3033 ± 23 |\n'
        old = {b + '.txt': txt for b in tankheal.BOSSES}
        old['races.jsonl'] = json.dumps({'build': 'druid_bear_balanced'}) + '\n' + json.dumps({'build': 'druid_bear_max_threat'}) + '\n'
        new = dict(old)
        new['kathris.txt'] = txt.replace('3033', '3034')
        self.assertEqual(sorted(tankheal.reusable('tank', ['druid_bear_balanced', 'druid_bear_max_threat'], set(), old, new)), ['druid_bear_balanced'])

    def test_real_packs_keep_everything_against_themselves(self):
        for mode in tankheal.MODES:
            old = tankheal.pack_files(mode)
            if old is None or not set(tankheal.main_names(mode, tankheal.presets(mode))) <= set(old):
                continue  # no pack, or one simmed on another boss set (before the next run)
            # a preset added since the pack was simmed has nothing to keep
            stems = [s for s in tankheal.presets(mode) if any(tankheal.main_rows(old, mode, s) or [])]
            self.assertTrue(stems, mode)
            self.assertEqual(sorted(tankheal.reusable(mode, stems, set(), old, old)), stems, mode)


class Sort(unittest.TestCase):
    def test_preset_order_stable_within(self):
        lines = [json.dumps({'build': b, 'n': i}) + '\n' for i, b in enumerate(['b', 'a', 'b', 'c', 'a'])]
        got = [json.loads(l) for l in tankheal.race_lines_sorted(lines, ['a', 'b', 'c'])]
        self.assertEqual([(r['build'], r['n']) for r in got], [('a', 1), ('a', 4), ('b', 0), ('b', 2), ('c', 3)])


class Fresh(unittest.TestCase):
    def test_fresh_names_partial_runs(self):
        with tempfile.TemporaryDirectory() as d:
            old, tankheal.D = tankheal.D, d
            try:
                for m, txt in (('tank', 'abc\n'), ('heal', 'abc\npriest_holy,paladin_holy\n')):
                    os.makedirs(os.path.join(d, m))
                    open(os.path.join(d, m, '.fresh'), 'w').write(txt)
                buf = io.StringIO()
                with contextlib.redirect_stdout(buf):
                    tankheal.fresh()
                self.assertEqual(buf.getvalue().strip(), 'tank heal:priest_holy,paladin_holy')
            finally:
                tankheal.D = old


class ProbeKey(unittest.TestCase):
    """The bench probe's _key: every input a preset's probe is made from moves it, nothing else does."""

    def setUp(self):
        self.tmp = tempfile.mkdtemp()
        self.saved = (tankheal.BIN, tankheal.TREE, tankheal.HERE)
        tankheal.BIN, tankheal.TREE, tankheal.HERE = (os.path.join(self.tmp, d) for d in ('bin', 'tree', 'scripts'))
        self.put('bin/healbench', 'healbench v1')
        self.put('tree/tools/healbench/req/priest_holy.json', '{"a": 1}')
        self.put('tree/tools/healbench/req/paladin_holy.json', '{"a": 2}')
        for b in tankheal.BOSSES:
            self.put(f'tree/tools/encounters/{b}.json', b)
        for p in tankheal.HEAL_RAID:
            self.put('tree/' + p, p)
        for f in tankheal.PROBE_SCRIPTS:
            self.put('scripts/' + f, f)
        self.settings = tankheal.probe_settings()

    def tearDown(self):
        tankheal.BIN, tankheal.TREE, tankheal.HERE = self.saved
        tankheal._hashes.clear()
        os.environ.pop('TIMING_REAL_BIN', None)

    def put(self, rel, text):
        p = os.path.join(self.tmp, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        if os.path.lexists(p):
            os.remove(p)
        open(p, 'w').write(text)

    def key(self, stem='priest_holy', settings=None):
        tankheal._hashes.clear()
        return tankheal.probe_key('heal', stem, settings or self.settings)

    def test_stable(self):
        self.assertEqual(self.key(), self.key())
        self.assertNotEqual(self.key(), self.key('paladin_holy'))

    def test_report_switches_move_it(self):
        saved = {v: os.environ.pop(v, None) for v in tankheal.SWITCH_VARS}
        try:
            base = self.key()
            for v in tankheal.SWITCH_VARS:
                os.environ[v] = 'x'
                one = self.key()
                self.assertNotEqual(base, one, v)
                os.environ[v] = 'y'
                self.assertNotEqual(one, self.key(), v)
                del os.environ[v]
                self.assertEqual(base, self.key(), v)
        finally:
            for v, x in saved.items():
                if x is not None:
                    os.environ[v] = x

    def test_each_input_moves_it(self):
        base = self.key()
        for rel in ('bin/healbench', 'tree/tools/healbench/req/priest_holy.json', 'tree/tools/encounters/kathris.json',
                    'tree/' + tankheal.HEAL_RAID[0], 'tree/' + tankheal.HEAL_RAID[1], 'scripts/bench_races.py', 'scripts/tankheal.py'):
            old = open(os.path.join(self.tmp, rel)).read()
            self.put(rel, old + ' changed')
            self.assertNotEqual(self.key(), base, rel)
            self.put(rel, old)
            self.assertEqual(self.key(), base, rel)

    def test_settings_move_it(self):
        for k in ('iters', 'racePilot', 'pilot', 'ceil', 'healCeil', 'splits', 'arch'):
            s = dict(self.settings)
            s[k] = s[k] + 1 if isinstance(s[k], int) else s[k] + 'x'
            self.assertNotEqual(self.key(settings=s), self.key(), k)

    def test_another_preset_does_not_move_it(self):
        base = self.key()
        self.put('tree/tools/healbench/req/priest_discipline.json', '{"a": 3}')
        self.assertEqual(self.key(), base)

    def test_a_stand_in_moves_it(self):
        # every preset's team holds the stand-in healers (healscore.DefaultStandIns), so theirs are inputs too
        base = self.key()
        self.put('tree/tools/healbench/req/paladin_holy_raid.json', '{"a": 3}')
        self.assertNotEqual(self.key(), base)

    def test_follows_a_timing_shim_to_the_real_binary(self):
        base = self.key()
        real = os.path.join(self.tmp, 'real')
        os.makedirs(real)
        open(os.path.join(real, 'healbench'), 'w').write('healbench v1')
        link = os.path.join(self.tmp, 'bin', 'healbench')
        os.remove(link)
        os.symlink(os.path.join(HERE, 'timing_cli.py'), link)
        os.environ['TIMING_REAL_BIN'] = real
        self.assertEqual(self.key(), base)
        open(os.path.join(real, 'healbench'), 'w').write('healbench v2')
        self.assertNotEqual(self.key(), base)

    def test_sizes_are_a_tenth(self):
        import adaptive
        s = self.settings
        self.assertEqual((s['iters'], s['racePilot'], s['pilot'], s['ceil'], s['healCeil']),
                         (tankheal.ITERS // 10, adaptive.RACE_PILOT // 10, adaptive.PILOT // 10, adaptive.CEIL // 10, adaptive.HEAL_CEIL // 10))
        env = tankheal.probe_env('heal', s, '/w')
        self.assertEqual((env['DASH_DIR'], env['ADAPT_HEAL_MAX'], env['ADAPT_RACE_PILOT'], env['TANKHEAL_PROBE_ITERS']),
                         ('/w', str(s['healCeil']), str(s['racePilot']), str(s['iters'])))


def probe_rec(main=None, races=None, values=None, **kw):
    rec = {'settings': {'format': 1, 'scale': 10}, '_key': 'k', 'main': main or {'tank_kathris': 'a', 'tank_anara': 'b'},
           'races': races or {'Human:race': 'r1', 'Human:off': 'r2'}, 'values': values or {'Human:race': 1.0, 'Human:off': 0.99}}
    rec.update(kw)
    return rec


class ProbeCheckNoPack(unittest.TestCase):
    def test_no_probe_in_the_pack_says_so_and_exits_nonzero(self):
        import contextlib, io
        orig = tankheal.stored_probes
        tankheal.stored_probes = lambda mode: {}
        err = io.StringIO()
        try:
            with contextlib.redirect_stderr(err), self.assertRaises(SystemExit) as cm:
                tankheal.probe_check(['heal'], want={'priest_holy'})
        finally:
            tankheal.stored_probes = orig
        self.assertEqual(cm.exception.code, 1)
        self.assertIn('no probe', err.getvalue())


class ProbeCompare(unittest.TestCase):
    def test_same(self):
        self.assertEqual(tankheal.probe_compare(probe_rec(), probe_rec(_key='other')), [])  # the key isn't compared

    def test_no_stored_probe(self):
        self.assertIn('no stored probe', tankheal.probe_compare(None, probe_rec())[0])

    def test_other_settings(self):
        self.assertIn('other settings', tankheal.probe_compare(probe_rec(settings={'scale': 5}), probe_rec())[0])

    def test_failed(self):
        self.assertIn('failed', tankheal.probe_compare(probe_rec(), probe_rec(failed=1))[0])

    def test_main_moved(self):
        why = tankheal.probe_compare(probe_rec(), probe_rec(main={'tank_kathris': 'x', 'tank_anara': 'b'}))
        self.assertEqual(why, ['main bench: tank_kathris'])

    def test_races_moved(self):
        new = probe_rec(races={'Human:race': 'r1', 'Human:off': 'r3', 'Dwarf:race': 'r4'}, values={'Human:race': 1.0, 'Human:off': 0.9801})
        why = tankheal.probe_compare(probe_rec(), new)
        self.assertEqual(why, ['races: 1 of 2 rows differ (score up to 1.00% apart), 1 new rows'])
        self.assertIn('1 rows gone', tankheal.probe_compare(new, probe_rec())[0])


class AuditPick(unittest.TestCase):
    cleared = ['druid_restoration', 'paladin_holy', 'priest_holy', 'shaman_restoration']

    def test_one_cleared_preset_seeded_by_the_commit_and_mode(self):
        a = tankheal.audit_pick(self.cleared, 'c1', 'heal')
        self.assertEqual(len(a), 1)
        self.assertIn(a[0], self.cleared)
        self.assertEqual(a, tankheal.audit_pick(list(reversed(self.cleared)), 'c1', 'heal'))  # order doesn't matter
        picks = {tankheal.audit_pick(self.cleared, f'c{i}', 'heal')[0] for i in range(40)}
        self.assertEqual(picks, set(self.cleared))  # every cleared preset gets its turn over commits
        self.assertNotEqual([tankheal.audit_pick(self.cleared, f'c{i}', 'heal') for i in range(10)],
                            [tankheal.audit_pick(self.cleared, f'c{i}', 'tank') for i in range(10)])

    def test_none_cleared(self):
        self.assertEqual(tankheal.audit_pick([], 'c1', 'heal'), [])


class ProbeAudit(unittest.TestCase):
    """publish's checks after a probe check: tankheal.py probe audit and probe passed, on stand-in packs."""
    stems = ['paladin_holy', 'priest_holy', 'shaman_restoration']
    rows = {'paladin_holy': '177 | 1.018', 'priest_holy': '284 | 0.988', 'shaman_restoration': '293 | 0.946'}

    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.saved = (tankheal.D, tankheal.CHECK_DIR, tankheal.pack_files, tankheal.presets, tankheal.head)
        tankheal.D, tankheal.CHECK_DIR = self.d, os.path.join(self.d, 'probe_check', 'bench')
        races = [(s, r) for s in self.stems for r in ('Human', 'Dwarf')]
        self.old = heal_texts(self.rows, races)
        tankheal.pack_files = lambda mode: self.old if mode == 'heal' else None
        tankheal.presets = lambda mode: self.stems if mode == 'heal' else []
        tankheal.head = lambda: 'c1'
        self.out = os.path.join(self.d, 'heal')
        self.write_run(self.old, simmed=['priest_holy'])
        self.check({'commit': 'c1', 'cleared': ['paladin_holy', 'shaman_restoration'], 'audit': ['priest_holy'], 'moved': [], 'why': {}})

    def tearDown(self):
        tankheal.D, tankheal.CHECK_DIR, tankheal.pack_files, tankheal.presets, tankheal.head = self.saved

    def write_run(self, files, simmed):
        os.makedirs(self.out, exist_ok=True)
        for n, t in files.items():
            open(os.path.join(self.out, n), 'w').write(t)
        open(os.path.join(self.out, '.fresh'), 'w').write('c1\n' + ','.join(simmed) + '\n')

    def check(self, a):
        os.makedirs(os.path.join(tankheal.CHECK_DIR, 'heal'), exist_ok=True)
        json.dump(a, open(os.path.join(tankheal.CHECK_DIR, 'heal', 'audit.json'), 'w'))

    def audit(self):
        with contextlib.redirect_stdout(io.StringIO()):
            tankheal.probe_audit()

    def test_unchanged_passes_and_records_the_cleared(self):
        self.audit()
        self.assertEqual(tankheal.probe_passed(), ['heal:paladin_holy,shaman_restoration'])

    def test_audit_preset_races_moved(self):
        new = dict(self.old)
        new['races.jsonl'] = new['races.jsonl'].replace('"priest_holy", "race": "Dwarf"', '"priest_holy", "race": "Dwarf", "carry": 1')
        self.write_run(new, simmed=['priest_holy'])
        with self.assertRaisesRegex(SystemExit, 'FAILED: priest_holy'):
            self.audit()

    def test_cleared_preset_main_rows_moved(self):
        new = dict(self.old)
        new['tank_kathris.txt'] = new['tank_kathris.txt'].replace('| 177 | 1.018 |', '| 177 | 1.019 |')
        self.write_run(new, simmed=['priest_holy', 'paladin_holy'])
        with self.assertRaisesRegex(SystemExit, 'FAILED: paladin_holy'):
            self.audit()

    def test_audit_preset_not_resimmed(self):
        self.write_run(self.old, simmed=['paladin_holy'])
        with self.assertRaisesRegex(SystemExit, 'audit preset first'):
            self.audit()
        os.remove(os.path.join(self.out, '.fresh'))
        with self.assertRaisesRegex(SystemExit, 'audit preset first'):
            self.audit()

    def test_passed_leaves_out_what_was_simmed_and_another_commits_check(self):
        self.write_run(self.old, simmed=['priest_holy', 'shaman_restoration'])
        self.assertEqual(tankheal.probe_passed(), ['heal:paladin_holy'])
        tankheal.head = lambda: 'c2'
        with contextlib.redirect_stderr(io.StringIO()):
            self.assertEqual(tankheal.probe_passed(), [])


class ProbeReuse(unittest.TestCase):
    """probe_presets keeps a record with the current key, copies one from a reuse source, and probes the rest."""

    def setUp(self):
        self.d = tempfile.mkdtemp()
        self.saved = (tankheal.D, tankheal.probe_key, tankheal.subprocess)
        tankheal.D = self.d
        tankheal.probe_key = lambda mode, stem, settings: 'key-' + stem
        self.ran = []
        test = self

        class Sub:
            @staticmethod
            def run(cmd, **kw):
                test.ran.append(cmd[4])
                json.dump({'main': {'b': cmd[4]}, 'races': {}, 'values': {}}, open(os.path.join(cmd[5], 'probe.json'), 'w'))
                return type('R', (), {'returncode': 0, 'stdout': '', 'stderr': ''})()
        tankheal.subprocess = Sub

    def tearDown(self):
        tankheal.D, tankheal.probe_key, tankheal.subprocess = self.saved

    def probe(self, stems, reuse=()):
        with contextlib.redirect_stdout(io.StringIO()):
            return tankheal.probe_presets('heal', stems, os.path.join(self.d, 'heal', 'probe'), reuse)

    def test_probes_then_keeps_then_copies(self):
        got = self.probe(['a', 'b'])
        self.assertEqual(sorted(self.ran), ['a', 'b'])
        self.assertEqual(got['a']['_key'], 'key-a')
        self.assertEqual(json.load(open(os.path.join(self.d, 'heal', 'probe', 'a.json'))), got['a'])
        self.ran.clear()
        self.probe(['a', 'b'])
        self.assertEqual(self.ran, [])  # same keys: kept
        src = {'c': dict(got['a'], _key='key-c'), 'd': dict(got['a'], _key='old')}
        self.probe(['c', 'd'], reuse=(src,))
        self.assertEqual(self.ran, ['d'])  # c copied under its key, d's source has another key
        self.assertEqual(json.load(open(os.path.join(self.d, 'heal', 'probe', 'c.json')))['_key'], 'key-c')


class ShortVectors(unittest.TestCase):
    """bench_races.fight_values: a bench handing back fewer fights than asked no longer fails."""

    def test_full(self):
        v = {'a': [1, 2], 'b': [3, 4]}
        self.assertEqual(tankheal.bench_races.fight_values(v, ('a', 'b'), 2, 'x'), [1, 3, 2, 4])

    def test_short_is_the_fights_returned(self):
        v = {'a': [1, 2], 'b': [3, 4]}
        with contextlib.redirect_stderr(io.StringIO()) as err:
            self.assertEqual(tankheal.bench_races.fight_values(v, ('a', 'b'), 10, 'x'), [1, 3, 2, 4])
        self.assertIn('2 fights of 10', err.getvalue())

    def test_bad_vectors_raise(self):
        f = tankheal.bench_races.fight_values
        for v, n in (({'a': [1, 2], 'b': [3]}, 2), ({'a': [], 'b': []}, 2), ({'a': [1, 2, 3], 'b': [1, 2, 3]}, 2), ({'a': [1]}, 2)):
            with self.assertRaises(RuntimeError, msg=str(v)):
                f(v, ('a', 'b'), n, 'x')

    def test_adaptive_values_keeps_the_share_asked(self):
        import adaptive
        old = adaptive.D
        adaptive.D = tempfile.mkdtemp()
        try:
            def sim(seed, count):  # a run that hands back half its fights
                k = count // 2
                return tankheal.bench_races.fight_values({'a': [seed + i for i in range(k)], 'b': [0.0] * k}, ('a', 'b'), count, 'x')
            with contextlib.redirect_stderr(io.StringIO()):
                got = adaptive.values('bench_t', {'r': 1}, {}, 10, sim, width=2)
                self.assertEqual(len(got), 10)  # 5 fights of 2 values
                got = adaptive.values('bench_t', {'r': 1}, {}, 20, sim, width=2)
            self.assertEqual(len(got), 20)
        finally:
            adaptive.D = old


class HealLatticeEnds(unittest.TestCase):
    """bench_races.heal_side: a walk that reaches the lattice's end without crossing the line is flagged, and its
    carry is that end, never extrapolated past it."""

    def side(self, f):
        import numpy as np
        br = tankheal.bench_races

        class Bench:
            def heal(self, stem, race, off, boss, role, k, n):
                return np.full((n, 4), f(k))
        return br.heal_side(Bench(), 's', 'r', None, 'tank', ['b'], {'b': 0}, 8, 8)[0]

    def test_ends(self):
        br = tankheal.bench_races
        for f, cap, k in ((lambda k: 5.0, 'floored', br.lattice(-br.LATTICE_END)),
                          (lambda k: 0.0, 'saturated', br.lattice(br.LATTICE_END)),
                          (lambda k: k / 1.5, None, 1.5)):
            s = self.side(f)
            self.assertEqual(s.caps.get('b'), cap)
            self.assertEqual(s.score()['capped'], {'b': cap} if cap else None)
            self.assertAlmostEqual(s.score()['carry'] / br.HEAL_SCALE, k, places=4)  # the score is the carry in points
            self.assertTrue(all(abs(c / br.HEAL_SCALE - k) < 1e-4 for c in s.boot(8)))


class FactionSet(unittest.TestCase):
    """bench_races: a race of the other faction wears the spec's other-faction Phase 0 set when it exists."""

    def setUp(self):
        self.tree = tempfile.mkdtemp()
        os.makedirs(os.path.join(self.tree, 'tools/rotopt'))
        os.makedirs(os.path.join(self.tree, 'tools/healbench/req'))
        os.makedirs(os.path.join(self.tree, 'ui/healing_priest/gear_sets'))
        json.dump({'specs': {'priest_holy': {'bench': 'heal', 'reqFile': 'tools/healbench/req/priest_holy.json',
                                             'raidReqFile': 'tools/healbench/req/priest_holy_raid.json',
                                             'gearOut': 'ui/healing_priest/gear_sets/level60_phase0_priest_holy.gear.json'}}},
                  open(os.path.join(self.tree, 'tools/rotopt/phase0_specs.json'), 'w'))
        for s in ('priest_holy', 'priest_holy_raid'):
            req = {'raid': {'parties': [{'players': [{'race': 'RaceHuman', 'class': 'ClassPriest', 'equipment': {'items': [{'id': 1}]}}]}]}}
            json.dump(req, open(os.path.join(self.tree, f'tools/healbench/req/{s}.json'), 'w'))
        br = tankheal.bench_races
        self.bench = br.Bench.__new__(br.Bench)
        self.bench.tree, self.bench.binsha = self.tree, 'x'
        self.bench.req_path = lambda s: os.path.join(self.tree, 'tools/healbench/req', s + '.json')
        self.bench.enc = lambda b: os.path.join(self.tree, 'enc.json')
        json.dump({}, open(self.bench.enc('x'), 'w'))

    def equipment(self, stem, race):
        return self.bench.request(stem, race)[0]['raid']['parties'][0]['players'][0]['equipment']

    def test_no_file_keeps_gear(self):
        self.assertEqual(self.equipment('priest_holy', 'Undead'), {'items': [{'id': 1}]})
        self.assertIsNone(self.bench.gear_set('priest_holy', 'Undead'))

    def test_other_faction_wears_its_set(self):
        json.dump({'items': [{'id': 2}]}, open(os.path.join(self.tree, 'ui/healing_priest/gear_sets/level60_phase0_priest_holy_horde.gear.json'), 'w'))
        for stem in ('priest_holy', 'priest_holy_raid'):
            self.assertEqual(self.equipment(stem, 'Undead'), {'items': [{'id': 2}]})
            self.assertEqual(self.equipment(stem, 'Dwarf'), {'items': [{'id': 1}]})
            self.assertEqual(self.bench.gear_set(stem, 'Troll'), 'level60_phase0_priest_holy_horde')
        req = self.bench.request('priest_holy', 'Undead')[0]
        self.assertEqual(req['raid']['parties'][0]['players'][0]['race'], 'RaceUndead')
        # the result cache's key follows the equipment worn
        k1 = self.bench.key('priest_holy', 'Undead', None, 'x')[0]['req']['raid']['parties'][0]['players'][0]['equipment']
        self.assertEqual(k1, {'items': [{'id': 2}]})


class TankGaps(unittest.TestCase):
    """Each tank preset's gap to the best of its setup, from the bench's -gaps lines (tank_gaps, gap_rows)."""

    def test_pm_reads_an_unbounded_error_as_none(self):
        self.assertEqual(tankheal._pm('4648 ± 15'), (4648.0, 15.0))
        self.assertEqual(tankheal._pm('4648 ± +Inf'), (4648.0, None))
        self.assertEqual(tankheal._pm('none'), (None, None))

    def test_gaps(self):
        stems = ['a_balanced', 'b_balanced', 'c_balanced', 'a_max_threat']
        score = {'a_balanced': 100, 'b_balanced': 90, 'c_balanced': None, 'a_max_threat': 50}
        per = {s: {b: {'scoreBalanced': score[s], 'scoreMaxThreat': score[s], 'scoreMaxSurvival': None} for b in tankheal.SCORED} for s in stems}
        text = 'gap balanced a_balanced b_balanced -10.0 ± 3.0 paired\ngap balanced a_balanced c_balanced none\n'
        gaps = {b: tankheal.tank_gaps(text) for b in tankheal.SCORED}
        self.assertEqual(gaps['kathris'][('balanced', 'a_balanced', 'b_balanced')], (-10.0, 3.0, True))
        g = tankheal.gap_rows(stems, per, gaps)
        self.assertEqual(g['a_balanced']['mean'][:3], (0.0, 0.0, False))
        gap, se, even, best = g['b_balanced']['mean']
        self.assertEqual((gap, best), (-10.0, 'a_balanced'))
        self.assertAlmostEqual(se, round(3.0 * 2 / 4, 2))  # four bosses' independent 3.0 errors, combined
        self.assertEqual(even, 10 < 2 * se)
        self.assertEqual(g['c_balanced']['mean'][0], None)  # no healing saves it: no gap
        self.assertEqual(g['b_balanced']['kathris'][:2], (-10.0, 3.0))
        self.assertEqual(g['a_max_threat']['mean'][:2], (0.0, 0.0))  # alone in its setup

    def test_gap_lines_unread_fail(self):
        # a NaN or Inf gap stops the build: dropping it would leave the preset without its gap and nothing said
        for bad in ('NaN ± 3.0 paired', '-10.0 ± +Inf paired', '-10.0 ± NaN unpaired'):
            with self.assertRaises(ValueError):
                tankheal.tank_gaps(f'gap balanced a_balanced b_balanced {bad}\n')

    def test_presets_listed(self):
        # the tank presets are phase0_specs.json's tank specs: a request missing or a stray one in the folder stops the build
        want = tankheal.tank_presets()
        self.assertEqual(tankheal.presets('tank'), want)  # the checkout's own folder
        with spec_tree() as tmp:
            d = os.path.join(tmp, tankheal.TANK_REQ)
            os.makedirs(d)
            for s in (*want, *tankheal.NOT_PRESETS):
                open(os.path.join(d, s + '.json'), 'w').write('{}')
            self.assertEqual(tankheal.presets('tank'), want)
            open(os.path.join(d, 'warrior_protection_copy.json'), 'w').write('{}')
            with self.assertRaises(SystemExit):
                tankheal.presets('tank')
            os.remove(os.path.join(d, 'warrior_protection_copy.json'))
            os.remove(os.path.join(d, want[0] + '.json'))
            with self.assertRaises(SystemExit):
                tankheal.presets('tank')

    def test_other_goals_have_no_gap(self):
        # a preset scored on other goals than most of its setup isn't measured against them, nor they against it
        from score_scale import TankGoals
        new, old = TankGoals('balanced+dps', 1, 1, True), TankGoals('balanced', 1)
        goals = {'a_balanced': new, 'b_balanced': new, 'w_balanced': old, 'a_max_dps': TankGoals('max-dps', 1, 3, True)}
        apart = tankheal.other_goals(list(goals), goals)
        self.assertEqual(apart, {'w_balanced': (old, new), 'a_max_dps': (goals['a_max_dps'], None)})
        self.assertIn('without its own damage and without the limits on healing and threat', tankheal.apart_text('w_balanced', *apart['w_balanced']))
        self.assertIn('only tank with a Max DPS setup', tankheal.apart_text('a_max_dps', *apart['a_max_dps']))
        per = {s: {b: {'scoreBalanced': v, 'scoreMaxDps': v} for b in tankheal.SCORED} for s, v in (('a_balanced', 100), ('b_balanced', 90), ('w_balanced', 900), ('a_max_dps', 50))}
        gaps = {b: tankheal.tank_gaps('gap balanced a_balanced b_balanced -10.0 ± 3.0 paired\n') for b in tankheal.SCORED}
        g = tankheal.gap_rows(list(goals), per, gaps, apart)
        self.assertEqual((g['w_balanced'], g['a_max_dps']), ({}, {}))
        self.assertEqual(g['b_balanced']['mean'][0], -10.0)
        self.assertEqual(g['a_balanced']['mean'][0], 0.0)
        self.assertEqual(tankheal.other_goals(['a_balanced', 'b_balanced'], goals), {})


@contextlib.contextmanager
def spec_tree(**preset):
    """A temporary tankheal.TREE with this checkout's phase0_specs.json, its specs' tankPreset changed as given."""
    saved = tankheal.TREE
    specs = json.load(open(os.path.join(saved, 'tools', 'rotopt', 'phase0_specs.json')))
    for k, v in preset.items():
        specs['specs'][k]['tankPreset'] = v
    with tempfile.TemporaryDirectory() as tmp:
        os.makedirs(os.path.join(tmp, 'tools', 'rotopt'))
        json.dump(specs, open(os.path.join(tmp, 'tools', 'rotopt', 'phase0_specs.json'), 'w'))
        tankheal.TREE = tmp
        try:
            yield tmp
        finally:
            tankheal.TREE = saved


WARDEN_OLD = {f'shaman_warden_{k}': k.replace('_', '-') for k in ('max_threat', 'balanced', 'max_survival')}
WARDEN_NEW = {k: v + '+dps' for k, v in WARDEN_OLD.items()}


class TankGoalsSetting(unittest.TestCase):
    """What a tank is scored on comes from tankscore's tables and its specs' tankPreset (phase0_specs.json)."""

    def test_class_goals(self):
        import score_scale
        goals = score_scale.class_goals(tankheal.TREE)
        self.assertEqual([c for c, gs in goals.items() if 'max_dps' in gs], ['warrior'])
        for gs in goals.values():
            for k, g in gs.items():
                self.assertEqual(g.name.removesuffix('+dps'), k.replace('_', '-'))

    def test_warden_switch(self):
        # switching the Warden is a change of its tankPreset alone: its probe key and the Method text follow
        for preset, apart in ((WARDEN_OLD, True), (WARDEN_NEW, False)):
            with spec_tree(**preset):
                goals = {s: tankheal.goals_of(s)[tankheal.setup_of(s)] for s in tankheal.tank_presets()}
                out = tankheal.other_goals(list(goals), goals)
                self.assertEqual({s for s in out if 'warden' in s}, set(WARDEN_OLD) if apart else set())
                self.assertIn('warrior_protection_max_dps', out)
                text = tankheal.objective_text()
                self.assertEqual('Warden' in text['other_goals'], apart)
                self.assertEqual(text['other_goals'] == '', not apart)
                self.assertIn('**Max DPS** is for Protection Warriors only.', text['setup_classes'])

    def test_check_goals(self):
        # a run scored on other goals than the specs say, or without a preset, can't be built
        stem = 'shaman_warden_balanced'
        rows = lambda g: {stem: {b: {'goals': g} for b in tankheal.SCORED}}  # noqa: E731
        with spec_tree(**WARDEN_OLD):
            tankheal.check_goals([stem], rows('max-threat, balanced, max-survival'))
            for per in (rows('max-threat+dps, balanced+dps, max-survival+dps'), rows(None), {}):
                with self.assertRaises(SystemExit):
                    tankheal.check_goals([stem], per)

    def test_unreadable_goals_stop(self):
        import score_scale
        src = open(os.path.join(HERE, '..', 'tankscore', 'tankscore.go')).read()
        with tempfile.TemporaryDirectory() as d:
            for old, new in (('Floors: true}', 'Floors: true, Armor: 2}'), ('Survival: 3', 'Survival: three')):
                self.assertIn(old, src)
                open(os.path.join(d, 'x.go'), 'w').write(src.replace(old, new))
                with self.assertRaises(SystemExit):
                    score_scale.go_goals(d)
        with spec_tree(druid_bear_balanced='balancd'), self.assertRaises(SystemExit):
            score_scale.class_goals(tankheal.TREE)

    def test_page_setups(self):
        # the page's own list of setups and score fields is tankscore's
        import score_scale
        js = open(os.path.join(HERE, '..', '..', 'ui', 'dps_report', 'report.js')).read()
        line = re.search(r'const TANK_W = \[(.*)\];', js)[1]
        self.assertEqual([tuple(re.findall(r"'([^']*)'", x)) for x in re.findall(r'\[([^\]]*)\]', line)],
                         [(k, title, score_scale.SCORE_KEY[k]) for k, title in score_scale.SETUPS.items()])


class TankScoreCases(unittest.TestCase):
    """The report's tank score (bench_races.py) is tankscore's: the same fights through both, on every preset, within the
    floors and past each (tools/tankscore/testdata/score_cases.json, which tankscore's TestScoreCases writes and checks)."""

    def test_cases(self):
        import numpy as np
        import score_scale
        br = tankheal.bench_races
        data = json.load(open(os.path.join(HERE, '..', 'tankscore', 'testdata', 'score_cases.json')))
        goals = score_scale.go_goals()
        self.assertEqual({k: {'survival': g.survival, 'ownDps': g.own_dps, 'floors': g.floors} for k, g in goals.items()}, data['weights'])
        past = set()
        for c in data['cases']:
            need = np.array([np.inf if x < 0 else x for x in c['surviveHps']])
            a = np.column_stack([c['safeDps'], need, np.zeros(len(need)), np.zeros(len(need)), c['dps']])
            for name, want in c['scores'].items():
                side = br.TankSide({'boss': a}, goals[name])
                r = side.score()
                if want is None:
                    self.assertIsNone(r['score'], c['name'])
                    continue
                self.assertAlmostEqual(r['score'], want, places=6, msg=f"{c['name']}, {name}")
                past.add((r['safeDps'] < br.DPS_SLOT, r['healingNeeded'] > br.HEALER_HPS))
        self.assertEqual(past, {(False, False), (True, False), (False, True), (True, True)})  # every side of both floors


def txt_cols(text):
    """healbench's output with the columns heal_rows needs and HealScore.TXT leaves out, all 1."""
    cols = ('EHPS', 'Overheal', 'EH per mana', 'Mana left', 'Tank DTPS', 'Raid DTPS', 'Tank died', 'Other died', 'First death', 'Tank scares', 'Raid scares')
    main, pse = text.split('Paired SE', 1)
    lines = [ln + ' ' + ' | '.join(cols) + ' |' if ln.startswith('| Healer') else ln + '---|' * len(cols) if ln.startswith('|---') else
             ln + ' 1 |' * len(cols) if ln.startswith('|') else ln for ln in main.split('\n')]
    return '\n'.join(lines) + 'Paired SE' + pse


class HealScore(unittest.TestCase):
    """healbench's carry table and its paired errors below it, in points, and the mean over the bosses."""
    TXT = ('Anara Chillwind, role raid ×1.00, 167 s, 400 iterations a sim. Healers react in 0.30 s ± 25% and cancel heals over 50% '
           'overheal. Team: 5 healers (the healer and priest_holy_raid), 0 tanks, 13 idle fillers. Line: 4.670 deaths a fight.\nThe boss.\n\n'
           '| Healer | HPS | Tank deaths | Other deaths | OOM at | Carry | Carry SE | Death floor |\n|---|---|---|---|---|---|---|---|\n'
           '| a_raid | 500 | 0.000 | 1.970 | (489 s) | 1.200 | 0.0100 | 0.0% tank, 29.5% other |\n'
           '| b_raid | 600 | 0.000 | 1.820 | (177 s) | 1.100 | 0.0200 | 0.0% tank, 30.5% other |\n\n'
           'Paired SE of the carry gap (row less column), on the same fights:\n\n'
           '| Healer | a_raid | b_raid |\n|---|---|---|\n| a_raid | - | 0.0065 |\n| b_raid | 0.0065 | - |\n')

    def test_rows_and_pse(self):
        rows = tankheal.table(self.TXT)
        self.assertEqual([r['Healer'] for r in rows], ['a_raid', 'b_raid'])  # not the paired table's rows
        pse = tankheal.heal_pse(self.TXT, 1)
        self.assertEqual(pse['a_raid'], {'b_raid': 0.0065})
        self.assertEqual(tankheal.heal_header(self.TXT)['line'], 4.67)

    def test_rows_in_points(self):
        k = tankheal.bench_races.HEAL_SCALE
        txt = self.TXT.replace('| Death floor |\n|---|', '| Safe carry | Death floor |\n|---|---|', 1).replace('| 0.0% tank', '| >=1.8 | 0.0% tank')
        r, raw = tankheal.heal_rows(txt_cols(txt))['a_raid'], tankheal.heal_rows(txt_cols(txt), 1)['a_raid']
        self.assertEqual((raw['carry'], raw['carrySe'], raw['safeCarry'], raw['carryPse']), (1.2, 0.01, 1.8, {'b_raid': 0.0065}))
        for f in ('carry', 'carrySe', 'safeCarry'):
            self.assertAlmostEqual(r[f], k * raw[f], places=3)
        self.assertAlmostEqual(r['carryPse']['b_raid'], k * 0.0065, places=3)
        self.assertEqual((r['hps'], r['otherDeaths'], r['safeCarryCapped']), (500, 1.97, 'saturated'))  # only the carries are scaled

    def test_main_carries_raw(self):
        # the race sims' lattice starts from the raw carry, whatever the points
        with tempfile.TemporaryDirectory() as d:
            for b in tankheal.BOSSES:
                open(os.path.join(d, f'raid_{b}.txt'), 'w').write(txt_cols(self.TXT))
            self.assertEqual(tankheal.main_carries(d, 'b_raid'), {b: 1.1 for b in tankheal.BOSSES})

    def test_agg(self):
        bosses, tankheal.BOSSES = tankheal.BOSSES, ['x', 'y']
        try:
            a = tankheal.heal_agg([{'carry': 850.0, 'carrySe': 6.0, 'carryPse': {'b': 3.0}}, {'carry': 1700.0, 'carrySe': 8.0, 'carryPse': {'b': 4.0, 'c': 1.0}}])
            self.assertEqual((a['carry'], a['carrySe'], a['carryPse']), (1275.0, 5.0, {'b': 2.5}))  # the plain mean, never over other healers
            self.assertEqual((a['worstBoss'], a['worstBossScore']), ('x', 850.0))
            self.assertIsNone(tankheal.heal_agg([{'carry': None}, {'carry': 1.0}])['carry'])
        finally:
            tankheal.BOSSES = bosses

    def test_old_race_rows(self):
        # a pack can hold rows from before the points (the raw carry) next to new ones: both come out in points
        k = tankheal.bench_races.HEAL_SCALE
        old = {'carry': 1.2, 'diff': -0.01, 'pseBase': 0.002, 'pse': {'Orc': 0.004, 'Troll': None}, 'carryBosses': {'x': 1.2}, 'hps': 500.0}
        new = {'carry': 1.2 * k, 'pse': {'Orc': 0.004 * k}, 'hps': 500.0, 'scoreScale': k}
        rs = tankheal.heal_points({'s': {'Orc': {'race': dict(old)}, 'Troll': {'race': dict(new)}}})['s']
        got = rs['Orc']['race']
        self.assertAlmostEqual(got['carry'], 1.2 * k)
        self.assertAlmostEqual(got['diff'], -0.01 * k)
        self.assertAlmostEqual(got['pseBase'], 0.002 * k)
        self.assertAlmostEqual(got['pse']['Orc'], 0.004 * k)
        self.assertIsNone(got['pse']['Troll'])
        self.assertEqual(got['hps'], 500.0)
        self.assertEqual(rs['Troll']['race'], new)


class TankDiagnostics(unittest.TestCase):
    """The tank page's diagnostics: deaths per healing from the survive lines, the worst boss's gap, the floor flag."""

    def test_death_elasticity(self):
        # least healing h_i = 1000 / u_i: deaths at healing h are P(H > h) = 1000 / h, an elasticity of exactly -1
        n = 4000
        v = sorted(1000 / ((i + 0.5) / n) for i in range(n))
        tail = v[n - int(tankheal.SURVIVE_TAIL * n):]
        e, se = tankheal.death_elasticity(n, tail)
        self.assertAlmostEqual(e, -1, delta=0.02)
        self.assertGreater(se, 0)
        # deaths falling as h^-8: a steeper curve
        v8 = sorted(((i + 0.5) / n) ** (-1 / 8) for i in range(n))
        self.assertAlmostEqual(tankheal.death_elasticity(n, v8[-800:])[0], -8, delta=0.2)
        # 3% of the fights die whatever the healing: no healing gets to 2.5%, flat
        floor = v[:-120] + [math.inf] * 120
        self.assertEqual(tankheal.death_elasticity(n, floor[-800:])[0], 0.0)
        # the tail doesn't reach the 10% line: no figure
        self.assertEqual(tankheal.death_elasticity(n, v[-100:]), (None, None))

    def test_survive_lines(self):
        with tempfile.TemporaryDirectory() as tmp:
            p = os.path.join(tmp, 'v.jsonl')
            open(p, 'w').write(json.dumps({'build': 'a_balanced', 'surviveHps': [float(i) for i in range(99)] + [-1]}) + '\n')
            lines = tankheal.survive_lines(p)
        self.assertEqual(len(lines), 1)
        n, tail = tankheal.tank_survive(''.join(lines))['a_balanced']
        self.assertEqual((n, len(tail), tail[0], tail[-1]), (100, 20, 80.0, math.inf))
        with self.assertRaises(ValueError):
            tankheal.tank_survive('survive a_balanced 3 5 nan 7\n')

    def test_worst_gap(self):
        g = {'mean': (-5.0, 2.0, False, 'x'), 'gharalis': (-1.0, 3.0, True, 'x'), 'kathris': (-12.0, 4.0, False, 'x'),
             'dusksong': (0.0, 0.0, False, 'x'), 'anara': (None, None, False, None)}
        self.assertEqual(tankheal.worst_gap(g), {'worstGap': -12.0, 'worstGapSe': 4.0, 'worstGapBoss': 'kathris'})
        self.assertEqual(tankheal.worst_gap({})['worstGapBoss'], None)


class MethodNumbers(unittest.TestCase):
    """The Method text's numbers come from tools/tankscore."""

    def test_method_numbers(self):
        # the Method text's numbers are tools/tankscore's constants, and an unknown placeholder stops the build
        fill = tankheal.objective_text()
        self.assertEqual(fill['dps_slot'], f'{tankheal.bench_races.DPS_SLOT:,.0f}')
        self.assertTrue(fill['threat_examples'].startswith('1,200 Safe DPS counts as about '))
        self.assertLess(float(fill['threat_need_low'].replace(',', '')), float(fill['threat_need_median'].replace(',', '')))
        md = type('M', (), {'convert': staticmethod(lambda t: t)})
        rows = tankheal.method_rows(md, 'tank', {'Method': [('Math', 'Score = {threat_members} x - {dps_slot} / {healer_hps}')], 'Bosses': {}}, [])
        self.assertEqual(rows[0]['html'], f"Score = {fill['threat_members']} x - {fill['dps_slot']} / {fill['healer_hps']}")
        with self.assertRaises(SystemExit):
            tankheal.method_rows(md, 'tank', {'Method': [('Math', '{dps_slots}')], 'Bosses': {}}, [])

    def test_method_text_fills(self):
        # tank.md's own Method: every placeholder has its number, and no list is left empty
        md = type('M', (), {'convert': staticmethod(lambda t: t)})
        T = tankheal.page_text('tank')
        html = '\n'.join(r['html'] for r in tankheal.method_rows(md, 'tank', T, []))
        for s in ('**Max threat**: ⅓ for healing, ⅓ for', '**Balanced**: 1 for healing, 1 for', '**Max survival**: 3 for healing, 1 for', '**Max DPS**: 1 for healing, 3 for'):
            self.assertIn(s, html)

    def test_heal_lines(self):
        # heal.md's lines are healscore's TankLineDeaths and RaidLineDeaths, and a missing one stops the build
        src = os.path.join(tankheal.HERE, '..', 'healscore', 'healscore.go')
        text = open(src).read()
        fill = tankheal.heal_line_text(src)
        for key, name in (('tank_line', 'TankLineDeaths'), ('raid_line', 'RaidLineDeaths')):
            m = re.search(rf'^\s*{name}\s*=\s*([0-9.]+)', text, re.M)
            self.assertEqual(fill[key], f'{float(m[1]):g}')
        md = type('M', (), {'convert': staticmethod(lambda t: t)})
        rows = tankheal.method_rows(md, 'heal', {'Method': [('Math', 'against {tank_line} and {raid_line}')], 'Bosses': {}}, [])
        self.assertEqual(rows[0]['html'], f"against {fill['tank_line']} and {fill['raid_line']}")
        with tempfile.TemporaryDirectory() as d:
            bad = os.path.join(d, 'healscore.go')
            open(bad, 'w').write(text.replace('RaidLineDeaths =', 'RaidLineDeathz ='))
            with self.assertRaises(SystemExit):
                tankheal.heal_line_text(bad)


class ScoreScale(unittest.TestCase):
    """The report's own scores and its luck goals are in each role's points: tankscore.ScoreScale for a tank, as
    tankbench's are, and heal_scale.json's pointsPerCarry for a healer."""

    def test_scale_from_tankscore(self):
        import score_scale
        self.assertEqual(tankheal.bench_races.TANK_SCALE, score_scale.SCALE['tank'])
        with tempfile.TemporaryDirectory() as d:
            open(os.path.join(d, 'x.go'), 'w').write('package tankscore\n\nconst ScoreScale float64 = 0.25 // a note\n')
            self.assertEqual(score_scale.go_consts(['ScoreScale'], d), [0.25])
            with self.assertRaises(SystemExit):
                score_scale.go_consts(['ScoreScale', 'Gone'], d)
        self.assertEqual(set(score_scale.SCALE), set(tankheal.MODES))  # one scale per role the report scores

    def test_goals_keep_fight_counts(self):
        # the floors scale with the score, so a spread in points asks for the fights the same spread in raid DPS did
        import adaptive
        k = tankheal.bench_races.TANK_SCALE
        for kind in ('race', 'racial'):
            floor, share = adaptive.BENCH_GOALS['tank'][kind]
            raw = adaptive.GOALS[kind][0] * adaptive.BENCH_LOOSE
            self.assertAlmostEqual(floor, raw * k)
            self.assertEqual(share, adaptive.GOALS[kind][1])
            for sd in (16.0, 130.0, 300.0):
                self.assertEqual(adaptive.fights(sd * k, floor, adaptive.RACE_PILOT), adaptive.fights(sd, raw, adaptive.RACE_PILOT))
        k = tankheal.bench_races.HEAL_SCALE
        for kind in ('race', 'racial'):
            floor, share = adaptive.BENCH_GOALS['heal'][kind]
            raw = adaptive.GOALS[kind][0] * adaptive.BENCH_LOOSE * adaptive.TYPICAL_CARRY / adaptive.TYPICAL_DPS
            self.assertAlmostEqual(floor, raw * k)
            self.assertEqual(share, adaptive.GOALS[kind][1])
            for sd in (0.01, 0.04, 0.2):
                for ceil in (adaptive.HEAL_CEIL, 10 ** 9):
                    self.assertEqual(adaptive.fights(sd * k, floor, adaptive.RACE_PILOT, ceil), adaptive.fights(sd, raw, adaptive.RACE_PILOT, ceil))

    def test_heal_scale_from_its_file(self):
        import score_scale
        src = os.path.join(HERE, '..', 'rotopt', 'heal_scale.json')
        self.assertEqual(score_scale.SCALE['heal'], json.load(open(src))['pointsPerCarry'])
        self.assertEqual(tankheal.bench_races.HEAL_SCALE, score_scale.SCALE['heal'])
        with tempfile.TemporaryDirectory() as d:
            p = os.path.join(d, 'x.json')
            open(p, 'w').write('{}')
            with self.assertRaises(SystemExit):
                score_scale.heal_points(p)

    def test_heal_races_keep_fight_counts(self):
        # a healing preset's whole race step on the same fights, in the raw carry and in points: the same number of
        # fights a row, and every score, gap and error the raw one times the scale
        import numpy as np
        br, k = tankheal.bench_races, tankheal.bench_races.HEAL_SCALE

        class Bench:
            def heal(self, stem, race, off, boss, role, scale, n):
                # shared luck a fight, more deaths with more damage; a race and its racials shift it a little, with luck of their own
                seed = sum(map(ord, boss))
                luck = np.random.default_rng(seed).normal(0, 0.3, 6000)
                own = np.random.default_rng(seed + sum(map(ord, race + (off or '')))).normal(0, {'Orc': 0.02, 'Troll': 0.05}.get(race, 0.2), 6000)
                edge = (len(race) % 5) * 0.004 - (0.01 if off else 0)
                f = np.maximum(0, 1 + 4 * (scale - 1.2 - edge) + luck + own)
                return np.stack([f, f * 0 + 500, f * 0 + 400, f * 0 + 1000], axis=1)[:n]

        def rows(scale, goals):
            saved = br.HEAL_SCALE, br.GOALS
            br.HEAL_SCALE, br.GOALS = scale, goals
            try:
                return br.preset('heal', Bench(), 's', 'Shaman', 'Orc', ['Orc', 'Troll', 'Tauren'], ['a', 'b'], role='tank', start={'a': 6, 'b': 6}, log=lambda *_: None)
            finally:
                br.HEAL_SCALE, br.GOALS = saved
        raw_goals = {'heal': {g: (v[0] / k, v[1]) if isinstance(v, tuple) else v for g, v in br.GOALS['heal'].items()}}
        raw, pts = rows(1.0, raw_goals), rows(k, br.GOALS)
        self.assertEqual([(r['race'], r['variant'], r['iters']) for r in raw], [(r['race'], r['variant'], r['iters']) for r in pts])
        self.assertGreater(len({r['iters'] for r in pts}), 1)  # not every row at the pilot or the ceiling
        for a, b in zip(raw, pts):
            self.assertAlmostEqual(b['carry'], k * a['carry'], places=6)
            for f in ('diff', 'pseBase'):
                if a.get(f) is not None:
                    self.assertAlmostEqual(b[f], k * a[f], places=6)
            for o, x in (a.get('pse') or {}).items():
                self.assertAlmostEqual(b['pse'][o], k * x, places=6)
            self.assertEqual(b['scoreScale'], k)

    def test_method_says_the_scale(self):
        fill = tankheal.objective_text()
        self.assertEqual(float(fill['score_scale']), tankheal.bench_races.TANK_SCALE)
        self.assertAlmostEqual(float(fill['score_point_dps']) * tankheal.bench_races.TANK_SCALE, 1.0)
        text = open(os.path.join(HERE, 'tankheal_text', 'tank.md')).read()
        self.assertIn('Score = {score_scale} × (', text)
        self.assertEqual(float(tankheal.heal_scale_text()['heal_points'].replace(',', '')), tankheal.bench_races.HEAL_SCALE)
        text = open(os.path.join(HERE, 'tankheal_text', 'heal.md')).read()
        self.assertIn('Score = {heal_points} × damage carried', text)


if __name__ == '__main__':
    unittest.main()
