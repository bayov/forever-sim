#!/usr/bin/env python3
"""req_apl.py: a request's rotation is the APL file its meta names (meta `apl`, ui/<spec>/apls/<apl>.apl.json), so the
two can't drift apart. Its talents are one of the talent presets of its class (ui/*<class>/presets.ts), for the same
reason.

  python3 tools/dps_report/req_apl.py sync [--talents T] <id>...   copy each request's APL file into req/<id>.json as its
                                                                   rotation (and T as its talents, request and meta)
  python3 tools/dps_report/req_apl.py check                        list the requests whose rotation is not their APL file, or whose talents
                                                                   aren't a preset of their class

Run from the repository root. The class preset scripts call `sync` after writing an APL (tools/rotopt/warrior_presets.sh),
and tests/test_req_apl.py runs `check`.
"""
import glob, json, os, re, sys

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, '..', '..'))
REQ = os.path.join(HERE, 'req')

# Requests whose rotation differed from their APL file when this check came in (2026-12-30), left for their class's
# own pass: drop an id once its request is synced.
KNOWN_DRIFT = {
    'druid__balance', 'druid__feral-cat', 'druid__feral-cat-duty-ff', 'priest__shadow', 'priest__shadow-holy',
    'shaman__elemental-level60',
}


# Requests whose talents are in no presets.ts of their class, each with why.
KNOWN_TALENT_DRIFT = {
    # The request is 2.2 DPS over the Enh Mana Tide preset but ends the fight with less mana (2258 against 2413 on
    # average, 2026-12-31), and the ruling of 2026-12-07 says not to take that on DPS alone: the user's call.
    'shaman__enhancement-mana-tide',
}


def preset_talents(cls):
    """The talent strings in the presets.ts of every spec of the class (ui/hunter, ui/elemental_shaman, ...)."""
    name, found = cls.lower(), set()
    for path in glob.glob(os.path.join(ROOT, 'ui', '*', 'presets.ts')):
        spec = os.path.basename(os.path.dirname(path))
        if spec == name or spec.endswith('_' + name):
            with open(path) as f:
                found.update(re.findall(r"talentsString:\s*['\"]([0-9-]+)['\"]", f.read()))
    return found


def apl_path(meta):
    hits = glob.glob(os.path.join(ROOT, 'ui', '*', 'apls', meta.get('apl', '') + '.apl.json')) if meta.get('apl') else []
    return hits[0] if len(hits) == 1 else None


def load(path):
    with open(path) as f:
        return json.load(f)


def dump(path, data):
    with open(path, 'w') as f:
        f.write(json.dumps(data, indent=2, ensure_ascii=False) + '\n')


def player(req):
    return req['raid']['parties'][0]['players'][0]


def sync(ids, talents=None):
    for rid in ids:
        meta_path, req_path = os.path.join(REQ, rid + '.meta.json'), os.path.join(REQ, rid + '.json')
        meta = load(meta_path)
        path = apl_path(meta)
        if not path:
            sys.exit(f'{rid}: no APL file for meta apl {meta.get("apl")!r}')
        req = load(req_path)
        player(req)['rotation'] = load(path)
        if talents:
            player(req)['talentsString'] = talents
            if meta.get('talents') != talents:
                meta['talents'] = talents
                dump(meta_path, meta)
        dump(req_path, req)
        print(f'{rid}: rotation from {os.path.relpath(path, ROOT)}' + (f', talents {talents}' if talents else ''))


def check():
    """The ids whose rotation is not their APL file, or whose meta talents aren't the request's (KNOWN_DRIFT left
    out of both), and the ids whose talents no preset of their class has (KNOWN_TALENT_DRIFT left out)."""
    bad = []
    for meta_path in sorted(glob.glob(os.path.join(REQ, '*.meta.json'))):
        meta = load(meta_path)
        rid = meta['id']
        path = apl_path(meta)
        pl = player(load(os.path.join(REQ, rid + '.json')))
        talents = pl.get('talentsString')
        if rid not in KNOWN_TALENT_DRIFT and talents not in preset_talents(meta['class']):
            bad.append(f'{rid}: talents {talents} are in no {meta["class"]} presets.ts')
        if rid in KNOWN_DRIFT or not path:
            continue
        if pl.get('rotation') != load(path):
            bad.append(f'{rid}: rotation is not {os.path.relpath(path, ROOT)}')
        elif meta.get('talents') and meta['talents'] != pl.get('talentsString'):
            bad.append(f'{rid}: meta talents {meta["talents"]} but the request has {pl.get("talentsString")}')
    return bad


if __name__ == '__main__':
    args = sys.argv[1:]
    if args[:1] == ['check']:
        bad = check()
        print('\n'.join(bad) or 'every request plays its APL file')
        sys.exit(1 if bad else 0)
    if args[:1] == ['sync']:
        args, talents = args[1:], None
        if args[:1] == ['--talents']:
            talents, args = args[1], args[2:]
        if not args:
            sys.exit(__doc__)
        sync(args, talents)
        sys.exit(0)
    sys.exit(__doc__)
