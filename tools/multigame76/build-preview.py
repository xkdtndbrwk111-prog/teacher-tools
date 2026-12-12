from pathlib import Path
import zipfile,hashlib,re,sys
root=Path(__file__).parent
archive=Path(sys.argv[1]);out=Path(sys.argv[2]);assert hashlib.sha256(archive.read_bytes()).hexdigest()=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
with zipfile.ZipFile(archive) as z:
    dash=z.read("payload/local/TeacherToolsLocal/dashboard.html").decode("utf-8-sig")
assert dash.count('id="openMiniGames"')==1 and dash.count('id="hoja-multigame-board-foundation"')==1
scripts=[(root/n).read_text(encoding="utf-8") for n in ("toolbar.js","shared-roster.js")]
assert all("</script" not in s.lower() for s in scripts)
end=list(re.finditer(r"</body\s*>",dash,re.I));assert len(end)==1
i=end[0].start();out.mkdir(parents=True,exist_ok=True);(out/"dashboard.html").write_text(dash[:i]+'<script id="hoja76-candidate">'+"\n;\n".join(scripts)+'</script>\n'+dash[i:],encoding="utf-8")
print("75 exact baseline -> 76 toolbar candidate")
