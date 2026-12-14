import hashlib,json,sys,zipfile
from pathlib import Path
base,combined,out=map(Path,sys.argv[1:4])
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
assert sha(base)=="25dac8c760533c1ee487f3f36922783d8f08b578b09e99df0062ceca13552eb3"
assert sha(combined)=="d1f8e9aa29e558dd2bcd55f36f9fd0f4aa19dc5ca25e32a5b1392d911b1ae59a"
out.mkdir(parents=True,exist_ok=False)
with zipfile.ZipFile(base) as z:z.extractall(out/"foundation75")
with zipfile.ZipFile(combined) as z:
    snap=z.read("snapshot-TEST-KEY-ONLY.json")
    d=json.loads(snap)
    assert d["version"]=="1.66.76" and len(d["files"])==34
    feed=out/"snapshot76";feed.mkdir();(feed/"blobs").mkdir()
    for f in d["files"]:
        h=f["sha256"];assert len(h)==64 and all(c in "0123456789abcdef" for c in h)
        b=z.read("blobs/"+h+".bin")
        assert hashlib.sha256(b).hexdigest()==h and len(b)==f["bytes"]
        (feed/"blobs"/(h+".bin")).write_bytes(b)
    (feed/"snapshot-TEST-KEY-ONLY.json").write_bytes(snap)
print("PASS exact 75 foundation and exact combined 76 blobs staged; unsigned")
