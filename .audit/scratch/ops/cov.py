import os,re,glob,collections
root='/Users/ankita/Documents/Projects/ethosCloud/maagi'
def loc(f):
    try: return sum(1 for _ in open(f,errors='ignore'))
    except: return 0
rows=[]
dirs=[d for d in glob.glob(root+'/internal/modules/*')+glob.glob(root+'/internal/shared/*')+glob.glob(root+'/internal/grpc')+glob.glob(root+'/internal/infrastructure')+glob.glob(root+'/internal/workflows')+glob.glob(root+'/cmd') if os.path.isdir(d)]
for d in sorted(dirs):
    nt=0;nl=0;tf=0;tl=0;integ=0;skip=0;gobuild=0
    for dp,dn,fn in os.walk(d):
        if '/generated' in dp or '/gen' in dp.split(root)[1].split('/')[-1:] or dp.endswith('/gen'): continue
        for f in fn:
            if not f.endswith('.go'): continue
            p=os.path.join(dp,f)
            if '/generated/' in p or '/gen/' in p: continue
            l=loc(p)
            if f.endswith('_test.go'):
                tf+=1; tl+=l
                t=open(p,errors='ignore').read()
                if re.search(r'//go:build|testcontainers|SetupTestDatabase|integration_tests|\bpgxpool\.New|BuildSharedTemplate',t): integ+=1
                if re.search(r't\.Skip(f|Now)?\(',t): skip+=1
                if '//go:build' in t: gobuild+=1
            else:
                nl+=l
    rows.append((d.replace(root+'/internal/','').replace(root+'/',''),nl,tf,tl,integ,skip,gobuild))
print(f"{'module':34}{'src LOC':>9}{'tests':>7}{'test LOC':>9}{'ratio':>7}{'integ':>7}{'skip':>6}{'tag':>5}")
for r in sorted(rows,key=lambda r:(r[3]/max(r[1],1))):
    print(f"{r[0]:34}{r[1]:>9}{r[2]:>7}{r[3]:>9}{r[3]/max(r[1],1):>7.2f}{r[4]:>7}{r[5]:>6}{r[6]:>5}")
