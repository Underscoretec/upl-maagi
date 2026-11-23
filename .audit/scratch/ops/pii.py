import re,glob,os,collections,json
root='/Users/ankita/Documents/Projects/ethosCloud/maagi'
start=re.compile(r'(\blog\.(Printf|Println|Print)|\bfmt\.(Printf|Println)|\b\w*[lL]ogger\.(Info|Warn|Error|Debug)|\bslog\.(Info|Warn|Error|Debug)\w*)\(')
sens=re.compile(r'Key:\s*"(email|phone|phone_number|token|otp|otp_code|code|reset_url|reset_token|magic_link|link|url|password|new_password|authorization|body|payload|claims|refresh_token|access_token|secret|api_key|account_number|iban|session_token|invitation_token|invite_url|activation_code|verification_code)"|(?:email|phone|token|otp|password|reset_?url|Authorization|claims|body)\s*[:=]?\s*%[vsq]|\b(Email|Phone|Token|OTP|Code|ResetURL|ResetUrl|Password|Claims)\b[^\n]{0,30}\)',re.I)
res=[]
for f in glob.glob(root+'/internal/**/*.go',recursive=True)+glob.glob(root+'/cmd/**/*.go',recursive=True):
    if f.endswith('_test.go') or '/generated/' in f or '/gen/' in f or '/integration_tests/' in f or '/tools/' in f: continue
    L=open(f,errors='ignore').read().split('\n')
    i=0
    while i<len(L):
        if start.search(L[i]) and not L[i].strip().startswith('//'):
            depth=0; j=i; buf=[]
            while j<len(L):
                buf.append(L[j]); depth+=L[j].count('(')-L[j].count(')')
                if depth<=0: break
                j+=1
            stmt=' '.join(x.strip() for x in buf)
            m=sens.findall(stmt)
            keys=set(re.findall(r'Key:\s*"([a-z_]+)"',stmt))
            bad=keys & {'email','phone','phone_number','token','otp','otp_code','code','reset_url','reset_token','magic_link','link','password','new_password','authorization','body','payload','claims','refresh_token','access_token','secret','api_key','account_number','iban','session_token','invitation_token','invite_url','activation_code','verification_code','recipient','to','sender_email','from'}
            fmtbad=re.findall(r'(?i)(?:email|phone|token|otp|password|reset_?url|authorization|claims|body)[a-z_ ]*[:=]\s*%[vsq+]',stmt)
            if bad or fmtbad:
                res.append((f.replace(root+'/',''),i+1,sorted(bad),fmtbad[:2],stmt[:140]))
            i=j
        i+=1
print(len(res))
by=collections.Counter(r[0] for r in res)
for f,n in by.most_common(25): print(n,f)
json.dump(res,open('pii.json','w'))
