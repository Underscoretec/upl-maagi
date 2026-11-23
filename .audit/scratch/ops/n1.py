import re,os,glob,collections
root='/Users/ankita/Documents/Projects/ethosCloud/maagi'
call=re.compile(r'\b(?:\w*[rR]epo\w*|\w*[Rr]epository|\w*[sS]tore|\w*[sS]ervice|\w*Reader|\w*Querier|\w*Queries|q|tx|pool)\.(Get|Find|List|Fetch|Load|Count|Sum|Query|Exec|Lookup|Read|Search|Select)\w*\(\s*(ctx|c\.Request\.Context\(\)|context\.|tx)',re.I)
hits=[]
for f in glob.glob(root+'/internal/**/*.go',recursive=True):
    if f.endswith('_test.go') or '/generated/' in f or '/gen/' in f or '/mocks/' in f or '/integration_tests/' in f or '/archive/' in f: continue
    if not re.search(r'/(application|presentation|interfaces|api|domain|shared/statements|shared/(reporting|analytics))',f) and '/shared/' not in f: continue
    try: L=open(f).read().split('\n')
    except: continue
    i=0
    while i<len(L):
        m=re.match(r'^(\s*)for\s+.*(range|;)\s',L[i]) or re.match(r'^(\s*)for\s+_?,?\s*\w+\s*:?=\s*range',L[i])
        if m and '{' in L[i]:
            depth=L[i].count('{')-L[i].count('}'); j=i+1; n=0; calls=[]
            while j<len(L) and depth>0:
                depth+=L[j].count('{')-L[j].count('}')
                if call.search(L[j]) and not L[j].strip().startswith('//'): calls.append((j+1,L[j].strip()[:110]))
                j+=1
            if calls: hits.append((f.replace(root+'/',''),i+1,calls))
        i+=1
print(len(hits),'loops with repo/service calls inside')
cnt=collections.Counter(h[0].split('/')[2] if h[0].startswith('internal/modules') else h[0].split('/')[1] for h in hits)
print(cnt.most_common(15))
import json; json.dump(hits,open('n1.json','w'))
