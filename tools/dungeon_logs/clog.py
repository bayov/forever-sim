import lzma,os
def split(line):
    # csv respecting quotes
    r=[];cur=[];q=False
    for ch in line:
        if ch=='"': q=not q; cur.append(ch)
        elif ch==',' and not q: r.append(''.join(cur));cur=[]
        else: cur.append(ch)
    r.append(''.join(cur)); return r

def parse_ts(s):
    from datetime import datetime
    return datetime.strptime(s.split('.')[0],'%m/%d/%Y %H:%M:%S')
