"""Verify published beta2 content and APK against pinned identities, before signing board."""
import base64,hashlib,json,subprocess,tempfile,urllib.request
from pathlib import Path
from urllib.parse import urlsplit
root=Path("stable")
host="https://xkdtndbrwk111-prog.github.io/teacher-tools/"
rel="stable/hoja15-live/v0.7-beta2/"
def sha(b):return hashlib.sha256(b).hexdigest()
def fetch(url):
    with urllib.request.urlopen(url,timeout=60) as f:
        assert f.geturl()==url, "unexpected redirect"
        return f.read()
envelope=(Path(rel)/"manifest.json").read_bytes()
assert fetch(host+rel+"manifest.json")==envelope
e=json.loads(envelope);assert e["keyId"]=="hoja-content-2026-1"
raw=base64.b64decode(e["payload"],validate=True);sig=base64.b64decode(e["signature"],validate=True)
with tempfile.TemporaryDirectory() as tmp:
    d=Path(tmp);(d/"key.der").write_bytes(bytes.fromhex("302a300506032b6570032100")+base64.b64decode("WFr0p+z8bWhQ2Hftm+bVUzit4lQ4+FFIodV2muM0eJM="))
    (d/"payload").write_bytes(raw);(d/"sig").write_bytes(sig)
    subprocess.run(["openssl","pkeyutl","-verify","-pubin","-keyform","DER","-inkey",str(d/"key.der"),"-rawin","-in",str(d/"payload"),"-sigfile",str(d/"sig")],check=True)
p=json.loads(raw)
assert p["schema"]==1 and p["contentId"]=="hoja15-live" and p["version"]=="v0.7-beta2" and p["minServer"]=="0.17" and p["questionCompatibility"]=="hoja15-HOJA15-REMOTE-38-20261129-R5"
assert len(p["files"])==45 and len({f["path"] for f in p["files"]})==45
for f in p["files"]:
    n=f["path"];assert n and not Path(n).is_absolute() and ".." not in Path(n).parts and "\\" not in n
    assert f["url"]==host+rel+n
    b=(Path(rel)/n).read_bytes();assert sha(b)==f["sha256"] and len(b)==f["size"]
    assert fetch(f["url"])==b
a=(root/"android-v1/installer.json").read_bytes();m=json.loads(a)
assert m["version"]=="0.18-beta1" and m["versionCode"]==23 and m["packageName"]=="kr.hoja.classroom" and m["signingCertSha256"]=="918fe9d405c9876cab1b65cfbc0d33d3a16f5a973c6739d011fae7a48d7c3676"
assert m["sha256"]=="17026eabf0a1a74fb6ca6675b0ba56afd6007212f3c5e72588ac3b96ba52aadb" and m["file"]=="HOJA-Classroom.apk"
b=(root/"android-v1"/m["file"]).read_bytes();assert len(b)==m["bytes"] and sha(b)==m["sha256"]
assert fetch(host+"stable/android-v1/installer.json")==a
assert fetch(host+"stable/android-v1/"+m["file"])==b
print("PASS production Ed25519, all 45 repository and live content files, APK and live installer identity")
