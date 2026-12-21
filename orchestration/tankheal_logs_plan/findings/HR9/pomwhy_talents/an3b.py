import pickle,collections,math,numpy as np
pri=pickle.load(open('pri.pkl','rb'))
for c in (0,7,14,21,28):
    g=[s for s in pri if s['crit']==c]
    pn=sum(s['pom'][0] for s in g);pc=sum(s['pom'][1] for s in g);rn=sum(s['ref'][0] for s in g);rc=sum(s['ref'][1] for s in g)
    dn=sum(s['direct'][0] for s in g);dc=sum(s['direct'][1] for s in g);nn=sum(s['renew'][0] for s in g);nc=sum(s['renew'][1] for s in g)
    if pn: print(c,'segs',len(g),'guids',len({s['pre'][0] for s in g}),'pom',pn,round(100*pc/pn,1),'direct',dn,round(100*dc/max(dn,1),1),'renew',nn,round(100*nc/max(nn,1),1),'ref',rn,round(100*rc/rn,1),'gap',round(100*(pc/pn-rc/rn),1), 'dates',min(s['dt'] for s in g),max(s['dt'] for s in g))
