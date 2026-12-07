import json
from pathlib import Path
here=Path(__file__).resolve().parent;root=here.parent.parent
native=root/'native-source/tools/webview-lab'
old=json.loads((root/'tools/native-immediate-update/patches.json').read_text(encoding='utf-8'))
new=json.loads((here/'updater-patches.json').read_text(encoding='utf-8'))
for name,edits in new.items():
    path=native/name;s=path.read_text(encoding='utf-8-sig')
    for e in old.get(name,[])+edits:
        a,b=e['old'].replace('\r\n','\n'),e['new'].replace('\r\n','\n')
        assert s.count(a)==e['count'],(name,a[:100],s.count(a))
        s=s.replace(a,b)
    path.write_bytes(s.encode('utf-8'))
    print('PASS managed native update patch',name)
