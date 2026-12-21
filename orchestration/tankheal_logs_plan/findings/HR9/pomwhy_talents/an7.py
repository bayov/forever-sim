import pickle,collections,math,pandas as pd,os
pri=pickle.load(open('pri.pkl','rb'))
D=os.path.expanduser('~/.cache/wow-data/wago/1.60.1.71346/')
S=pd.read_csv(D+'ItemSet.csv');SS=pd.read_csv(D+'ItemSetSpell.csv')
item2set=collections.defaultdict(set)
for _,r in S.iterrows():
    for j in range(17):
        i=r['ItemID_%d'%j]
        if i: item2set[i].add(r['ID'])
setname=dict(zip(S.ID,S.Name_lang))
def gap(g):
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g);rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    if not pn: return None
    p=pc/pn;r=rc/rn;return pn,round(100*p,1),round(100*r,1),round(100*(p-r),1),round(196*math.sqrt(p*(1-p)/pn+r*(1-r)/rn),1)
for s in pri:
    c=collections.Counter()
    for i in s['items']:
        for st in item2set.get(i,()): c[st]+=1
    s['sets']=c
allsets=collections.Counter(st for s in pri for st in s['sets'])
for st,k in allsets.most_common(25):
    thr=sorted(set(SS[SS.ItemSetID==st].Threshold))
    for t in thr:
        w=[s for s in pri if s['sets'][st]>=t]; wo=[s for s in pri if s['sets'][st]<t]
        gw=len({s['pre'][0] for s in w})
        if w and wo and gw>=2: print(st,setname[st],'>=%d'%t,'priests',gw,'with',gap(w),'without',gap(wo))
print('----- Virtuous etc per segment (priest,date,rating,sets,pom,ref)')
rows=[]
for s in pri:
    if s['pom'][0]<40: continue
    rows.append((str(s['dt']),s['pre'][0][-6:],s['crit'],{setname[k][:14]:v for k,v in s['sets'].items()},s['pom'],s['ref']))
for r in sorted(rows,key=lambda r:(r[0],r[1])):
    if r[0]>='2026-12-04': print(r)
