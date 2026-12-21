import sys,json; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=60
plan=json.load(open('plan.json'));out=[]
try:
  for c,fs in plan:
    m=wcl.report_meta(c); act={a['id']:a['name'] for a in m['masterData']['actors']}
    for f in fs:
        for e in wcl.events(c,f,data_type='CombatantInfo'):
            if 'talentTree' in e and e.get('critSpell') is not None:
                out.append(dict(c=c,f=f,name=act.get(e['sourceID']),crit=e['critSpell'],spec=e.get('specID'),tt=[(t['nodeID'],t['id'],t['rank']) for t in e['talentTree']],gear=[g['id'] for g in e['gear']],int=e['intellect']))
        print(c,f,wcl.summary(),flush=True)
except Exception as ex: print('STOP',repr(ex))
json.dump(out,open('ci.json','w'))
