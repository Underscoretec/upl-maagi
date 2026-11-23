import re, glob, json, collections
root='/Users/ankita/Documents/Projects/ethosCloud/maagi'
files=sorted(glob.glob(root+'/internal/**/sqlc/queries/*.sql',recursive=True))
qs=[]
for f in files:
    lines=open(f).read().split('\n')
    cur=None
    for i,l in enumerate(lines,1):
        m=re.match(r'--\s*name:\s*(\w+)\s+:(\w+)',l)
        if m:
            if cur: qs.append(cur)
            cur={'file':f.replace(root+'/',''),'line':i,'name':m.group(1),'kind':m.group(2),'sql':[]}
        elif cur is not None:
            cur['sql'].append(l)
    if cur: qs.append(cur)
for q in qs: q['sql']='\n'.join(q['sql'])
print(len(qs),'queries', collections.Counter(q['kind'] for q in qs))
many=[q for q in qs if q['kind']=='many']
nolimit=[q for q in many if not re.search(r'\bLIMIT\b',q['sql'],re.I)]
print(len(many),':many;',len(nolimit),'without LIMIT')
json.dump(qs,open('queries.json','w'))
def tbls(s):
    return set(re.findall(r'(?:FROM|JOIN)\s+([a-z_]+\.[a-z_0-9]+)',s,re.I))
c=collections.Counter()
for q in nolimit:
    for t in tbls(q['sql']): c[t]+=1
for t,n in c.most_common(40): print(n,t)
