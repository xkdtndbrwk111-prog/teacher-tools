import json,sys
from pathlib import Path
here=Path(__file__).resolve().parent
root=here.parent.parent
n=root/'native-source'
runtime=Path(sys.argv[1])
files={'host':n/'tools/multimedia/book-reader-host.cs','server':n/'tools/webview-lab/native-read-server.cs','dashboard':runtime/'dashboard.html','ui':runtime/'update-ui.js'}
for name,edits in json.loads((here/'patches.json').read_text(encoding='utf-8')).items():
    p=files[name];s=p.read_text(encoding='utf-8-sig')
    for e in edits:
        a,b=e['old'].replace('\r\n','\n'),e['new'].replace('\r\n','\n')
        assert s.count(a)==e['count'],(name,a[:100],s.count(a))
        s=s.replace(a,b)
    p.write_bytes(s.encode('utf-8'))
    print('PASS exact anchors',name)
