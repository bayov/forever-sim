import json,collections,math,pickle,numpy as np
rows=json.load(open('/tmp/claude-0/s/770519810663/scratchpad/pomcheck/rows.json'))
ci=json.load(open('ci.json'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
info={}
for x in ci: info.setdefault((x['c'],x['name']),x)
EXC={'Vampiric Embrace','Devouring Plague','Devouring Plague (Rank 6)','Touch of the Grave','Holy Binding','Prayer of Mending'}
agg=collections.defaultdict(lambda:dict(pom=[0,0],direct=[0,0],renew=[0,0]))
for r in rows:
    a=agg[(r['c'],r['name'])]
    ab=r['ab']
    if ab=='Prayer of Mending': k='pom'
    elif ab in EXC: continue
    elif r['tick'] or ab.startswith('Renew'): k='renew'
    else: k='direct'
    if ab.startswith('Renew') and not r['tick']: continue
    a[k][0]+=1;a[k][1]+=r['crit']
P=[]
for key,a in agg.items():
    if a['pom'][0]==0 or key not in info: continue
    x=info[key]; t={nm.get(e,e):r for n,e,r in x['tt']}
    P.append(dict(key=key,crit=x['crit'],t=t,spec=x['spec'],**a,ref=[a['direct'][0]+a['renew'][0],a['direct'][1]+a['renew'][1]]))
print('priest-reports',len(P),'priests',len({p['key'][1] for p in P}),'pom n',sum(p['pom'][0] for p in P))
def rate(g):
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g);rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    dn=sum(s['direct'][0] for s in g);dc=sum(s['direct'][1] for s in g)
    if not pn or not rn: return None
    p=pc/pn;r=rc/rn
    return dict(pn=pn,pom=round(100*p,1),rn=rn,ref=round(100*r,1),dir=round(100*dc/max(dn,1),1),dn=dn,gap=round(100*(p-r),1),ci=round(196*math.sqrt(p*(1-p)/pn+r*(1-r)/rn),1))
print('ALL',rate(P))
for T in ['Holy Specialization','Twin Disciplines','Divine Fury','Spiritual Guidance','Inner Focus','Holy Reach','Improved Renew','Holy Binding','Mental Agility','Twilight Focus','Spirit Tap','Penance','Holy Nova','Searing Light','Silent Resolve','Improved Power Word: Shield','Soul Warding','Wand Specialization','Spiritual Healing','Improved Healing','Inspiration','Meditation','Mental Strength','Litany of Light']:
    out=[]
    for r in range(6):
        g=[p for p in P if p['t'].get(T,0)==r]
        x=rate(g)
        if x and x['pn']>=40: out.append((r,len(g),x['pn'],x['pom'],x['ref'],x['gap'],x['ci']))
    print(T,out)
print('by spec');
for sp in sorted({p['spec'] for p in P}):
    print(sp,rate([p for p in P if p['spec']==sp]))
for c in sorted({p['crit'] for p in P}):
    print('rating',c,rate([p for p in P if p['crit']==c]))
pickle.dump(P,open('P.pkl','wb'))
