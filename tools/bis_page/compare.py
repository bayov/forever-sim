#!/usr/bin/env python3
"""Compares a built page with another copy (the live artifact's index.html and tips.json), tab by tab.

    python3 tools/bis_page/compare.py LIVE_DIR OUT_DIR [--tab bis] [--show 20] [--icons DIR ...]

Whitespace and the way icons are embedded (icons/x.jpg, an inline data URI, or icons.css's data-ic) are
normalized away, so only real differences show: per section the count of differing lines and the first
--show of them, then the tooltips (tips.json) that the section uses and that differ.
"""
import argparse
import base64
import difflib
import hashlib
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))


def icon_hashes(dirs):
    """{sha1 of the image bytes: icon name} over the icon folders."""
    out = {}
    for d in dirs:
        if os.path.isdir(d):
            for f in os.listdir(d):
                out.setdefault(hashlib.sha1(open(os.path.join(d, f), 'rb').read()).hexdigest(), f.rsplit('.', 1)[0])
    return out


def normalize(text, hashes, css_icons):
    def data(m):
        h = hashlib.sha1(base64.b64decode(m.group(1))).hexdigest()
        return 'icon:' + hashes.get(h, 'data-' + h[:8])

    text = re.sub(r'src="data:image/gif;base64,[^"]*" data-ic="([^"]+)"', lambda m: f'src="icon:{css_icons.get(m.group(1), m.group(1))}"', text)
    text = re.sub(r'data:image/(?:jpeg|png);base64,([A-Za-z0-9+/=]+)', data, text)
    text = re.sub(r'icons/([^"\')]+?)\.(?:jpg|png)', r'icon:\1', text)
    text = re.sub(r'"icon:([^"]+)"', r'"icon:\1"', text)
    text = re.sub(r'\s+', ' ', text)
    return text


def lines(text):
    return [x.strip() for x in re.sub(r'>\s*<', '>\n<', text).split('\n') if x.strip()]


def sections(page):
    out = {}
    for m in re.finditer(r'<section id="([^"]+)"', page):
        out[m.group(1)] = page[m.start():page.index('</section>', m.start()) + 10]
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('live')
    ap.add_argument('out')
    ap.add_argument('--tab', action='append')
    ap.add_argument('--show', type=int, default=15)
    ap.add_argument('--icons', action='append', default=[os.path.join(REPO, 'tmp', 'bis_page', 'shared', 'icons')])
    a = ap.parse_args()
    hashes = icon_hashes(a.icons)
    css_icons = {}
    cp = os.path.join(a.out, 'icons.css')
    if os.path.exists(cp):
        for m in re.finditer(r'img\[data-ic="([^"]+)"\]\{background-image:url\(data:image/\w+;base64,([^)]+)\)', open(cp).read()):
            css_icons[m.group(1)] = hashes.get(hashlib.sha1(base64.b64decode(m.group(2))).hexdigest(), m.group(1))
    pl, po = (open(os.path.join(d, 'index.html')).read() for d in (a.live, a.out))
    tl, to = (json.load(open(os.path.join(d, 'tips.json'))) for d in (a.live, a.out))
    sl, so = sections(pl), sections(po)
    for sid in a.tab or list(dict.fromkeys(list(sl) + list(so))):
        if sid not in sl or sid not in so:
            print(f'== {sid}: only in {"live" if sid in sl else "out"}')
            continue
        x, y = (lines(normalize(s[sid], hashes, css_icons)) for s in (sl, so))
        d = [ln for ln in difflib.unified_diff(x, y, 'live', 'out', lineterm='', n=0) if not ln.startswith(('---', '+++', '@@'))]
        print(f'== {sid}: {len(x)} live lines, {len(y)} out lines, {len(d)} differing')
        for ln in d[:a.show]:
            print('  ' + ln[:240])
        refs = set(re.findall(r'data-tip="([^"]+)"', sl[sid] + so[sid]))
        tk = {r.split('|')[0] for r in refs}
        rk = {k for r in refs if '|' in r for k in (r.split('|')[1], r.split('|')[1] + ':under', r.split('|')[1] + ':over')}
        for name, keys in (('tips', tk), ('ranks', rk)):
            ks = [k for k in sorted(keys) if k in tl[name] or k in to[name]]
            bad = [k for k in ks if normalize(tl[name].get(k, ''), hashes, css_icons) != normalize(to[name].get(k, ''), hashes, css_icons)]
            miss = [k for k in bad if k not in to[name]]
            print(f'   {name}: {len(ks)} used, {len(bad)} differ ({len(miss)} missing in out){": " + ", ".join(bad[:12]) if bad else ""}')
    hl, ho = (normalize(p[:p.index('<section')], hashes, css_icons) for p in (pl, po))
    dh = [ln for ln in difflib.unified_diff(lines(hl), lines(ho), lineterm='', n=0) if not ln.startswith(('---', '+++', '@@'))]
    print(f'== page head and header: {len(dh)} differing lines')
    for ln in dh[:a.show]:
        print('  ' + ln[:240])


if __name__ == '__main__':
    main()
