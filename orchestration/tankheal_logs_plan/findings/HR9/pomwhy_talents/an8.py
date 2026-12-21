import pickle,collections
pri=pickle.load(open('pri.pkl','rb'))
d=collections.defaultdict(lambda:dict(pom=[0,0],direct=[0,0],renew=[0,0],dates=set(),sets=None))
for s in pri:
    if s['pre'][0].endswith('43C279'):
        k=(s['crit'],tuple(sorted(s['t'].items()))[0:0], str(s['dt']) if s['crit']==28 else 'other')
        for c in('pom','direct','renew'):
            d[k][c][0]+=s[c][0];d[k][c][1]+=s[c][1]
        d[k]['dates'].add(str(s['dt']))
for k,v in d.items():
    f=lambda a:'%d/%d=%.1f%%'%(a[1],a[0],100*a[1]/max(a[0],1))
    print(k[0],k[2],sorted(v['dates'])[:3],'pom',f(v['pom']),'direct',f(v['direct']),'renew',f(v['renew']))
