from pathlib import Path
from zipfile import ZipFile
import re,json
out=Path('review-output/board');out.mkdir(parents=True,exist_ok=True)
with ZipFile('stable/native-v2/HOJA-NativeOnly-1.66.75.zip') as z:
    prefix='payload/local/TeacherToolsLocal/'
    for f in z.infolist():
        if f.filename.startswith(prefix) and not f.is_dir():
            p=out/f.filename[len(prefix):]
            if p.name!='dashboard.html':
                p.parent.mkdir(parents=True,exist_ok=True)
                p.write_bytes(z.read(f))
dash=Path('/tmp/hoja76/dashboard.html').read_text(encoding='utf-8')
dash=re.sub(r'((?:src|href)=["\'])/(?!/)',r'\1./',dash)
fixture={"classId":"preview-class","className":"5학년 1반","roster":[{"id":"preview-"+str(i),"number":i,"name":"가상학생 "+str(i)} for i in range(1,26)]}
school={"office":"B10","code":"0000000","name":"가상 시험 학교","kind":"초등학교","grade":"5","cls":"1","sheet":""}
mock=r"""<meta http-equiv="Content-Security-Policy" content="default-src 'self' data: blob:; script-src 'self' 'unsafe-inline' 'unsafe-eval' blob:; style-src 'self' 'unsafe-inline'; connect-src 'self'; font-src 'self' data:; img-src 'self' data: blob:; frame-src 'none'; form-action 'none'"><script>
(()=>{const request=window.fetch.bind(window),base=new URL('./',location.href),roster=ROSTER,school=SCHOOL;
const json=(obj,status=200,headers={})=>Promise.resolve(new Response(JSON.stringify(obj),{status,headers:{'Content-Type':'application/json',...headers}}));
window.fetch=(input,opts={})=>{const u=new URL(typeof input==='string'?input:input.url,location.href);
if(u.origin!==location.origin)return Promise.reject(Error('외부 통신 차단: 검토판'));
const p=u.pathname;if(p==='/api/school')return json({ok:true,school});if(p==='/api/seating')return json(roster,200,{'X-TT-Seating-Revision':'a'.repeat(64)});if(p==='/api/coins')return Promise.resolve(new Response(''));if(p.startsWith('/api/'))return json({ok:true,rows:[],list:[],events:[]});if(opts.method&&opts.method.toUpperCase()!=='GET')return json({ok:false,error:'검토판'},403);const mapped=p.startsWith(base.pathname)?u:new URL('.'+p,base);return request(mapped,opts);};
window.WebSocket=class{constructor(){throw Error('검토판: 서버폰 연결 안 함')}};window.EventSource=class{constructor(){throw Error('검토판: 서버 연결 안 함')}};
window.addEventListener('load',()=>{setTimeout(()=>{for(const d of document.querySelectorAll('dialog[open]'))if(d.id!=='hojaGameChooser')d.close();},350)});
})();
</script>"""
mock=mock.replace('ROSTER',json.dumps(fixture,ensure_ascii=False)).replace('SCHOOL',json.dumps(school,ensure_ascii=False))
dash=dash.replace('<head>','<head>'+mock,1)
# static copy of original dashboard; preview-only back link.
dash=dash.replace('</body>','<a href="../index.html" style="position:fixed;z-index:2147483647;top:4px;right:4px;padding:4px 8px;background:#26313d;color:white;font:12px system-ui;border-radius:4px">HTML 검토 메뉴</a></body>',1)
(out/'index.html').write_text(dash,encoding='utf-8')
