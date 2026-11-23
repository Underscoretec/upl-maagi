import re,glob
root='/Users/ankita/Documents/Projects/ethosCloud/maagi/internal/infrastructure/database/migrations'
files=[f for f in sorted(glob.glob(root+'/2026*.sql')) if 'baseline' not in f]
for f in files:
    t=open(f).read()
    up=t.split('-- +goose Down')[0]
    tabs=re.findall(r'CREATE TABLE (?:IF NOT EXISTS )?([a-z_]+\.[a-z_0-9]+)',up)
    for tb in tabs:
        cols=re.search(r'CREATE TABLE (?:IF NOT EXISTS )?'+re.escape(tb)+r' \((.*?)\n\);',up,re.S).group(1)
        has_t='tenant_id' in cols
        rls=bool(re.search(r'ALTER TABLE '+re.escape(tb)+r' ENABLE ROW LEVEL SECURITY',up))
        force=bool(re.search(r'ALTER TABLE '+re.escape(tb)+r' FORCE ROW LEVEL SECURITY',up))
        pol=bool(re.search(r'CREATE POLICY \w+ ON '+re.escape(tb),up))
        gr=re.findall(r'GRANT ([A-Z, ]+) ON '+re.escape(tb)+r' TO (\w+)',up)
        print(f.split('/')[-1][:30],tb,'tenant_id',has_t,'RLS',rls,'FORCE',force,'POLICY',pol,'GRANTS',gr)
    print(f.split('/')[-1][:40], 'DML/DDL: idempotent markers',len(re.findall(r'IF NOT EXISTS|IF EXISTS|ON CONFLICT|IS DISTINCT FROM',up)), 'destructive-in-Up', re.findall(r'\b(DROP TABLE|DROP COLUMN|TRUNCATE|DELETE FROM|ALTER TYPE)\b',up))
