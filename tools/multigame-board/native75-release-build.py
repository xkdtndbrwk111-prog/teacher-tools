"""Create the exact unsigned 75 manual-install foundation; no keys or publication."""
import base64,json,sys,zipfile,shutil,re
from pathlib import Path
root=Path.cwd();sys.path.insert(0,str(root/"native-source/tools/webview-lab"))
from native_dual_track import verify_signature
from native_update_candidate import read_package,digest,RELEASE,program
out=Path(sys.argv[1]);setup=Path(sys.argv[2]);out.mkdir(parents=True,exist_ok=False)
feed=root/"stable/native-v1";archive=feed/"HOJA-NativeOnly-1.66.74.zip"
assert digest(archive.read_bytes())=="cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123"
signed74=(feed/"latest.json").read_bytes();e=json.loads(signed74)
raw=base64.b64decode(e["payload"],validate=True);verify_signature(raw,base64.b64decode(e["signature"],validate=True));oldSnapshot=json.loads(raw)
base=out/"base";base.mkdir()
with zipfile.ZipFile(archive) as z:
    names=z.namelist();assert len(names)==len(set(names)) and z.testzip() is None
    assert all(not Path(n).is_absolute() and ".." not in Path(n).parts and chr(92) not in n for n in names)
    z.extractall(base)
v,a=read_package(base);assert v==oldSnapshot["version"]=="1.66.74" and len(a)==33
assert {x["path"]:x["sha256"] for x in oldSnapshot["files"]}=={n:digest(b) for n,b in a.items()}
package=out/"package";shutil.copytree(base,package)
prefix="local/TeacherToolsLocal/"
dash=a[prefix+"dashboard.html"].decode("utf-8-sig")
# Only the tested HOJA1.5 adapter is enabled. No trial native API or puzzle transport ships.
scripts=root/"tools/multigame-board"
display=(scripts/"board-display.js").read_text(encoding="utf-8")
games=(scripts/"board-games.js").read_text(encoding="utf-8")
old="['puzzle-bubble','퍼즐버블','생존 경쟁',true]"
assert games.count(old)==1
games=games.replace(old,"['puzzle-bubble','퍼즐버블','생존 경쟁',false]")
old="open(returnToMatch,getInvites,context){hideQR();"
assert display.count(old)==1
display=display.replace(old,"open(returnToMatch,getInvites,context){if(context?.gameId!=='hoja15'||typeof context.readSnapshot!=='function')return;hideQR();")
# Retain all 74 original functions. Add only chooser and the shared HOJA display.
for old,new in [
    ("if (op === 'end') say","if (op === 'start' && round?.phase === 'running') window.HojaGameHub?.showHoja();\n    if (op === 'end') say"),
    ("if(e.key!=='Escape')return;const top=[board,sq,panel]","if(e.key!=='Escape'||(document.getElementById('hojaDisplayOverlay')&&!document.getElementById('hojaDisplayOverlay').hidden))return;const top=[board,sq,panel]"),
    ("return { pair: !!pair, round, status: lastStatus, results };","return { pair: !!pair, round, status: lastStatus, results, needsSync };")
]:
    assert dash.count(old)==1,old
    dash=dash.replace(old,new)
menu="""(()=>{const a=document.getElementById('openMiniGames');if(!a)return;const b=document.createElement('button');b.type='button';b.id='hojaMultiOpen';b.textContent='멀티게임';a.after(b);})();"""
assert all("</script" not in s.lower() for s in (menu,display,games))
end=list(re.finditer(r"</body\s*>",dash,re.I));assert len(end)==1
pos=end[0].start();dash=dash[:pos]+'<script id="hoja-multigame-board-foundation">'+menu+'\n;\n'+display+'\n;\n'+games+'</script>\n'+dash[pos:]
dash=dash.replace("1.66.74","1.66.75")
b=dict(a);b[prefix+"dashboard.html"]=dash.encode("utf-8")
release=json.loads(a[RELEASE].decode("utf-8-sig"));release["version"]="1.66.75";release["release"]=release["release"].replace("-V1.66.74-","-V1.66.75-")
b[RELEASE]=json.dumps(release,ensure_ascii=False,separators=(",",":")).encode("utf-8")
update=a[prefix+"update-ui.js"].decode("utf-8")
start=update.index("<h4>V1.66.72</h4>");end=update.index("</ul>",start)+len("</ul>");update=update[:start]+update[end:]
anchor="<h4>V1.66.74</h4>";assert update.count(anchor)==1
update=update.replace(anchor,"<h4>V1.66.75</h4><ul><li>최초 1회 수동 설치 · 이후 네이티브 실행 파일까지 서명 자동 업데이트</li><li>공통 멀티게임 메뉴와 호자게임 1.5 전광판</li><li>퍼즐버블 및 다른 멀티게임은 서버 연동 준비 중</li></ul>"+anchor)
assert re.findall(r"<h4>V([0-9.]+)</h4>",update)==["1.66.75","1.66.74","1.66.73"]
b[prefix+"update-ui.js"]=update.encode("utf-8")
assert {n for n in a if a[n]!=b[n]}=={prefix+n for n in ("dashboard.html","release.json","update-ui.js")}
for n,v in b.items():(package/"payload"/n).write_bytes(v)
manifest=json.loads((base/"manifest.json").read_bytes().decode("utf-8-sig"))
manifest["files"]=[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(b.items())]
(package/"manifest.json").write_text(json.dumps(manifest,ensure_ascii=True,separators=(",",":")),encoding="utf-8")
shutil.copyfile(setup,package/"Setup.exe")
(package/"migration-source-signed.json").write_bytes(signed74)
(package/"READ-ME.md").write_text("""# 호자보드 V1.66.75\n\n이번 버전은 자동 업데이트 기반판입니다. 기존 사용자는 1.66.74에서 호자보드를 완전히 종료하고 압축을 모두 푼 뒤 Setup.exe를 실행해 1회 전환합니다. 기존 교실 자료와 설정은 보존되고 이전 설치는 별도 백업됩니다. 75 이후에는 서명된 실행 파일과 DLL을 포함하여 자동 업데이트합니다. 호자게임 1.5는 기존 연결 방식을 사용합니다. 퍼즐버블과 다른 실시간 게임은 서버 연결 준비 중입니다. 이전 버전 사용자라면 먼저 공식 74로 업데이트하세요.\n\n전환 중 전원이 꺼진 경우 동일한 압축 해제 폴더의 Setup.exe를 다시 실행하세요. 정상 실행 후 바탕화면의 호자보드 바로가기를 이용하세요. 이전 설치 백업에는 교실 자료가 있으므로 공용 PC 인계 시 별도로 관리하세요.\n""",encoding="utf-8")
v,check=read_package(package);assert v=="1.66.75" and check==b
assert (package/"Setup.exe").read_bytes()[:2]==b"MZ"
assert (package/"Setup.exe").read_bytes()!=(base/"Setup.exe").read_bytes()
migration={"schema":"HOJA-NATIVE-MIGRATION-2","from":"1.66.74","fromReleaseSha256":digest(a[RELEASE]),"fromSnapshotSha256":digest(signed74),"fromSetupSha256":digest((base/"Setup.exe").read_bytes()),"to":"1.66.75","manifestSha256":digest((package/"manifest.json").read_bytes()),"setupSha256":digest((package/"Setup.exe").read_bytes())}
files={**b,"Setup.exe":(package/"Setup.exe").read_bytes()}
snapshot={"schema":"TT-NATIVE-SNAPSHOT-2","channel":"native-v2","kernel":2,"version":"1.66.75","bases":[digest(b[RELEASE])],"files":[{"path":n,"sha256":digest(v),"bytes":len(v)} for n,v in sorted(files.items())]}
assert len(snapshot["files"])==34 and all(program(n) or n=="Setup.exe" for n in files)
for name,obj in (("migration",migration),("snapshot",snapshot)):
    (out/(name+".json")).write_text(json.dumps(obj,ensure_ascii=True,separators=(",",":")),encoding="ascii")
report={"version":"1.66.75","base":"1.66.74","scope":"native-v2-foundation","puzzleBubbleAvailable":False,"setup_sha256":migration["setupSha256"],"migration_sha256":digest((out/"migration.json").read_bytes()),"snapshot_sha256":digest((out/"snapshot.json").read_bytes()),"dashboard_sha256":digest(b[prefix+"dashboard.html"]),"source":__import__("os").environ.get("GITHUB_SHA","")}
(out/"report.json").write_text(json.dumps(report,indent=2),encoding="utf-8")
shutil.rmtree(base)
print("NATIVE75_UNSIGNED_FOUNDATION_READY",json.dumps(report))
