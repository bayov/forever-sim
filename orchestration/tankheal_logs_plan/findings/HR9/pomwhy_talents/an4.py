import pickle,collections,math,numpy as np
pri=pickle.load(open('pri.pkl','rb'))
byg=collections.defaultdict(lambda:dict(pom=[0,0],direct=[0,0],renew=[0,0],ref=[0,0],rat=set(),d=set()))
for s in pri:
    v=byg[s['pre'][0]]
    for k in('pom','direct','renew','ref'):
        v[k][0]+=s[k][0];v[k][1]+=s[k][1]
    v['rat'].add(s['crit']);v['d'].add(s['dt'])
rows=[]
for g,v in byg.items():
    if v['pom'][0]<30: continue
    rows.append((g[-6:],v))
rows.sort(key=lambda x:-x[1]['pom'][0])
r_=lambda a:100*a[1]/max(a[0],1)
print('guid n_pom pom% | direct% renew% ref% | rating')
for g,v in rows:
    print(g,v['pom'][0],round(r_(v['pom']),1),'|',v['direct'][0],round(r_(v['direct']),1),v['renew'][0],round(r_(v['renew']),1),round(r_(v['ref']),1),'|',sorted(v['rat']),min(v['d']),max(v['d']))
# model log-lik
def ll(pred):
    t=0
    for g,v in rows:
        n,c=v['pom'];p=min(max(pred(v),1e-4),1-1e-4)
        t+=c*math.log(p)+(n-c)*math.log(1-p)
    return t
refp=lambda v:v['ref'][1]/v['ref'][0]
print('LL same',ll(refp))
best=max(((ll(lambda v,a=a:refp(v)+a/100),a) for a in np.arange(0,20,0.5)));print('additive',best)
best=max(((ll(lambda v,k=k:refp(v)*k),k) for k in np.arange(1,3,0.05)));print('mult',best)
print('double roll',ll(lambda v:1-(1-refp(v))**2))
print('const',ll(lambda v:sum(x[1]['pom'][1] for x in rows)/sum(x[1]['pom'][0] for x in rows)))
# add+slope
best=max(((ll(lambda v,a=a,b=b:a+b*refp(v)),(a,b)) for a in np.arange(0,0.3,0.01) for b in np.arange(0,2.5,0.05)));print('affine',best)
