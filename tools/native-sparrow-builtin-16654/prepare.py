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
assert m["version"]=="1.66.53"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="cae9dd5a9a596c97c6ac35f16de00da085ceba5da51627da42f6e4492eaa7fd5"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.53"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.53" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.53" in b
    p.write_bytes(b.replace(b"1.66.53",b"1.66.54"))
# The original sprite sheet is embedded in the dashboard, not downloaded or registered.
png64=(here/"sparrow.b64").read_text().strip()
png=base64.b64decode(png64,validate=True)
import struct,zlib
assert png[:8]==b"\x89PNG\r\n\x1a\n" and struct.unpack(">II",png[16:24])==(224,280)
pos=8
while pos<len(png):
    n=struct.unpack(">I",png[pos:pos+4])[0]
    chunk=png[pos+4:pos+8+n]
    assert zlib.crc32(chunk)&0xffffffff==struct.unpack(">I",png[pos+8+n:pos+12+n])[0]
    pos+=12+n
assert pos==len(png) and png[-8:-4]==b"IEND"
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(a,b):
    global s
    assert s.count(a)==1,a[:100]
    s=s.replace(a,b)
once('<div class="tt-noise-row" id="ttNoiseAssetRow"><label>참새 그림 등록 <input id="ttNoiseAsset" type="file" accept="image/png"></label></div>','')
once(",asset=q('ttNoiseAsset')","")
once("const ASSET='class-noise-sparrow-v1',KEY=","const KEY=")
start=s.index("function loadImage(url,persist=false)")
end=s.index("function cleanup(",start)
s=s[:start]+"""const builtinSparrow=new Image();
builtinSparrow.onload=()=>{if(builtinSparrow.naturalWidth===224&&builtinSparrow.naturalHeight===280){image=builtinSparrow;button.disabled=false}else info.textContent='내장 참새 그림을 읽지 못했습니다.'};
builtinSparrow.onerror=()=>{info.textContent='내장 참새 그림을 읽지 못했습니다.'};
button.disabled=true;
builtinSparrow.src='data:image/png;base64,"""+png64+"""';
"""+s[end:]
once("if(!image){info.textContent='먼저 참새 PNG를 등록해 주세요.';return}","if(!image){info.textContent='내장 참새 그림을 불러오는 중입니다.';return}")
assert "ttNoiseAsset" not in s and "class-noise-sparrow-v1" not in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
old='<h3>최신 업데이트 내용 · V1.66.53</h3><ul style="padding-inline-start:1.25em;line-height:1.8"><li>참새 소음 측정기 위젯 추가 (검수용 로컬 그림 등록)</li><li>조용할 때 참새 착지, 소음 지속 시 이륙</li><li>호자 동작과 무음 말풍선 연동</li></ul>'
new='<h3>최신 업데이트 내용 · V1.66.54</h3><ul style="padding-inline-start:1.25em;line-height:1.8"><li>참새 그래픽 기본 내장 · 별도 그림 등록 없이 시작</li><li>가로형·원형 소음 측정기와 수업별 프리셋 유지</li><li>호자 머리·꼬리 착지 및 순차 이륙</li></ul>'
assert s.count(old)==1
p.write_text(s.replace(old,new),encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.54" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.54-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.53 baseline, PNG CRC and dimensions, exact three-file change, 1.66.54 package")
