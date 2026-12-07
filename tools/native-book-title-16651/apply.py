import json,sys
from pathlib import Path
here=Path(__file__).resolve().parent
root=here.parent.parent
n=root/'native-source'
runtime=Path(sys.argv[1])
files={'host':n/'tools/multimedia/book-reader-host.cs','server':n/'tools/webview-lab/native-read-server.cs','dashboard':runtime/'dashboard.html','ui':runtime/'update-ui.js'}
for name,p in files.items():
    s=p.read_text(encoding='utf-8-sig')
    for location in ([root/'tools/native-book-editor-16650/patches.json'] if name in ('host','server') else [])+[here/'patches.json']:
        for e in json.loads(location.read_text(encoding='utf-8'))[name]:
            a,b=e['old'].replace('\r\n','\n'),e['new'].replace('\r\n','\n')
            assert s.count(a)==e['count'],(name,a[:100],s.count(a))
            s=s.replace(a,b)
    p.write_bytes(s.encode('utf-8'))
    print('PASS exact anchors',name)
