import json,collections,sys
a=json.load(open('agg.json'))
def run(label,refnames,targets,evref=('SPELL_HEAL',)):
    P=collections.defaultdict(lambda:collections.defaultdict(lambda:[0,0]))
    for ev,c,sid,nm,n,k in a:
        if 'HEAL' not in ev: continue
        if ev in evref and nm in refnames: cl='ref'
        else:
            cl=None
            for t,(nms,evs) in targets.items():
                if nm in nms and (evs is None or ev in evs): cl=t
            if cl is None: continue
        x=P[c][cl];x[0]+=n;x[1]+=k
    tot=collections.defaultdict(lambda:[0,0,0.0,0])
    for c,d in P.items():
        if d['ref'][0]<15: continue
        r=d['ref'][1]/d['ref'][0]
        for cl in targets:
            if d[cl][0]==0: continue
            t=tot[cl];t[0]+=d[cl][0];t[1]+=d[cl][1];t[2]+=d[cl][0]*r;t[3]+=1
    print('==',label)
    for cl,t in tot.items(): print('  %-22s n=%5d crit=%.1f ref=%.1f gap=%+.1f casters=%d'%(cl,t[0],100*t[1]/t[0],100*t[2]/t[0],100*(t[1]-t[2])/t[0],t[3]))
run('priest',{'Flash Heal','Greater Heal','Heal','Lesser Heal'},{'PoM':({'Prayer of Mending'},None),'PoH':({'Prayer of Healing'},None),'Renew tick':({'Renew'},('SPELL_PERIODIC_HEAL',)),'Penance':({'Penance'},None)})
run('shaman',{'Healing Wave','Lesser Healing Wave'},{'Chain Heal':({'Chain Heal'},None),'Riptide':({'Riptide'},None)})
run('paladin',{'Flash of Light','Holy Light'},{'Libram of Divinity':({'Libram of Divinity'},None),'Holy Strength':({'Holy Strength'},None),"Light's Vigil":({"Light's Vigil"},None),'Holy Shock heal':({'Holy Shock'},None),'Judg Light':({'Judgement of Light'},None),'Holy Binding':({'Holy Binding'},None)})
run('druid',{'Healing Touch','Regrowth'},{'Wild Growth':({'Wild Growth'},None),'Swiftmend':({'Swiftmend'},None),'Bloom':({'Bloom'},None),'Rejuv tick':({'Rejuvenation'},('SPELL_PERIODIC_HEAL',)),'Regrowth tick':({'Regrowth'},('SPELL_PERIODIC_HEAL',))})
