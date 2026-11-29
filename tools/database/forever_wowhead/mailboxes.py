#!/usr/bin/env python3
# /// script
# dependencies = ["curl_cffi", "websocket-client"]
# ///
# Scrape where every mailbox stands in Forever into
# assets/db_inputs/forever_wowhead_mailboxes.json.
#
# The sim doesn't read this. bayovui's pathing.py does, so BayovCore's /go mail walks to the
# nearest mailbox. QuestieDB only has Classic Era's mailboxes, and Questie's own list keeps
# 62 of them. Forever added many more: Stormwind and Orgrimmar have mailboxes with ids from
# 658000 and up, which wowhead's Forever database lists and QuestieDB leaves out.
#
# A mailbox is a world object of type 19 (GAMEOBJECT_TYPE_MAILBOX). Wowhead's search for
# "Mailbox" lists every such object with its type, and each object's own page has a map with
# every spot wowhead saw it at (g_mapperData). One object id often stands in more than one
# town, and wowhead may show one mailbox as a few spots a couple of yards apart. bayovui
# merges those, so we keep every spot as wowhead has it.
#
# That's about 120 pages, so a run takes about 25 minutes at wowhead.py's pace. Every page
# is cached, so a run that stops picks up where it left off.
#
#   uv run tools/database/forever_wowhead/mailboxes.py
#
# Output: { "meta": {...}, "objects": { id: { "name", "spots": [ { "map": uiMap id,
#   "area": zone area id, "x", "y" } ] } } }, x and y in 0 to 100 on that map, as wowhead
# draws them.
import json, os, re, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from wowhead import Wowhead, mapper  # noqa: E402
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../sources'))
from meta import meta  # noqa: E402

OUT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../../assets/db_inputs/forever_wowhead_mailboxes.json')
SEARCH = 'forever/search?q=Mailbox'
# GAMEOBJECT_TYPE_MAILBOX, the "type" of a search result row.
MAILBOX_TYPE = 19
# A search row of an object, like {"id":32349,"location":[1537,1519,44,-1],"name":"Mailbox","type":19}.
ROW = re.compile(r'"id":(\d+),"location":\[[^\]]*\],"name":"((?:[^"\\]|\\.)*)","type":(\d+)')


def main():
    w = Wowhead()
    html = w.page(SEARCH, days=1)
    if not html:
        sys.exit('wowhead has no search page for Mailbox')
    found = {}
    for m in ROW.finditer(html):
        if int(m.group(3)) == MAILBOX_TYPE:
            found[int(m.group(1))] = json.loads('"%s"' % m.group(2))
    if not found:
        sys.exit('the Mailbox search listed no mailbox objects, so its page format changed')
    print('%d mailbox objects' % len(found), file=sys.stderr)

    objects, empty = {}, 0
    for n, (oid, name) in enumerate(sorted(found.items()), 1):
        page = w.page('forever/object=%d' % oid)
        spots = []
        for area, pins in sorted(mapper(page or '').items()):
            for pin in pins:
                for x, y in pin.get('coords') or ():
                    spots.append({'map': pin.get('uiMapId'), 'area': int(area), 'x': x, 'y': y})
        if not spots:
            empty += 1
        objects[str(oid)] = {'name': name, 'spots': spots}
        if n % 20 == 0:
            print('%d/%d pages' % (n, len(found)), file=sys.stderr)

    out = {'meta': meta('www.wowhead.com/forever', 'tools/database/forever_wowhead/mailboxes.py', dataEnv=16),
           'objects': objects}
    with open(OUT + '.part', 'w', encoding='utf-8') as f:
        json.dump(out, f, indent=1, sort_keys=True)
        f.write('\n')
    os.replace(OUT + '.part', OUT)
    print('%d mailbox objects, %d spots, %d with no spot on wowhead\'s map'
          % (len(objects), sum(len(o['spots']) for o in objects.values()), empty), file=sys.stderr)


if __name__ == '__main__':
    main()
