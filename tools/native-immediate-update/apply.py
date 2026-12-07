import json,sys
from pathlib import Path
patches=json.loads(Path(__file__).with_name("patches.json").read_text(encoding="utf-8"))
native=Path(sys.argv[1]);runtime=Path(sys.argv[2])
for name,edits in patches.items():
    p=(runtime if name.endswith(".js") else native)/name
    raw=p.read_bytes()
    s=raw.decode("utf-8-sig")
    # Normalize checkout EOL for deterministic anchored patching.
    s=s.replace("\r\n","\n")
    for edit in edits:
        old=edit["old"].replace("\r\n","\n")
        new=edit["new"].replace("\r\n","\n")
        assert s.count(old)==edit["count"],(name,old[:100],s.count(old))
        s=s.replace(old,new)
    p.write_bytes(s.encode("utf-8"))
    print("PASS exact anchors",name)
