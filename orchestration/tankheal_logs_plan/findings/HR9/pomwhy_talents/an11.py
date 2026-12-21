import pickle,collections,math,numpy as np
pri=pickle.load(open('pri.pkl','rb'));P=pickle.load(open('P.pkl','rb'))
U=[]
g=collections.defaultdict(lambda:dict(pom=[0,0],direct=[0,0],renew=[0,0],rat=0))
for s in pri:
    k=(s['pre'][0],str(s['dt']),s['crit'])
    for c in('pom','direct','renew'):
        g[k][c][0]+=s[c][0];g[k][c][1]+=s[c][1]
    g[k]['rat']=s['crit']
for k,v in g.items(): v['src']='raw';v['day']=k[1];U.append(v)
for p in P: p['src']='wcl';p['rat']=p['crit'];p['day']='wcl';U.append(p)
U=[u for u in U if u['pom'][0]>=40 and u['direct'][0]+u['renew'][0]>=100]
for u in U: u['ref']=[u['direct'][0]+u['renew'][0],u['direct'][1]+u['renew'][1]]
print('units',len(U),'raw',sum(u['src']=='raw' for u in U))
def ll(pred,units=U):
    t=0
    for u in units:
        n,c=u['pom'];p=min(max(pred(u),1e-4),1-1e-4);t+=c*math.log(p)+(n-c)*math.log(1-p)
    return t
R=lambda u:u['ref'][1]/u['ref'][0]
Dd=lambda u:(u['direct'][1]+0.5)/(u['direct'][0]+1)
for name,base in(('ref',R),('direct',Dd)):
    print('--baseline',name)
    print(' same',round(ll(base)))
    print(' add',max((round(ll(lambda u,a=a:base(u)+a/100)),round(a,1)) for a in np.arange(0,25,.5)))
    print(' mult',max((round(ll(lambda u,k=k:base(u)*k)),round(k,2)) for k in np.arange(1,4,.05)))
    print(' double',round(ll(lambda u:1-(1-base(u))**2)))
    print(' affine a+b*base',max((round(ll(lambda u,a=a,b=b:a+b*base(u))),round(a,2),round(b,2)) for a in np.arange(0,.3,.01) for b in np.arange(0,3,.05)))
print(' const',round(ll(lambda u:0.25)),max((round(ll(lambda u,a=a:a)),a) for a in np.arange(.15,.35,.005)))
# rating based predictors
print(' PoM = a + b*rating/7 :',max((round(ll(lambda u,a=a,b=b:a+b*u['rat']/7/100)),round(a,3),round(b,1)) for a in np.arange(.1,.3,.005) for b in np.arange(-2,6,.25)))
# bootstrap slope of PoM vs ref (WLS on unit rates) 
x=np.array([100*R(u) for u in U]);y=np.array([100*u['pom'][1]/u['pom'][0] for u in U]);w=np.array([u['pom'][0] for u in U],float)
X=np.c_[np.ones_like(x),x];Wm=np.diag(w);b=np.linalg.solve(X.T@Wm@X,X.T@Wm@y);print('WLS PoM~ref',b)
rng=np.random.default_rng(1);bs=[]
for _ in range(2000):
    i=rng.integers(0,len(U),len(U));Xi=X[i];bs.append(np.linalg.solve(Xi.T@np.diag(w[i])@Xi,Xi.T@np.diag(w[i])@y[i])[1])
print('slope boot 95%',np.percentile(bs,[2.5,97.5]),'n units',len(U),'priests',len({u.get('key',(0,0))[1] if 'key' in u else 0 for u in U}))
# same with rating
x2=np.array([u['rat']/7 for u in U]);X2=np.c_[np.ones_like(x2),x2];b2=np.linalg.solve(X2.T@Wm@X2,X2.T@Wm@y);print('PoM~rating% (per 1% gear crit)',b2)
yr=100*np.array([R(u) for u in U]);wr=np.array([u['ref'][0] for u in U],float);b3=np.linalg.solve(X2.T@np.diag(wr)@X2,X2.T@np.diag(wr)@yr);print('ref~rating%',b3)
