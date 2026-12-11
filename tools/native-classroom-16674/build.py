import base64, json, sys, zipfile
from pathlib import Path
from subprocess import run
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"boardpool-ui"))
from patch import patch as phase_patch
root=Path.cwd()
native=root/"native-source/tools/webview-lab"
sys.path.insert(0,str(native))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest
feed=root/"stable/native-v1"
meta=json.loads((feed/"installer.json").read_bytes());assert meta["version"]=="1.66.73"
archive=feed/meta["file"];assert digest(archive.read_bytes())==meta["sha256"]=="693ba98fdd9ce104cb734c3a819780cd8f1f61dcbb3b67ae686a8b07f9605cfc"
env=json.loads((feed/"latest.json").read_bytes());raw=base64.b64decode(env["payload"],validate=True);verify_signature(raw,base64.b64decode(env["signature"],validate=True));prior=json.loads(raw)
tmp=Path(sys.argv[1]);p=tmp/"candidate";p.mkdir(parents=True)
with zipfile.ZipFile(archive) as z:
    names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and "\\" not in n for n in names);z.extractall(p)
v,a=read_package(p);assert v=="1.66.73" and len(a)==33 and prior["version"]==v
assert {x["path"]:x["sha256"] for x in prior["files"]}=={n:digest(b) for n,b in a.items()}
r=p/"payload/local/TeacherToolsLocal"
d=r/"dashboard.html"
old=d.read_bytes()
s=phase_patch(old).decode("utf-8")
old_url="https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta1/manifest.json"
new_url=old_url.replace("v0.7-beta1","v0.7-beta2")
needle="manifestUrl: '"+old_url+"'"
assert s.count(needle)==1
s=s.replace(needle,"manifestUrl: '"+new_url+"'")
import re
defaults=re.search(r"  const DEFAULTS = \{[^\n]+\};",s)
assert defaults and defaults.group(0).count("v0.7-beta1")==1
s=s.replace(defaults.group(0),defaults.group(0).replace("v0.7-beta1","v0.7-beta2"),1)
migration="  if (typeof cfg.manifestUrl !== 'string' || !cfg.manifestUrl.trim()) cfg.manifestUrl = DEFAULTS.manifestUrl;"
assert s.count(migration)==1
s=s.replace(migration,migration+"\n  if (cfg.manifestUrl === '"+old_url+"') cfg.manifestUrl = DEFAULTS.manifestUrl;\n  if (cfg.manifestUrl === DEFAULTS.manifestUrl) cfg.version = DEFAULTS.version;\n  else if (!Object.prototype.hasOwnProperty.call(load(CFG_KEY, {}) || {}, 'version')) cfg.version = 'v0.7-beta1';")
d.write_bytes(s.replace("1.66.73","1.66.74").encode("utf-8"))
assert d.read_bytes().count(("manifestUrl: '"+new_url+"'").encode())==1
assert d.read_bytes().count(("cfg.manifestUrl === '"+old_url+"'").encode())==1
f=r/"release.json";f.write_bytes(f.read_bytes().replace(b"1.66.73",b"1.66.74"))
f=r/"update-ui.js";s=f.read_bytes().decode("utf-8");start=s.index("<h4>V1.66.71</h4>");end=s.index("</ul>",start)+len("</ul>");s=s[:start]+s[end:];assert s.count("<h4>V1.66.73</h4>")==1;s=s.replace("<h4>V1.66.73</h4>","<h4>V1.66.74</h4><ul><li>호자게임 1.5 신규 콘텐츠 기본 주소 적용</li><li>준비·입장 대기·게임 진행·결과 화면 분리</li><li>교사용 서버 설정 접기 및 게임 진행 화면 정리</li></ul><h4>V1.66.73</h4>",1);f.write_bytes(s.encode("utf-8"))
manifest=json.loads((p/"manifest.json").read_bytes().decode("utf-8-sig"))
for x in manifest["files"]:
    b=(p/"payload"/x["path"]).read_bytes();x.update(sha256=digest(b),bytes=len(b))
(p/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=False,indent=2),encoding="utf-8")
v,b=read_package(p);assert v=="1.66.74" and a.keys()==b.keys()
assert {n for n in a if a[n]!=b[n]}=={"local/TeacherToolsLocal/"+n for n in ["dashboard.html","release.json","update-ui.js"]}
run(["node",str(root/"tools/native-classroom-16674/config.test.cjs"),str(d)],check=True)
with zipfile.ZipFile(tmp/"HOJA-NativeOnly-1.66.74-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
    for f in sorted(p.rglob("*")):
        if f.is_file():z.write(f,f.relative_to(p).as_posix())
print("PASS signed baseline; exact three-file overlay; UI and URL only; release blocked until beta2 signed content and APK are published")
