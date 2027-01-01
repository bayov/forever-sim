"""The build context every tab and step gets: the spec's config and inputs, caches, binaries, fetches.

A tab module (bispage/tabs/<name>.py) has `build(ctx) -> dict(html=, css=, tips=, ranks=)`. A step module
(bispage/steps/<name>.py) has `inputs(ctx) -> list` and `run(ctx, work) -> JSON-able result`, and tabs read
its result with `ctx.step(name)`. A step reruns only when its inputs (files, strings, its own code, the
binaries it names) change, or when --refresh names it.
"""
import hashlib
import html
import importlib
import json
import os
import subprocess
import sys
import time
import urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
TOOL = os.path.dirname(HERE)  # tools/bis_page
REPO = os.path.dirname(os.path.dirname(TOOL))  # forever-sim root
UA = {'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) '
                    'Chrome/124.0 Safari/537.36'}


def esc(s):
    return html.escape(str(s), quote=True)


def as_list(x):
    return x if isinstance(x, list) else [x]


def sha(b):
    return hashlib.sha256(b if isinstance(b, bytes) else str(b).encode()).hexdigest()


def load_spec(name):
    """The spec's config, specs/<name>.json, on top of specs/_defaults.json."""
    d = json.load(open(os.path.join(TOOL, 'specs', '_defaults.json')))
    s = json.load(open(os.path.join(TOOL, 'specs', name + '.json')))
    out = {**d, **s}
    out['name'] = name
    if out.get('presets'):
        out = {**preset_spec(out, out['presets'][0]), 'name': name}
    return out


def preset_spec(spec, p):
    """The spec's config with one of its presets on top (README.md, Presets). An object of
    the preset ("loss", "talents", "bis") adds to the spec's own instead of replacing it."""
    out = dict(spec)
    for k, v in p.items():
        out[k] = {**spec[k], **v} if isinstance(v, dict) and isinstance(spec.get(k), dict) else v
    out['name'] = f'{spec["name"].split("/")[0]}/{p["key"]}'
    return out


class Ctx:
    def __init__(self, spec, cache_root, wow=None, offline=False, refresh=(), reuse=False, jobs=None, log=print):
        self.spec = spec
        self.name = spec['name']
        self.repo = REPO
        self.cache_root = cache_root
        self.cache = os.path.join(cache_root, self.name)
        self.shared = os.path.join(cache_root, 'shared')
        os.makedirs(self.cache, exist_ok=True)
        os.makedirs(self.shared, exist_ok=True)
        self.wow = wow or os.path.expanduser(spec.get('wow_repo', '~/workspaces/wow/deploy'))
        self.offline = offline
        self.refresh = set(refresh)
        self.reuse = reuse
        self.jobs = jobs or os.cpu_count() or 4
        self.log = log
        self.list_path = self.path(spec['list'])
        self.list = json.load(open(self.list_path))
        sp = self.list_path.replace('.bis.json', '.sets.json')
        self.sets_path = sp if os.path.exists(sp) else None
        self.sets = json.load(open(sp)) if self.sets_path else None
        self.effects_path = self.list_path.replace('.bis.json', '.effects.json')
        self.tips, self.ranks = {}, {}
        self.prices = None  # the newest auction scan's prices (ahprice.Prices, build.py fills them in)
        self._db = None
        self._bins = {}
        self._steps = {}
        self._presets = None

    def presets(self):
        """[(preset, its build context)] of a spec with presets, else []. Each has its own list and steps, and
        shares the binaries, the item db and the auction prices."""
        if self._presets is None:
            self._presets = []
            for p in self.spec.get('presets') or []:
                c = Ctx(preset_spec(self.spec, p), self.cache_root, wow=self.wow, offline=self.offline,
                        refresh=self.refresh, reuse=self.reuse, jobs=self.jobs, log=self.log)
                c._db, c._bins, c.prices = self.db, self._bins, self.prices
                if self.prices is not None:
                    self.prices.fix_list(c.list)
                self._presets.append((p, c))
        return self._presets

    # ---------------------------------------------------------------- paths
    def path(self, rel):
        """A repo path from the config (relative to the forever-sim root), or an absolute one."""
        rel = os.path.expanduser(rel)
        return rel if os.path.isabs(rel) else os.path.join(REPO, rel)

    def data(self, *parts):
        """A committed data file of this spec: tools/bis_page/data/<spec>/..."""
        return os.path.join(TOOL, 'data', self.name.split('/')[0], *parts)

    def wow_path(self, rel):
        """A file of the wow repo (BayovCore and its data), for the tabs that read the addon's data."""
        p = os.path.join(self.wow, rel)
        if not os.path.exists(p):
            raise SystemExit(f'needs the wow repo: {p} is missing (pass --wow <wow repo deploy folder>)')
        return p

    @property
    def dur(self):
        return self.list['durations'][0]

    @property
    def use_dur(self):
        """The fight the list valued its uses on (bis_phase0.sh picks it). A tank or healer list has none: its
        uses count inside its boss fights, -use-dur 0."""
        return self.list.get('use_dur', 0)

    # ---------------------------------------------------------------- item data
    @property
    def db(self):
        """forever-sim's item db (assets/database/db.json), items by id."""
        if self._db is None:
            self._db = {i['id']: i for i in json.load(open(self.path('assets/database/db.json')))['items']}
        return self._db

    def fetch(self, url, path, binary=False, tries=3, pause=0.3):
        """url's body, kept at path. None when offline or the fetch fails."""
        if os.path.exists(path):
            return open(path, 'rb' if binary else 'r').read()
        if self.offline:
            return None
        os.makedirs(os.path.dirname(path), exist_ok=True)
        for _ in range(tries):
            try:
                data = urllib.request.urlopen(urllib.request.Request(url, headers=UA), timeout=30).read()
                open(path, 'wb').write(data)
                time.sleep(pause)
                return data if binary else data.decode()
            except Exception as e:  # noqa: BLE001
                err = e
                time.sleep(2)
        self.log(f'WARNING: fetch failed {url}: {err}')
        return None

    def wowhead_item(self, iid):
        """Wowhead Forever's tooltip JSON for an item (name, quality, icon, tooltip), or None."""
        p = os.path.join(self.shared, 'wowhead', 'item', f'{iid}.json')
        t = self.fetch(f'https://nether.wowhead.com/forever/tooltip/item/{iid}?dataEnv=16&locale=0', p)
        try:
            j = json.loads(t) if t else None
        except ValueError:
            return None
        return None if not j or 'error' in j else j

    def wowhead_spell(self, sid):
        p = os.path.join(self.shared, 'wowhead', 'spell', f'{sid}.json')
        t = self.fetch(f'https://nether.wowhead.com/forever/tooltip/spell/{sid}?dataEnv=17&locale=0', p)
        try:
            j = json.loads(t) if t else None
        except ValueError:
            return None
        return None if not j or 'error' in j else j

    def item(self, iid):
        """{'name', 'q', 'icon'} of an item: the sim's db first, Wowhead Forever for items it lacks."""
        iid = int(iid)
        it = self.db.get(iid)
        if it and it.get('icon'):
            return {'name': it['name'], 'q': it.get('quality', 1), 'icon': it['icon']}
        j = self.wowhead_item(iid)
        if j:
            return {'name': j['name'], 'q': j.get('quality', 1), 'icon': j.get('icon') or 'inv_misc_questionmark'}
        return {'name': (it or {}).get('name', f'Item {iid}'), 'q': (it or {}).get('quality', 1),
                'icon': 'inv_misc_questionmark'}

    def icon_path(self, name):
        """The local file of a Wowhead icon (name with or without .jpg), fetched once. None if unavailable."""
        f = name if '.' in name else name + '.jpg'
        p = os.path.join(self.shared, 'icons', f)
        if os.path.exists(p):
            return p
        if f.startswith('tbg_') or not f.endswith('.jpg'):
            return None  # not a zamimg icon: the tab that names it must put it in the cache
        d = self.fetch(f'https://wow.zamimg.com/images/wow/icons/large/{f}', p, binary=True, pause=0.2)
        return p if d else None

    _itemtips = None

    def item_tip(self, iid):
        """The page's tooltip HTML for an item (bispage/itemtips.py)."""
        if self._itemtips is None:
            from bispage import itemtips
            self._itemtips = itemtips.Builder(self)
        return self._itemtips.tip(int(iid))

    # ---------------------------------------------------------------- binaries
    def binary(self, name):
        """A Go binary built from this checkout into the cache (go's build cache makes a rebuild quick)."""
        if name in self._bins:
            return self._bins[name]
        pkg, tags = {'rotopt': ('./tools/rotopt', ['-tags', 'with_db']),
                     'wowsimcli': ('./cmd/wowsimcli/cli_main.go', ['-tags', 'with_db'])}[name]
        out = os.path.join(self.cache_root, 'bin', name)
        os.makedirs(os.path.dirname(out), exist_ok=True)
        self.log(f'go build {pkg} -> {out}')
        subprocess.run(['go', 'build', *tags, '-o', out, pkg], cwd=REPO, check=True)
        self._bins[name] = out
        return out

    # ---------------------------------------------------------------- steps
    def step(self, name):
        if name in self._steps:
            return self._steps[name]
        mod = importlib.import_module(f'bispage.steps.{name}')
        h = hashlib.sha256(open(mod.__file__, 'rb').read())
        for x in mod.inputs(self):
            if isinstance(x, str) and os.path.isfile(x):
                h.update(open(x, 'rb').read())
            else:
                h.update(json.dumps(x, sort_keys=True).encode())
        key = h.hexdigest()
        f = os.path.join(self.cache, 'steps', name + '.json')
        old = json.load(open(f)) if os.path.exists(f) else None
        if old and name not in self.refresh and (old['key'] == key or self.reuse):
            if old['key'] != key:
                self.log(f'step {name}: inputs changed, reusing the cached result (--reuse)')
            self._steps[name] = old['result']
            return old['result']
        work = os.path.join(self.cache, 'work', name)
        os.makedirs(work, exist_ok=True)
        self.log(f'step {name}: running')
        t = time.time()
        res = mod.run(self, work)
        os.makedirs(os.path.dirname(f), exist_ok=True)
        json.dump({'key': key, 'when': time.strftime('%Y-%m-%d %H:%M:%S'), 'result': res}, open(f, 'w'))
        self.log(f'step {name}: done in {time.time() - t:.0f}s')
        self._steps[name] = res
        return res


def run_rotopt(ctx, settings_path, apl_path, iters, extra=(), env=None):
    """rotopt -eval on one request (the user's or the BiS gear), at the list's fight length and use valuation,
    or by a tank list's score (bench.py). Returns (dps or score, stderr-of-mean) or None, plus the full output."""
    import re
    from bispage import bench
    fight = bench.flags(ctx) or ['-durs', str(ctx.dur), '-use-dur', str(ctx.use_dur)]
    o = subprocess.run([ctx.binary('rotopt'), '-apl', apl_path, '-settings', settings_path, *fight,
                        '-eval', '-iters', str(iters), '-confirm-iters', str(iters), '-use-iters', '20000', *extra], capture_output=True, text=True, cwd=REPO,
                       env={**os.environ, **env} if env else None)
    out = o.stdout + o.stderr
    m = re.search(r'\]s: (-?[\d.]+)\(([\d.]+)\)', out)
    return (float(m.group(1)), float(m.group(2))) if m else None, out


def import_repo_tool(rel_dir, module):
    """Imports a Python tool module of the repo (tools/sources/wago.py and the like)."""
    p = os.path.join(REPO, rel_dir)
    if p not in sys.path:
        sys.path.insert(0, p)
    return importlib.import_module(module)
