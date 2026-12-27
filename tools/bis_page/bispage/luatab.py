"""A small reader for the Lua table literals in BayovCore's generated data files (no Lua on this box)."""
import re

_TOK = re.compile(r'''\s+|--\[\[.*?\]\]|--[^\n]*|(\[\[.*?\]\])|("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')|(-?\d+(?:\.\d+)?(?:[eE][-+]?\d+)?)|([A-Za-z_][A-Za-z0-9_]*)|([{}\[\]=,;])''', re.S)


def _tokens(s):
    pos, out = 0, []
    while pos < len(s):
        m = _TOK.match(s, pos)
        if not m:
            break  # past the table: code we don't need
        pos = m.end()
        ls, st, num, name, p = m.groups()
        if ls is not None:
            out.append(('s', ls[2:-2]))
        elif st is not None:
            out.append(('s', bytes(st[1:-1], 'utf-8').decode('unicode_escape').encode('latin-1').decode('utf-8')))
        elif num is not None:
            out.append(('n', float(num) if ('.' in num or 'e' in num.lower()) else int(num)))
        elif name is not None:
            out.append(('k', name))
        elif p is not None:
            out.append(('p', p))
    return out


def parse(s):
    """Parses one Lua value (a table literal). Tables with only positional items become lists."""
    toks = _tokens(s)
    i = 0

    def val():
        nonlocal i
        t, v = toks[i]
        if t == 'p' and v == '{':
            return table()
        i += 1
        if t == 'k':
            return {'true': True, 'false': False, 'nil': None}.get(v, v)
        return v

    def table():
        nonlocal i
        i += 1
        arr, d = [], {}
        while not (toks[i] == ('p', '}')):
            t, v = toks[i]
            if t == 'p' and v == '[':
                i += 1
                k = val()
                i += 2  # ] =
                d[k] = val()
            elif t == 'k' and toks[i + 1] == ('p', '='):
                i += 2
                d[v] = val()
            else:
                arr.append(val())
            if toks[i][0] == 'p' and toks[i][1] in ',;':
                i += 1
        i += 1
        if not d:
            return arr
        for n, x in enumerate(arr, 1):
            d[n] = x
        return d

    return val()


def parse_assign(path, name):
    """The table assigned to `name` in a Lua file."""
    src = open(path, encoding='utf-8').read()
    a = src.index(name + ' = {') + len(name) + 3
    return parse(src[a:])
