"""Exercise the packaged native server with disposable synthetic coin ledgers."""
import base64, concurrent.futures, json, os, pathlib, shutil, subprocess, sys, tempfile, time, urllib.request, urllib.error, uuid
assert os.environ.get("GITHUB_ACTIONS") == "true"
package = pathlib.Path(sys.argv[1])
lab = pathlib.Path(tempfile.gettempdir()) / ("hoja-webview-lab-" + uuid.uuid4().hex)
local = lab / "local"
store = local / "TeacherToolsLocal"
store.mkdir(parents=True)
shutil.copyfile(package / "payload/local/TeacherToolsLocal/release.json", store / "release.json")
for flag in ("coin-write-fixture.flag", "field-pilot.flag", "field-online.flag"):
    (lab / flag).touch()
env = dict(os.environ, HOJA_LAB_ROOT=str(lab), LOCALAPPDATA=str(local))
url = "http://127.0.0.1:17439"
def request(path, body=None, headers=None):
    h = {"Sec-Fetch-Site": "same-origin", "Origin": url}
    h.update(headers or {})
    req = urllib.request.Request(url + path, data=body, headers=h)
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, r.headers, r.read()
    except urllib.error.HTTPError as r:
        return r.code, r.headers, r.read()
def row(id, amount, cls="A", kind="grant"):
    return dict(type=kind, cls=cls, id=id, name=id, amount=amount, at="2026-12-03T00:00:00Z")
def lines(*rows):
    return ("\n".join(json.dumps(r, separators=(",", ":")) for r in rows)+"\n").encode()
def ledger():
    s,h,b = request("/api/coins")
    assert s == 200
    return h["X-TT-Coin-Revision"], b
def post(rev, *rows):
    return request("/api/coins", base64.b64encode(lines(*rows)), {"X-TT-Coin-Revision":rev,"Content-Type":"text/plain"})[0]
def amounts(data, id):
    return [r["amount"] for r in map(json.loads, data.splitlines()) if r.get("id")==id]
def start():
    p=subprocess.Popen([str(package/"payload/bin/HOJA-Native-Server.exe"),"--lab-coin-server"],env=env)
    for _ in range(100):
        if p.poll() is not None:
            raise RuntimeError("native server exited before readiness")
        if (lab/"native-read-server.ready").exists():
            return p
        time.sleep(.1)
    p.kill()
    p.wait()
    raise RuntimeError("native server startup timeout")
def stop(p):
    (lab/"native-read-server.stop").touch()
    try: p.wait(timeout=15)
    except subprocess.TimeoutExpired:
        p.kill()
        p.wait()
    for name in ("native-read-server.stop","native-read-server.ready"):
        (lab/name).unlink(missing_ok=True)
seed=lines(row("old",-2.5),row("s",1),row("t",0))
(store/"coins.log").write_bytes(seed)
p=None
try:
    p=start()
    rev,data=ledger()
    assert data.startswith(seed) and amounts(data,"old")==[-2.5,2.5]
    assert json.loads(data.splitlines()[-1])["source"]=="nonnegative-migration"
    print("PASS historical migration retains original rows and corrects balance")
    assert post(rev,row("t",-.5,kind="spend"))==422
    assert post(rev,row("s",-.5,kind="spend"),row("t",-.5,kind="spend"))==422
    assert ledger()==(rev,data)
    print("PASS insufficient solo and atomic multi-player rejection")
    with concurrent.futures.ThreadPoolExecutor(max_workers=2) as pool:
        a=pool.submit(post,rev,row("s",-1,kind="spend"))
        b=pool.submit(post,rev,row("s",-1,kind="spend"))
        assert sorted([a.result(),b.result()])==[200,409]
    rev,data=ledger()
    assert sum(amounts(data,"s"))==0 and amounts(data,"s")==[1,-1]
    assert post(rev,row("s",-.5,kind="spend"))==422
    assert ledger()==(rev,data)
    print("PASS simultaneous exact-balance charges: one success, one stale rejection, no overdraft")
    stop(p);p=None
    p=start()
    assert ledger()==(rev,data)
    print("PASS restart is idempotent")
    token=json.loads(request("/api/backup/token")[2])["token"]
    past=lines(row("restored",-3),row("positive",2))
    doc=dict(format="teacher-tools-server-files",version=1,mode="with-students",files={"coins.log":base64.b64encode(past).decode()})
    assert request("/api/backup/restore",json.dumps(doc).encode(),{"X-TT-Backup-Token":token,"Content-Type":"application/json"})[0]==200
    rev,data=ledger()
    assert data.startswith(past) and amounts(data,"restored")==[-3,3] and amounts(data,"positive")==[2]
    assert post(rev,row("restored",-.5,kind="spend"))==422
    assert ledger()==(rev,data)
    print("PASS negative historical backup normalization and subsequent debit refusal")
finally:
    if p is not None: stop(p)
    shutil.rmtree(lab)
