import re,sys,glob
files=['internal/infrastructure/database/migrations/20261103201816_baseline_schema.sql']+sorted(f for f in glob.glob('internal/infrastructure/database/migrations/2026*.sql') if 'baseline' not in f)
txt=''
for f in files:
    txt+=open(f).read()+'\n'
pol=re.findall(r'CREATE POLICY (\S+) ON (\S+)(.*?);\n',txt,re.S)
for name,tbl,rest in pol:
    rest=' '.join(rest.split())
    print(f"{tbl}\t{name}\t{rest}")
