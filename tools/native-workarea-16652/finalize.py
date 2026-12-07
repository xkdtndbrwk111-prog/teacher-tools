import json,sys,zipfile,hashlib
from pathlib import Path
d=Path(sys.argv[1]);p=d/"candidate";runtime=p/"payload/local/TeacherToolsLocal";b=runtime/"asset-book-reader-host.zip"
if sys.argv[2]=="reader":
    with zipfile.ZipFile(b,"w",zipfile.ZIP_DEFLATED) as z:
        for f in sorted((d/"reader").rglob("*")):
            if f.is_file():z.write(f,f.relative_to(d/"reader").as_posix())
    s=Path("native-source/tools/webview-lab/native-read-server.cs")
    text=s.read_text(encoding="utf-8-sig");old="20666e7d2c9fc7e28c89f4827258dbcd145f0f39176ea5d16335db8f4b473f6c";assert text.count(old)==1
    s.write_bytes(text.replace(old,hashlib.sha256(b.read_bytes()).hexdigest()).encode("utf-8"))
elif sys.argv[2]=="package":
    m=json.loads((p/"manifest.json").read_bytes().decode("utf-8-sig"))
    for x in m["files"]:
        data=(p/"payload"/x["path"]).read_bytes();x.update(sha256=hashlib.sha256(data).hexdigest(),bytes=len(data))
    (p/"manifest.json").write_text(json.dumps(m,ensure_ascii=False,indent=2),encoding="utf-8")
    with zipfile.ZipFile(d/"HOJA-NativeOnly-1.66.52-TEST-ONLY.zip","w",zipfile.ZIP_DEFLATED) as z:
        for f in sorted(p.rglob("*")):
            if f.is_file():z.write(f,f.relative_to(p).as_posix())
else:raise ValueError("action")
