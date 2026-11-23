import re,glob
files=['internal/infrastructure/database/migrations/20261103201816_baseline_schema.sql']+sorted(f for f in glob.glob('internal/infrastructure/database/migrations/2026*.sql') if 'baseline' not in f)
txt=''
for f in files: txt+=open(f).read()+'\n'
for m in re.finditer(r'CREATE (?:OR REPLACE )?FUNCTION (\S+?)\((.*?)\) RETURNS(.*?)AS \$(\w*)\$(.*?)\$\4\$',txt,re.S):
    name,args,hdr,tag,body=m.groups()
    if 'SECURITY DEFINER' not in hdr: continue
    sp=re.search(r"SET search_path TO ([^\n]*)",hdr)
    grants=set(re.findall(r'GRANT \w+ ON FUNCTION '+re.escape(name)+r'\([^)]*\) TO (\w+)',txt))
    revoke='REVOKE ALL ON FUNCTION '+name in txt or 'FROM PUBLIC' in txt and re.search(r'REVOKE .* ON FUNCTION '+re.escape(name),txt)
    print(f"{name}({' '.join(args.split())[:80]}) | sp={sp.group(1).strip() if sp else 'NONE'} | grants={sorted(grants)} | revoked_public={bool(revoke)}")
