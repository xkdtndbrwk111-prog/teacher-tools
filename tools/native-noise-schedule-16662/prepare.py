import json,hashlib,sys,zipfile,base64,re
from pathlib import Path
here=Path(__file__).resolve().parent
root=here.parent.parent
tmp=Path(sys.argv[1])
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
m=json.loads((feed/"installer.json").read_bytes())
assert m["version"]=="1.66.60"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="a3e9cf09774c9e5e371dc55adc84e208ba81f91760d96d96ad73a1efd984c55c"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.60"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.60" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.60" in b
    p.write_bytes(b.replace(b"1.66.60",b"1.66.62"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
once('<button type="button" id="ttNoiseStart">시작</button></div>','<button type="button" id="ttNoiseStart">시작</button><div id="ttNoiseRecords" aria-label="오늘 조용함 유지 기록"><span>현재 <strong id="ttNoiseCurrent">0초</strong></span><span>최대 <strong id="ttNoiseBest">0초</strong></span></div></div>')
once('</style><script id="tt-noise-script">',(here/'schedule.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
once('function cleanup(reason=', 'function cleanup(reason=') # exact baseline guard
once("function cleanup(reason='꺼짐'){","function cleanup(reason='꺼짐'){noiseRecordReset();")
once('if(!micWatch(raw,t)){','if(!micWatch(raw,t)){noiseRecordSample(t,false,false);')
once("fill.style.width=level+'%';","noiseRecordSample(t,true,level<=+threshold.value);fill.style.width=level+'%';")
once('window.ttNoise={',(here/'schedule.js').read_text(encoding='utf-8')+'\nwindow.ttNoise={')
assert "builtinSparrow.src='data:image/png;base64," in s and "function socialTick" in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.60","1.66.59","1.66.58"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["수동 업데이트 버튼 HTTP 403 차단 오류 수정 (기존 인증 검증 유지)","시간표에 맞춰 수업·쉬는 시간/점심·아침 자습별 소음 측정 프리셋 자동 연동","현재 조용함 유지 시간과 오늘 최대 기록 표시, 날짜가 바뀌면 초기화"]
current='<h4>V1.66.62</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
# Restore the previously shipped launcher source modifications, then narrowly allow POST to the manual update route.
p=native/"native-launch.cs"
s=p.read_text(encoding="utf-8-sig")
for edit in json.loads((here/"workarea-patches.json").read_text(encoding="utf-8")):
    a,b=edit["old"],edit["new"]
    assert s.count(a)==edit["count"],a[:100]
    s=s.replace(a,b)
old="수업 알림 음성 녹음을 위해 마이크를 이번에만 허용할까요?"
assert s.count(old)==1
s=s.replace(old,"소음 측정 또는 수업 알림 음성 녹음을 위해 마이크를 이번에만 허용할까요?")
anchor='        // Explicit isolated update fixture: exercise actual dashboard memo persistence.'
assert s.count(anchor)==1
s=s.replace(anchor,(here/"webview-probe.cs.txt").read_text(encoding="utf-8")+"\n"+anchor)
p.write_text(s,encoding="utf-8")
p=native/"host.cs"
s=p.read_text(encoding="utf-8-sig")
old='        if(p=="/api/update/status")return method=="GET";'
assert s.count(old)==1 and 'if(p=="/api/update/apply")' not in s
s=s.replace(old,old+'\n#if NATIVE_ONLINE_PILOT\n        if(p=="/api/update/apply")return method=="POST" && new Uri(raw).Query=="";\n#endif')
p.write_text(s,encoding="utf-8")
print("PASS combined signed baseline and narrowly scoped launcher route change")
