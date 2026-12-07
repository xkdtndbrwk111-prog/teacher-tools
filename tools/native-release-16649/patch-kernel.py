import json
from pathlib import Path
p=Path('native-source/tools/webview-lab/native-update-kernel.cs')
s=p.read_text(encoding='utf-8-sig')
for e in json.loads(Path('tools/native-immediate-update/patches.json').read_text(encoding='utf-8'))[p.name]:
    assert s.count(e['old'])==e['count']
    s=s.replace(e['old'],e['new'])
p.write_text(s,encoding='utf-8')
