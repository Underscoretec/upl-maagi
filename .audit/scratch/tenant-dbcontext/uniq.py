import re,glob
files=['internal/infrastructure/database/migrations/20261103201816_baseline_schema.sql']+sorted(f for f in glob.glob('internal/infrastructure/database/migrations/2026*.sql') if 'baseline' not in f)
txt=''.join(open(f).read()+'\n' for f in files)
tables={}
for m in re.finditer(r'CREATE TABLE (\S+) \((.*?)\n\);',txt,re.S):
    cols=re.findall(r'^\s+(\w+) ',m.group(2),re.M)
    tables[m.group(1)]=cols
out=[]
for m in re.finditer(r'ALTER TABLE ONLY (\S+)\s+ADD CONSTRAINT (\S+) UNIQUE \(([^)]*)\)',txt):
    t,n,c=m.groups()
    if 'tenant_id' in tables.get(t,[]) and 'tenant_id' not in c and 'id'!=c.strip():
        out.append((t,n,c))
for m in re.finditer(r'CREATE UNIQUE INDEX (\S+) ON (\S+) USING \w+ \(([^)]*)\)(.*)',txt):
    n,t,c,rest=m.groups()
    if 'tenant_id' in tables.get(t,[]) and 'tenant_id' not in c:
        out.append((t,n,c+' '+rest.strip()[:60]))
for o in sorted(set(out)): print(*o,sep=' | ')
