import tempfile
import unittest
from pathlib import Path
from stage_release import metadata

class StagingTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.apk = Path(self.tmp.name) / "mock.apk"
        self.apk.write_bytes(b"synthetic metadata test only")
        self.cert = "a" * 64
        self.package = "kr.hoja.classroom.lab"
        self.badging = "package: name='kr.hoja.classroom.lab' versionCode='21' versionName='0.17-beta1'"
        self.verify = "Signer #1 certificate SHA-256 digest: " + self.cert

    def stage(self, **kw):
        return metadata(self.apk, kw.get("badging", self.badging), kw.get("verification", self.verify),
                        self.package, self.cert, kw.get("previous"))

    def test_installer_contract(self):
        r = self.stage()
        self.assertEqual((r["schema"], r["status"], r["version"], r["file"]), (1, "ready", "0.17-beta1", "HOJA-Classroom.apk"))
        self.assertEqual(r["bytes"], self.apk.stat().st_size)
        self.assertEqual(len(r["sha256"]), 64)
        self.assertEqual(self.stage(previous=r), r)

    def test_reject_untrusted_signer(self):
        with self.assertRaises(ValueError):
            self.stage(verification=self.verify.replace(self.cert, "b"*64))

    def test_reject_debuggable(self):
        with self.assertRaises(ValueError):
            self.stage(badging=self.badging + "\napplication-debuggable")

    def test_reject_wrong_package(self):
        with self.assertRaises(ValueError):
            self.stage(badging=self.badging.replace(self.package, "other.app"))

    def test_reject_downgrade(self):
        with self.assertRaises(ValueError):
            self.stage(previous={**self.stage(), "versionCode":22})

    def test_reject_same_version_different_bytes(self):
        prior = self.stage()
        self.apk.write_bytes(b"different bytes")
        with self.assertRaises(ValueError):
            self.stage(previous=prior)

    def test_reject_changed_cert(self):
        with self.assertRaises(ValueError):
            self.stage(previous={**self.stage(), "signingCertSha256":"b"*64})

    def test_reject_missing_previous_identity(self):
        with self.assertRaises(ValueError):
            self.stage(previous={"version":"0.17-beta1"})

if __name__ == "__main__":
    unittest.main()
