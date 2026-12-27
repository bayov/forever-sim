"""All of a page's icons in one file, icons.css, so the artifact's 512-file limit never comes into play.

Tabs write icons the plain way, as `icons/<name>.jpg`: in an <img src>, in a CSS url(), or as a string in
the JSON data a script draws from. The packer then turns

  - <img src="icons/x.jpg" ...> into <img src="<1x1 transparent gif>" data-ic="x" ...>. icons.css has
    one rule per icon, img[data-ic="x"] { background-image: url(data:image/jpeg;base64,...) }, so each
    icon is in the folder once however many rows show it.
  - url(icons/x.jpg) (the talent tree backgrounds) into the data URI itself, since each is used once.
  - "icons/x.jpg" in script data into "x", for scripts that build <img data-ic> themselves
    (template's icImg()).

The img keeps its width and height attributes, and background-size: cover fills them.
"""
import base64
import hashlib
import re

BLANK = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7'
QUESTION = 'inv_misc_questionmark'

SRC = re.compile(r'src="icons/([^"]+?)\.(jpg|png)"')
URL = re.compile(r'url\((["\']?)icons/([^)"\']+)\1\)')
STR = re.compile(r'(["\'])icons/([^"\']+?)\.(jpg|png)\1')


def data_uri(path):
    ext = path.rsplit('.', 1)[-1]
    mime = 'image/png' if ext == 'png' else 'image/jpeg'
    return f'data:{mime};base64,' + base64.b64encode(open(path, 'rb').read()).decode()


def icon_key(name):
    """A CSS-safe key for an icon name (Wowhead names are [a-z0-9_], numeric ids are fine too)."""
    return name if re.fullmatch(r'[A-Za-z0-9_\-]+', name) else 'h' + hashlib.sha1(name.encode()).hexdigest()[:10]


def pack(ctx, page, tips_json):
    used, missing = {}, []

    def need(name, ext='jpg'):
        if name not in used:
            p = ctx.icon_path(f'{name}.{ext}')
            if not p:
                missing.append(name)
                p = ctx.icon_path(QUESTION + '.jpg')
            used[name] = p
        return icon_key(name)

    def src(m):
        return f'src="{BLANK}" data-ic="{need(m.group(1), m.group(2))}"'

    def url(m):
        p = ctx.icon_path(m.group(2))
        if not p:
            missing.append(m.group(2))
            p = ctx.icon_path(QUESTION + '.jpg')
        return f'url({data_uri(p)})' if p else 'none'

    def string(m):
        return m.group(1) + need(m.group(2), m.group(3)) + m.group(1)

    out = []
    for text in (page, tips_json):
        text = SRC.sub(src, text)
        text = URL.sub(url, text)
        text = STR.sub(string, text)
        out.append(text)
    rules = ['img[data-ic]{background-size:cover;background-repeat:no-repeat}']
    for name in sorted(used):
        if used[name]:
            rules.append(f'img[data-ic="{icon_key(name)}"]{{background-image:url({data_uri(used[name])})}}')
    return out[0], out[1], '\n'.join(rules) + '\n', sorted(used), sorted(set(missing))
