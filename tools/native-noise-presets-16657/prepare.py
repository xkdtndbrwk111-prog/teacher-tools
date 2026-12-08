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
assert m["version"]=="1.66.56"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="d0664e7e27ced1c5155736eda651a66fbc91dd9aff69eb768edc540e8b684dbf"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.56"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.56" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.56" in b
    p.write_bytes(b.replace(b"1.66.56",b"1.66.57"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
for patch in json.loads((here/"preset-patches.json").read_text(encoding="utf-8")):
    assert s.count(patch["old"])==1,patch["old"][:150]
    s=s.replace(patch["old"],patch["new"])
assert "builtinSparrow.src='data:image/png;base64," in s and "function socialTick" in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
old='<h3>최신 업데이트 내용 · V1.66.56</h3><ul style="padding-inline-start:1.25em;line-height:1.8"><li>소음 측정기 설정창 바깥 터치로 닫기</li><li>소음 측정기 최소 크기 6×4칸으로 축소</li><li>작은 위젯에서 게이지와 시작·중지 버튼 자동 배치</li></ul>'
entries=[
("1.66.57",["소음 측정기 프리셋 버튼과 개별 이름·허용 기준 저장","게이지 기준 막대 드래그로 소음 상한 조절","마이크 연결 유지 및 측정 중지 분리","시간표 교과 태그 공통 디자인 적용","최근 3개 버전 변경 내역 표시"]),
("1.66.56",["소음 측정기 설정창 바깥 터치로 닫기","소음 측정기 최소 크기 6×4칸으로 축소","작은 위젯에서 게이지와 시작·중지 버튼 자동 배치"]),
("1.66.55",["참새가 가끔 다른 높이의 위젯으로 짧게 비행","먹이 발견 시 주변 참새가 모여 함께 쪼고 흩어짐","참새별 밝기 ±15% 개체차 추가"])
]
from html import escape
new='<h3>최신 업데이트 내용 · 최근 3개 버전</h3><div id="ttRecentChanges" data-retention="3">'+''.join('<h4>V'+escape(v)+'</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>' for v,notes in entries[:3])+'</div>'
assert s.count(old)==1
p.write_text(s.replace(old,new),encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.57" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.57-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.56 baseline, preset controls, retained mic, three release notes, exact three-file change, 1.66.57 package")
