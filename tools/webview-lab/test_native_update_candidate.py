import json
import tempfile
import unittest
from pathlib import Path
from native_update_candidate import build, compose, digest, REQUIRED, RELEASE, read_package, mutable

class CandidateTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.root = Path(self.tmp.name)
    def tearDown(self):
        self.tmp.cleanup()
    def package(self, name, version, extra=None):
        root = self.root / name
        root.mkdir()
        (root / "Setup.exe").write_bytes(b"fixed launcher")
        files = {n: b"fixed bytes" for n in REQUIRED}
        files[RELEASE] = json.dumps({"version": version}).encode()
        if extra:
            files.update(extra)
        entries = []
        for rel, data in files.items():
            p = root / "payload" / rel
            p.parent.mkdir(parents=True, exist_ok=True)
            p.write_bytes(data)
            entries.append({"path": rel, "sha256": digest(data), "bytes": len(data)})
        (root / "manifest.json").write_text(json.dumps({
            "schema": "HOJA-FIELD-PILOT-1", "profile": "online", "source": "a"*40,
            "files": entries}), encoding="utf8")
        return root
    def test_delta(self):
        base = self.package("base", "1.66.43")
        next = self.package("next", "1.66.44", {"local/TeacherToolsLocal/dashboard.html": b"changed web"})
        out = self.root / "out"
        report = build(base, next, out)
        self.assertEqual(set(report["changed_files"]), {RELEASE, "local/TeacherToolsLocal/dashboard.html"})
        data = (out / "payload.json").read_bytes()
        m = json.loads(data)
        self.assertEqual(m["channel"], "online-pilot")
        self.assertEqual(m["bases"], [digest((base / "payload" / RELEASE).read_bytes())])
        self.assertEqual(report["payload_sha256"], digest(data))
        self.assertFalse((out / "latest.json").exists())
        for e in m["files"]:
            if mutable(e["path"]):
                self.assertEqual(digest((out / "blobs" / (e["sha256"]+".bin")).read_bytes()), e["sha256"])
        self.assertFalse((out / "blobs" / (digest(b"fixed launcher")+".bin")).exists())
    def test_fixed_native_denied(self):
        base = self.package("base", "1.66.43")
        for i, name in enumerate(["bin/HOJA-Native-Server.exe", "bin/HOJA-Native-Launch-Lab.exe", "bin/WebView2Loader.dll", "local/TeacherToolsLocal/asset-book-reader-host.zip"]):
            target = self.package("target"+str(i), "1.66.44", {name:b"modified"})
            with self.assertRaisesRegex(ValueError, "fixed native"):
                build(base, target, self.root / "out")
        target = self.package("setup-changed", "1.66.44")
        (target / "Setup.exe").write_bytes(b"new setup")
        with self.assertRaisesRegex(ValueError, "Setup.exe changed"):
            build(base, target, self.root / "out")
    def test_overlay_reuses_baseline(self):
        base = self.package("base", "1.66.43")
        overlay = self.root / "overlay"
        for name, data in [(RELEASE, b'{"version":"1.66.44"}'), ("local/TeacherToolsLocal/dashboard.html", b"web update")]:
            f = overlay / name
            f.parent.mkdir(parents=True, exist_ok=True)
            f.write_bytes(data)
        target = compose(base, overlay, self.root / "composed")
        report = build(base, target, self.root / "out")
        self.assertEqual(set(report["changed_files"]), {RELEASE,"local/TeacherToolsLocal/dashboard.html"})
        self.assertEqual((base/"Setup.exe").read_bytes(), (target/"Setup.exe").read_bytes())
        f = overlay / "bin/HOJA-Native-Server.exe"
        f.parent.mkdir()
        f.write_bytes(b"bad")
        with self.assertRaisesRegex(ValueError, "non-web"):
            compose(base, overlay, self.root / "denied")
    def test_data_and_static_excluded(self):
        for i, name in enumerate(["local/TeacherToolsLocal/coins.log",
            "bin/field-game.zip", "bin/HOJA-Field-Static.exe", "bin/field-manager.zip",
            "local/TeacherToolsLocal/seating.json"]):
            p = self.package(str(i), "1.66.43", {name:b"private"})
            with self.assertRaises(ValueError):
                read_package(p)
    def test_tamper(self):
        p = self.package("base", "1.66.43")
        (p / "payload" / RELEASE).write_bytes(b"tamper")
        with self.assertRaises(ValueError):
            read_package(p)
    def test_inventory_drift_and_replay(self):
        base = self.package("base", "1.66.43")
        same = self.package("same", "1.66.43")
        new = self.package("new", "1.66.44", {"bin/LICENSE.txt":b"license"})
        for p in (same, new):
            with self.assertRaises(ValueError):
                build(base, p, self.root / "out")
        self.assertFalse((self.root / "out").exists())

if __name__ == "__main__":
    unittest.main()
