#!/usr/bin/env python3
"""Builds a spec's BiS page (the "Enhancement Phase 1 BiS" artifact) into an upload folder.

    python3 tools/bis_page/build.py --spec enhancement_shaman --out tmp/bis_page/out/enhancement_shaman

See tools/bis_page/README.md for what it needs and how long it takes.
"""
import argparse
import json
import os
import sys
import time

TOOL = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, TOOL)

from bispage import ahprice, core, gamegear, page  # noqa: E402


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--spec', default='enhancement_shaman', help='a specs/<name>.json')
    ap.add_argument('--out', help='upload folder (default tmp/bis_page/out/<spec>)')
    ap.add_argument('--cache', default=os.path.join(core.REPO, 'tmp', 'bis_page'),
                    help='cache folder for sims, fetches and binaries (default tmp/bis_page)')
    ap.add_argument('--wow', help='the wow repo deploy folder, for BayovCore data (default from the spec)')
    ap.add_argument('--refresh', default='', help='comma list of steps to rerun even when cached, or "all"')
    ap.add_argument('--reuse', action='store_true',
                    help='use cached step results even when their inputs changed (quick layout work)')
    ap.add_argument('--offline', action='store_true', help='no network: fetches use the cache only')
    ap.add_argument('--tabs', default='', help='comma list of tab ids to build (default all)')
    ap.add_argument('--live-files', help="the live artifact's file list (JSON list or one path a line), "
                                         'for the manifest of files to remove')
    ap.add_argument('--jobs', type=int, help='parallel sims (default all cores)')
    ap.add_argument('--gear-from-game', nargs='?', const=gamegear.DEFAULT_GAME, metavar='DIR',
                    help="read the user's newest worn gear, bags and bank from BayovCore's SavedVariables in the "
                         f'game folder (read-only, default {gamegear.DEFAULT_GAME}) instead of the committed export. '
                         'The swap sims rerun on the new gear')
    ap.add_argument('--gear-from-snapshot', nargs='?', const='', metavar='FILE',
                    help="the same, from the wow repo's game snapshot (default <wow>/bayovui/data/game_snapshot/<guid>.json), "
                         'for a cloud session. Note prices come from its ah_prices.json')
    a = ap.parse_args()

    spec = core.load_spec(a.spec)
    refresh = a.refresh.split(',') if a.refresh else []
    if refresh == ['all']:
        refresh = [f[:-3] for f in os.listdir(os.path.join(TOOL, 'bispage', 'steps')) if f.endswith('.py') and f != '__init__.py']
    t0 = time.time()
    ctx = core.Ctx(spec, a.cache, wow=a.wow, offline=a.offline, refresh=refresh, reuse=a.reuse, jobs=a.jobs)
    # A page without My gear (no `player` in its config) only takes the snapshot's prices.
    want = a.gear_from_snapshot is not None
    snap = gamegear.snapshot_path(ctx, a.gear_from_snapshot or None) if want and spec.get('player') else None
    snap_dir = (os.path.dirname(snap) if snap else os.path.join(ctx.wow, gamegear.SNAPSHOT)) if want else None
    # The newest auction scan's prices go into the list's notes (and the Plan's auction house prices): the
    # game folder's scans, or the snapshot's ah_prices.json in a session without the game folder. Without
    # either, or for an item without a scan, the notes keep their own.
    if snap_dir and not a.gear_from_game:
        ctx.prices = ahprice.Prices.from_snapshot(os.path.join(snap_dir, 'ah_prices.json'), core.REPO)
    else:
        ctx.prices = ahprice.Prices.load(a.gear_from_game or gamegear.DEFAULT_GAME, core.REPO)
    ctx.prices.fix_list(ctx.list)
    if len(ctx.prices):
        ctx.log(f'auction prices: {len(ctx.prices)} items scanned, {len(ctx.prices.summary())} note prices changed')
        ctx.prices.report(log=lambda s: ctx.log('  ' + s))
    else:
        ctx.log('no auction scans, notes keep their prices')
    if a.gear_from_game:
        gamegear.apply(ctx, gamegear.load(ctx, a.gear_from_game))
    elif snap:
        gamegear.apply(ctx, gamegear.load_snapshot(ctx, snap))
    tabs = page.build_tabs(ctx, only=set(a.tabs.split(',')) if a.tabs else None)
    html, tips = page.assemble(ctx, tabs)
    live = None
    if a.live_files:
        txt = open(a.live_files).read()
        try:
            live = json.loads(txt)
            if isinstance(live, dict):
                live = [f['path'] if isinstance(f, dict) else f for f in live.get('files', [])]
            live = [f['path'] if isinstance(f, dict) else f for f in live]
        except ValueError:
            live = [ln.strip() for ln in txt.splitlines() if ln.strip()]
    out = a.out or os.path.join(a.cache, 'out', a.spec)
    man = page.write(ctx, out, html, tips, live)
    print(f'wrote {out}: {", ".join(man["files"])} ({man["icons"]} icons in icons.css) in {time.time() - t0:.0f}s')
    if man['missing_icons']:
        print('icons not found (drawn as a question mark):', ', '.join(man['missing_icons']))
    if 'remove' in man:
        print(f'manifest: remove {len(man["remove"])} live files, add {man["add"]}')


if __name__ == '__main__':
    main()
