import sys,json,collections; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=int(sys.argv[1])
M=json.load(open('metas.json'))
plan=[a.split(':') for a in sys.argv[2:]]  # code:nfights
rows=json.load(open('rows.json')) if __import__('os').path.exists('rows.json') else []
done={(r['c'],r['f']) for r in rows}
try:
  for code,n in plan:
    m=wcl.report_meta(code)
    names={a['gameID']:a['name'] for a in m['masterData']['abilities']}
    act={a['id']:a for a in m['masterData']['actors']}
    pri={i for i,a in act.items() if a['type']=='Player' and a.get('subType')=='Priest'}
    kills=[k for k in M[code]['kills'] if k[3]>=10]
    for fid,enc,dif,sz in kills[:int(n)]:
      if (code,fid) in done: continue
      E=wcl.events(code,fid,data_type='Healing')
      k=0
      for e in E:
        if e.get('sourceID') in pri and e['type']=='heal':
          rows.append(dict(c=code,f=fid,day=M[code]['day'],p=e['sourceID'],name=act[e['sourceID']]['name'],ab=names.get(e.get('abilityGameID')),tick=bool(e.get('tick')),crit=e.get('hitType')==2,ts=e['timestamp']));k+=1
      print(code,fid,enc,len(E),k,wcl.summary(),flush=True)
except Exception as ex: print('STOP',repr(ex))
json.dump(rows,open('rows.json','w'))
