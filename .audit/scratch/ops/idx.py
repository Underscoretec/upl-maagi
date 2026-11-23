import re, glob, os, json, sys
root='/Users/ankita/Documents/Projects/ethosCloud/maagi/internal/infrastructure/database/migrations'
files=sorted(glob.glob(root+'/2026*.sql'))
text='\n'.join(open(f).read() for f in files)
# strip comments lines starting with --
lines=[l for l in text.split('\n')]
tables={}  # name -> {'cols':[], 'line':n}
# CREATE TABLE
for m in re.finditer(r'CREATE TABLE (?:IF NOT EXISTS )?([a-z_]+\.[a-z_0-9]+) \((.*?)\n\);',text,re.S):
    name=m.group(1); body=m.group(2)
    cols=[]; inline=[]
    for l in body.split('\n'):
        l=l.strip().rstrip(',')
        if not l or l.startswith('--'): continue
        mm=re.match(r'("?[a-z_0-9]+"?) ',l)
        if mm and not l.upper().startswith(('CONSTRAINT','PRIMARY','UNIQUE','CHECK','FOREIGN')):
            cols.append(mm.group(1).strip('"'))
        if l.upper().startswith('CONSTRAINT') or l.upper().startswith(('PRIMARY','UNIQUE','FOREIGN')):
            inline.append(l)
        if 'REFERENCES' in l.upper() and not l.upper().startswith('CONSTRAINT'):
            pass
    tables[name]={'cols':cols,'inline':inline}
# indexes (leading column list)
indexes={}  # table-> list of (name, [cols], unique, where)
for m in re.finditer(r'CREATE (UNIQUE )?INDEX (?:IF NOT EXISTS )?([a-z_0-9]+)\s+ON (?:ONLY )?([a-z_]+\.[a-z_0-9]+)(?: USING (\w+))? \((.*?)\)(?: INCLUDE \(.*?\))?(?: WHERE (.*?))?;',text):
    uniq,name,tbl,using,cols,where=m.groups()
    cl=[c.strip().strip('"') for c in re.split(r',\s*(?![^()]*\))',cols)]
    indexes.setdefault(tbl,[]).append((name,cl,bool(uniq),using,where))
# PK / UNIQUE constraints
for m in re.finditer(r'ALTER TABLE (?:ONLY )?([a-z_]+\.[a-z_0-9]+)\s+ADD CONSTRAINT ([a-z_0-9]+) (PRIMARY KEY|UNIQUE) \((.*?)\);',text):
    tbl,name,kind,cols=m.groups()
    cl=[c.strip() for c in cols.split(',')]
    indexes.setdefault(tbl,[]).append((name,cl,True,'btree',None))
# inline PK/UNIQUE
for t,v in tables.items():
    for l in v['inline']:
        mm=re.search(r'(PRIMARY KEY|UNIQUE) \((.*?)\)',l)
        if mm: indexes.setdefault(t,[]).append(('inline',[c.strip() for c in mm.group(2).split(',')],True,'btree',None))
# FKs
fks=[]
for m in re.finditer(r'ALTER TABLE (?:ONLY )?([a-z_]+\.[a-z_0-9]+)\s+ADD CONSTRAINT ([a-z_0-9]+) FOREIGN KEY \((.*?)\) REFERENCES ([a-z_]+\.[a-z_0-9]+)\(?(.*?)\)',text):
    tbl,name,cols,ref,rc=m.groups()
    fks.append((tbl,name,[c.strip() for c in cols.split(',')],ref))
for t,v in tables.items():
    for l in v['inline']:
        mm=re.search(r'FOREIGN KEY \((.*?)\) REFERENCES ([a-z_]+\.[a-z_0-9]+)',l)
        if mm: fks.append((t,'inline',[c.strip() for c in mm.group(1).split(',')],mm.group(2)))
json.dump({'tables':{k:v['cols'] for k,v in tables.items()},'indexes':indexes,'fks':fks},open('/Users/ankita/Documents/Projects/ethosCloud/maagi/.audit/scratch/ops/schema.json','w'))
print(len(tables),'tables',sum(len(v) for v in indexes.values()),'indexes',len(fks),'fks')
# partition children: skip tables created as PARTITION OF
parts=set(re.findall(r'CREATE TABLE ([a-z_]+\.[a-z_0-9]+) PARTITION OF',text))
print('partition children',len(parts))
# (a) tenant_id tables with no index starting with tenant_id
miss=[]
for t,cols in sorted({k:v['cols'] for k,v in tables.items()}.items()):
    if 'tenant_id' not in cols or t in parts: continue
    ix=indexes.get(t,[])
    if not any(cl and cl[0]=='tenant_id' for _,cl,_,_,_ in ix):
        miss.append(t)
print('\n(a) tenant_id tables with NO index leading on tenant_id:',len(miss))
for t in miss: print('  ',t, [ (n,c) for n,c,_,_,_ in indexes.get(t,[])][:4])
# (b) FK columns without covering index (first col of FK must be first col of some index)
unc=[]
for tbl,name,cols,ref in fks:
    if tbl in parts: continue
    ix=indexes.get(tbl,[])
    if not any(cl[:len(cols)]==cols or (cl and cl[0]==cols[0]) for _,cl,_,_,_ in ix):
        unc.append((tbl,cols,ref))
print('\n(b) FKs w/o covering index (leading col):',len(unc),'of',len(fks))
for u in unc: print('  ',u)
