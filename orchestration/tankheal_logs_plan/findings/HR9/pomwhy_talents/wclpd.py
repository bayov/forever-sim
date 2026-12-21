import sys,json,collections; sys.path.insert(0,'/home/user/forever-sim/tools/warcraftlogs')
import wcl; wcl.SITE='forever'; wcl.BUDGET=int(sys.argv[1])
rows=json.load(open('/tmp/claude-0/s/770519810663/scratchpad/pomcheck/rows.json'))
# per report: fight with most priests having PoM heals
cnt=collections.defaultdict(lambda:collections.defaultdict(set))
for r in rows:
    if r['ab']=='Prayer of Mending': cnt[r['c']][r['f']].add(r['name'])
out={}
try:
  for code in list(cnt)[:int(sys.argv[2])]:
    f=max(cnt[code],key=lambda k:len(cnt[code][k]))
    d=wcl.query('query($code:String!,$f:[Int]){reportData{report(code:$code){playerDetails(fightIDs:$f)}}}',{'code':code,'f':[f]})
    out[code]=(f,d)
    print(code,f,len(cnt[code][f]),wcl.summary(),flush=True)
except Exception as e: print('STOP',repr(e))
json.dump(out,open('pd.json','w'))
