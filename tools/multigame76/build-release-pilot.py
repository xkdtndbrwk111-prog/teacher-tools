from pathlib import Path
import zipfile,hashlib,re,sys,json
from bundle_room_qr import bundle
root=Path(__file__).parent;archive=Path(sys.argv[1]);out=Path(sys.argv[2])
assert hashlib.sha256(archive.read_bytes()).hexdigest()=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
prefix="payload/local/TeacherToolsLocal/"
with zipfile.ZipFile(archive) as z:
    dash=z.read(prefix+"dashboard.html").decode("utf-8-sig")
    release=json.loads(z.read(prefix+"release.json"))
    update=z.read(prefix+"update-ui.js").decode("utf-8")
assert release["version"]=="1.66.75" and dash.count('id="hoja-multigame-board-foundation"')==1
hockey=root.parent/"hockey-board-candidate"
hockey_js=(hockey/"hockey-board.js").read_text(encoding="utf-8")
hockey_css=(hockey/"hockey-board.css").read_text(encoding="utf-8")
dual_hockey="if(window.__hojaDualTransportTrial===true){\n"+hockey_js+"\n;(()=>{const s=document.createElement(\"style\");s.textContent="+json.dumps(hockey_css)+";document.head.append(s)})();\n}"
scripts=[dual_hockey,bundle(root.parents[1])]+[(root/n).read_text(encoding="utf-8") for n in ("toolbar.js","shared-roster.js","native-room-adapter.js","room-workspace.js","room-workspace-mount.js","native-webview-bootstrap.js")]
assert all("</script" not in s.lower() for s in scripts)
dash=dash.replace("1.66.75","1.66.76")
end=list(re.finditer(r"</body\s*>",dash,re.I));assert len(end)==1
i=end[0].start();payload='<script id="hoja76-release-pilot">if(window.__hojaReleasePilot===true){\n'+"\n;\n".join(scripts)+'\n}</script>\n'
out.mkdir(parents=True,exist_ok=True)
(out/"dashboard.html").write_text(dash[:i]+payload+dash[i:],encoding="utf-8")
release["version"]="1.66.76";release["release"]=release["release"].replace("-V1.66.75-","-V1.66.76-")
(out/"release.json").write_text(json.dumps(release,ensure_ascii=False,separators=(",",":")),encoding="utf-8")
start=update.index("<h4>V1.66.73</h4>");end=update.index("</ul>",start)+len("</ul>");update=update[:start]+update[end:]
anchor="<h4>V1.66.75</h4>";assert update.count(anchor)==1
update=update.replace(anchor,"<h4>V1.66.76</h4><ul><li>퍼즐버블 멀티게임 시험 기능 (기본 꺼짐)</li><li>메인 서버폰 직접 연결 · 기존 기능 유지</li></ul>"+anchor)
(out/"update-ui.js").write_text(update,encoding="utf-8")
print("RELEASE_PILOT_WEB_READY default-off, existing HOJA1.5 retained")
