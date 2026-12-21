import json,collections,pickle
rows=json.load(open('/tmp/claude-0/s/770519810663/scratchpad/pomcheck/rows.json'));ci=json.load(open('ci.json'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
info={}
for x in ci:
    t={nm.get(e,e):r for n,e,r in x['tt']}
    info.setdefault((x['c'],x['name']),(x['int']/59.5+x['crit']/7+t.get('Holy Specialization',0))/100)
D={'Flash Heal','Flash Heal (Rank 1)','Greater Heal','Greater Heal (Rank 4)','Heal','Lesser Heal'}
agg=collections.defaultdict(lambda:[0,0,0.0])
for r in rows:
    k=(r['c'],r['name'])
    if k not in info or r['tick']: continue
    ab=r['ab']
    g='direct' if (ab.split(' (')[0] in('Flash Heal','Greater Heal','Heal','Lesser Heal')) else {'Prayer of Mending':'PoM','Prayer of Healing':'PoH','Penance':'Penance'}.get(ab)
    if not g: continue
    a=agg[g];a[0]+=1;a[1]+=r['crit'];a[2]+=info[k]
for g,a in agg.items(): print(g,a[0],'obs %.1f sheet %.1f diff %+.1f'%(100*a[1]/a[0],100*a[2]/a[0],100*(a[1]-a[2])/a[0]))
