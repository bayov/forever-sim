import json,collections,math,pickle
rows=json.load(open('/tmp/claude-0/s/770519810663/scratchpad/pomcheck/rows.json'))
ci=json.load(open('ci.json'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
print(collections.Counter(r['ab'] for r in rows).most_common(14))
info={}
for x in ci:
    info.setdefault((x['c'],x['name']),x)
print(len(info),sorted({(k[1],v['crit'],v['spec']) for k,v in info.items()},key=lambda t:t[0]))
