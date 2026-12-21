import pickle,collections,math,re
res=pickle.load(open('spells.pkl','rb'));pri=pickle.load(open('pri.pkl','rb'))
S={ (s['pre'][0],k):s for k,s in pickle.load(open('segs.pkl','rb')).items()}
prikeys={(s['pre'][0],kk) for kk,s in pickle.load(open('segs.pkl','rb')).items() if s['pom'][0]>0 for s in [s]}
segs=pickle.load(open('segs.pkl','rb'))
pk={k for k,s in segs.items() if s['pom'][0]>0}
agg=collections.defaultdict(lambda:[0,0])
for (seg,name,iff,slf),v in res.items():
    if seg not in pk: continue
    agg[name][0]+=v[0];agg[name][1]+=v[1]
for n,v in sorted(agg.items(),key=lambda x:-x[1][0])[:25]: print(n,v,round(100*v[1]/v[0],1))
