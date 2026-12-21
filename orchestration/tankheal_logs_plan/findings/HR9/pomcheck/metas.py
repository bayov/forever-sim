import sys,json,collections; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=45
r=json.load(open('reports2.json'))
by=collections.defaultdict(list)
for x in r: by[x['day']].append(x)
sel=[]
for d,l in sorted(by.items()):
    l=[x for x in l if 2<=(x['endTime']-x['startTime'])/3.6e6<=12]
    l.sort(key=lambda x:-(x['endTime']-x['startTime']))
    sel+=l[:4]
out={}
try:
  for x in sel:
    m=wcl.report_meta(x['code'])
    pri=[a['name'] for a in m['masterData']['actors'] if a['type']=='Player' and a.get('subType')=='Priest']
    kills=[(f['id'],f['encounterID'],f['difficulty'],f['size']) for f in m['fights'] if f.get('encounterID') and f.get('kill')]
    out[x['code']]=dict(day=x['day'],zone=m['zone'],npri=len(pri),kills=kills)
    print(x['code'],x['day'],m['zone'] and m['zone']['name'],len(pri),len(kills))
except Exception as e: print('ERR',e)
json.dump(out,open('metas.json','w')); print(wcl.summary())
