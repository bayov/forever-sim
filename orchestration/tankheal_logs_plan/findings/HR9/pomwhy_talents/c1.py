import pickle,collections,math
ws=pickle.load(open('ws.pkl','rb'));segs=pickle.load(open('segs.pkl','rb'))
names=pickle.load(open('names.pkl','rb'));nm={e:v[1] for (n,e),v in names.items()}
info={}
for k,s in segs.items():
    if not any(n==105844 or e==130573 for n,e,r in s['tal']): continue
    rh=next((r for n,e,r in s['tal'] if e==130564),0)
    hs=next((r for n,e,r in s['tal'] if e==137847),0)
    info[k]=dict(rh=rh,sheet=(int(s['pre'][5])/59.5+int(s['pre'][10])/7+hs)/100)
D={'Flash Heal','Greater Heal','Heal','Lesser Heal'}
grp=lambda sp:'direct' if sp in D else {'Prayer of Mending':'PoM','Prayer of Healing':'PoH','Penance':'Penance'}.get(sp)
A=collections.defaultdict(lambda:[0,0,0.0])
for (seg,sp,w),v in ws.items():
    g=grp(sp)
    if not g or seg not in info: continue
    i=info[seg]
    for key in ((g,'RH%d'%i['rh'],'WS%d'%w),(g,'RH%d'%i['rh'],'any'),(g,'all','WS%d'%w)):
        a=A[key];a[0]+=v[0];a[1]+=v[1];a[2]+=v[0]*i['sheet']
for k in sorted(A):
    a=A[k]
    if a[0]>=30: print(k,a[0],'obs %.1f sheet %.1f diff %+.1f'%(100*a[1]/a[0],100*a[2]/a[0],100*(a[1]-a[2])/a[0]))
