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
assert m["version"]=="1.66.64"
archive=feed/m["file"]
assert digest(archive.read_bytes())==m["sha256"]=="144386cd12a3e970bc7e909b4932e53cec5104eb94a0acbdc53a6a75d4fc76e3"
env=json.loads((feed/"latest.json").read_bytes())
raw=base64.b64decode(env["payload"],validate=True)
verify_signature(raw,base64.b64decode(env["signature"],validate=True))
signed=json.loads(raw);assert signed["version"]=="1.66.64"
package=tmp/"candidate";package.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    assert z.testzip() is None and all(not Path(n).is_absolute() and ".." not in Path(n).parts for n in z.namelist())
    z.extractall(package)
version,files=read_package(package)
assert version=="1.66.64" and len(files)==33
assert {x["path"]:x["sha256"] for x in signed["files"]}=={n:digest(v) for n,v in files.items()}
runtime=package/"payload/local/TeacherToolsLocal"
for name in ["dashboard.html","release.json"]:
    p=runtime/name
    b=p.read_bytes();assert b"1.66.64" in b
    p.write_bytes(b.replace(b"1.66.64",b"1.66.65"))
p=runtime/"dashboard.html"
s=p.read_text(encoding="utf-8-sig")
def once(old,new):
    global s
    assert s.count(old)==1,old
    s=s.replace(old,new)
once('</style><script id="tt-noise-script">',(here/'bar.css').read_text(encoding='utf-8')+'</style><script id="tt-noise-script">')
# Use the same shared SVG registry and title normalization as other widgets.
once("   volume:'<path", "   megaphone:'<path d=\"M3 9v6h5l11 5V4L8 9H3Z\"/><path d=\"m7 15 2 5h3l-2-4M22 9v6\"/>',\n   volume:'<path")
once("photos:'image',house:'home'};","photos:'image',house:'home',noise:'megaphone'};")
# The bar's h2 uses display:contents, so keep the icon inside the actual title span.
old="const heading=card.querySelector(':scope > h2, :scope > .row > h2');"
assert s.count(old)==2
s=s.replace(old,"const heading=card.querySelector(':scope > h2 > .tt-noise-title')||card.querySelector(':scope > h2, :scope > .row > h2');")

assert 'id="ttNoiseCurrent"' in s and 'id="ttNoiseBest"' in s and 'class="tt-noise-title"' in s
p.write_text(s,encoding="utf-8")
p=runtime/"update-ui.js";s=p.read_text(encoding="utf-8-sig")
from html import escape
pat=r'(<div id="ttRecentChanges" data-retention="3">)(.*?)(</div>)'
match=re.search(pat,s,re.S)
assert match
entries=re.findall(r'<h4>V(.*?)</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
assert entries==["1.66.64","1.66.63","1.66.62"]
previous=re.findall(r'<h4>V.*?</h4><ul[^>]*>.*?</ul>',match.group(2),re.S)
notes=["가로형 소음 측정기 화면 구성 개선","소음 측정기 확성기 아이콘 추가"]
current='<h4>V1.66.65</h4><ul style="padding-inline-start:1.25em;line-height:1.8">'+''.join('<li>'+escape(n)+'</li>' for n in notes)+'</ul>'
s=s[:match.start(2)]+current+''.join(previous[:2])+s[match.end(2):]
p.write_text(s,encoding="utf-8")
m=json.loads((package/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in m["files"]:
    data=(package/"payload"/x["path"]).read_bytes()
    x.update(sha256=digest(data),bytes=len(data))
(package/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
v1,newfiles=read_package(package)
assert v1=="1.66.65" and files.keys()==newfiles.keys()
assert {n for n in files if files[n]!=newfiles[n]}=={"local/TeacherToolsLocal/dashboard.html","local/TeacherToolsLocal/release.json","local/TeacherToolsLocal/update-ui.js"}
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.65-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(package.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(package).as_posix())
print("PASS signed 1.66.64 baseline and exact three-file horizontal noise layout refinements")
