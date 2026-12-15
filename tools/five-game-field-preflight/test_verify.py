import io,json,unittest,zipfile
import verify as v

def z(data):
    b=io.BytesIO()
    with zipfile.ZipFile(b,"w") as q:
        for k,x in data.items():q.writestr(k,x)
    return zipfile.ZipFile(b)
def windows():
    payload={f"payload/bin/f{i}":b"x" for i in range(33)}
    dual={"hoja-board-dual-provision.exe":b"mock","provision_pair_local.py":b"mock"}
    def entry(name,data):return {"path":name,"bytes":len(data),"sha256":v.digest(data)}
    m={"kind":"isolated-field-test-NOT-RELEASE","publishReady":False,"dualTrial":True,"extraRosterTrial":True,"p5Candidate":v.P5,"gameCandidate":v.GAME,"androidCandidate":v.ANDROID,"androidPackage":v.PACKAGE,"trialSeatsPerGame":2,"provisionSchema":"HOJA-PROVISION-2","files":[entry(n.removeprefix("payload/"),b) for n,b in payload.items()],"dualFiles":[entry(n,b) for n,b in dual.items()]}
    return {**payload,**dual,"field-inventory.json":json.dumps(m),"Run-Dual-Isolated.ps1":b"mock"}
def android():
    libs={f"lib/arm64-v8a/libhoja_{n}.so":n.encode() for n in ("p5","game")}
    buf=io.BytesIO()
    with zipfile.ZipFile(buf,"w") as apk:
        for n,b in libs.items():apk.writestr(n,b)
    data={v.APK:buf.getvalue(),"P5_SOURCE_COMMIT":v.P5.encode(),"GAME_SOURCE_COMMIT":v.GAME.encode(),"badging.txt":("package: name='"+v.PACKAGE+"' versionName='0.19-rc1-five-game-synthetic'").encode(),"signer.txt":("Signer #1 certificate SHA-256 digest: "+"a"*64).encode(),"provision-encrypted.mjs":b"mock"}
    hashes={**data,**{n.rsplit("/",1)[-1]:b for n,b in libs.items()}}
    data["SHA256SUMS"]="".join(v.digest(b)+"  "+n+"\n" for n,b in hashes.items()).encode()
    return data
class Tests(unittest.TestCase):
    def test_match(self):
        with z(windows()) as w:v.check_windows(w,v.zipfiles(w))
        with z(android()) as a:self.assertEqual(v.check_android(a,v.zipfiles(a)),"a"*64)
    def test_pin(self):
        d=windows();m=json.loads(d["field-inventory.json"]);m["androidCandidate"]="wrong";d["field-inventory.json"]=json.dumps(m)
        with z(d) as w,self.assertRaises(ValueError):v.check_windows(w,v.zipfiles(w))
    def test_tamper(self):
        d=android();d[v.APK]=b"tampered"
        with z(d) as a,self.assertRaises(ValueError):v.check_android(a,v.zipfiles(a))
    def test_path(self):
        with z({"../escape":b"x"}) as w,self.assertRaises(ValueError):v.zipfiles(w)
        with z({"foo":b"x","FOO":b"x"}) as w,self.assertRaises(ValueError):v.zipfiles(w)
if __name__=="__main__":unittest.main()
