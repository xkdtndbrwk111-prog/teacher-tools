import hashlib
import json
import tempfile
import unittest
from pathlib import Path
from provenance import APK_BUILD_FIELDS, KIT_BUILD_FIELDS, EXTRA, compare, check_files, unique_object

def fixture(scope="school_baseline"):
    keys = set(APK_BUILD_FIELDS + KIT_BUILD_FIELDS)
    if scope == "game_center":
        keys.update(EXTRA)
    expected = {}
    for i, key in enumerate(sorted(keys), 1):
        expected[key] = (f"{i:040x}" if key.endswith("_commit") else f"{i:064x}" if key.endswith("_sha256")
                         else "kr.example.test" if key == "package" else i)
    data = {"schema": 1, "scope": scope, "evidence_kind": "CI_RECORD", "expected": expected,
            "apk_notice": {k: expected[k] for k in APK_BUILD_FIELDS},
            "kit_notice": {k: expected[k] for k in KIT_BUILD_FIELDS}}
    if scope == "game_center":
        data["frontend_evidence"] = {k: expected[k] for k in EXTRA}
        data["apk_notice"]["frontend_commit"] = expected["frontend_commit"]
        data["kit_notice"]["frontend_commit"] = expected["frontend_commit"]
    return data

class Gate(unittest.TestCase):
    def test_valid_records(self):
        for scope in ("school_baseline", "game_center"):
            self.assertEqual(compare(fixture(scope)), [])
    def test_known_school_pin_mismatch(self):
        data = fixture()
        real = "bc6bf3b577b83d269213f9ec7816b062ce352016"
        data["expected"]["p5_commit"] = data["apk_notice"]["p5_commit"] = real
        data["kit_notice"]["p5_commit"] = "fde9e0d8f902f4c3222e230096419c35b539e319"
        self.assertIn("cross-notice.p5_commit: mismatch", compare(data))
    def test_recorded_school_candidate_holds(self):
        record = json.loads(Path(__file__).with_name("school_record_20261220.json").read_text(encoding="utf-8"))
        self.assertEqual(set(compare(record)), {
            "kit_notice.p5_commit: mismatch against approved expected record",
            "cross-notice.p5_commit: mismatch",
        })
    def test_changed_apk_signer(self):
        data = fixture()
        data["apk_notice"]["signer_sha256"] = "f"*64
        self.assertTrue(compare(data))
    def test_wrong_artifact_run_and_host(self):
        for key, value in (("android_artifact", 999), ("android_run", 999), ("game_commit", "f"*40),
                           ("apk_sha256", "f"*64)):
            data = fixture()
            data["kit_notice"][key] = value
            self.assertIn("cross-notice."+key+": mismatch", compare(data))
    def test_no_independent_source(self):
        data = fixture()
        del data["apk_notice"]
        self.assertTrue(compare(data))
    def test_school_record_cannot_claim_game_center(self):
        data = fixture()
        data["scope"] = "game_center"
        self.assertTrue(compare(data))
    def test_wrong_frontend_commit(self):
        data = fixture("game_center")
        data["frontend_evidence"]["frontend_commit"] = data["expected"]["game_commit"]
        self.assertIn("frontend_evidence.frontend_commit: mismatch against approved expected record", compare(data))
    def test_isolated_ci_cannot_prove_bundled_frontend(self):
        data = fixture("game_center")
        del data["apk_notice"]["frontend_commit"]
        self.assertTrue(compare(data))
        data = fixture("game_center")
        data["kit_notice"]["frontend_commit"] = data["expected"]["game_commit"]
        self.assertIn("cross-notice.frontend_commit: mismatch", compare(data))
    def test_not_physical_approval(self):
        data = fixture()
        data["evidence_kind"] = "PHYSICAL"
        self.assertTrue(compare(data))
        data["evidence_kind"] = "CI_RECORD"
        data["physical_pass"] = True
        self.assertTrue(compare(data))
    def test_invalid_short_pin_or_boolean_id(self):
        data = fixture()
        data["apk_notice"]["android_commit"] = "31358303"
        data["apk_notice"]["android_run"] = True
        self.assertTrue(compare(data))
    def test_duplicate_input_key(self):
        with self.assertRaises(ValueError):
            unique_object([("scope", "school_baseline"), ("scope", "game_center")])
    def test_file_hash_and_no_mutation(self):
        data = fixture()
        with tempfile.TemporaryDirectory() as folder:
            p = Path(folder)/"trial.apk"
            p.write_bytes(b"fake test bytes")
            digest = hashlib.sha256(p.read_bytes()).hexdigest()
            data["expected"]["apk_sha256"] = digest
            self.assertEqual(check_files(data, {"apk": p}), [])
            self.assertTrue(check_files(data, {"apk": p, "windows_archive": p}))
            self.assertEqual(p.read_bytes(), b"fake test bytes")

if __name__ == "__main__":
    unittest.main()
