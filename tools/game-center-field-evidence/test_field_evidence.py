import tempfile
from pathlib import Path
import unittest
from field_evidence import CASES, GAMES, PREFLIGHT, REJOIN_KEYS, review, template, unique_pairs, main

def complete():
    data = template()
    data.update(environment="PHYSICAL", session_date="2026-12-20", server_phones=1)
    data["pins"] = {k: "a"*40 for k in data["pins"]}
    data["artifact_sha256"] = {k: "b"*64 for k in data["artifact_sha256"]}
    for k in PREFLIGHT:
        data["preflight"][k].update(status="PASS", evidence=["synthetic-unit-fixture"])
    for k, (h, b, required) in CASES.items():
        if required:
            data["cases"][k].update(status="PASS", evidence=["synthetic-unit-fixture"], humans=h, bots=b or 0)
        if k.startswith("solo_rotation_"):
            data["cases"][k]["solo_games"] = list(GAMES)
        if k.startswith("active_same_match_rejoin_"):
            data["cases"][k]["rejoin_checks"] = {game: dict.fromkeys(REJOIN_KEYS, True)
                                                   for game in ("bubble", "hockey")}
    return data

class EvidenceTests(unittest.TestCase):
    def test_blank_holds(self):
        errors, blocks, _ = review(template())
        self.assertFalse(errors)
        self.assertTrue(blocks)
    def test_complete_shape_only(self):
        errors, blocks, optional = review(complete())
        self.assertFalse(errors or blocks)
        self.assertTrue(optional)
    def test_synthetic_cannot_pass_physical(self):
        data = complete()
        data["environment"] = "SYNTHETIC"
        self.assertTrue(review(data)[1])
    def test_bot_count(self):
        for key, bots in (("hockey_teacher_21", 0), ("hockey_teacher_22", 1), ("registered_21", True)):
            with self.subTest(key=key):
                data = complete()
                data["cases"][key]["bots"] = bots
                self.assertTrue(review(data)[0])
    def test_actual_human_seats_required(self):
        data = complete()
        data["cases"]["hockey_teacher_21"]["humans"] = 20
        self.assertTrue(review(data)[0])
    def test_no_evidence_no_pass(self):
        for evidence in ([], ["https://invalid"], ["../file"], None):
            data = complete()
            data["cases"]["pair_bubble"]["evidence"] = evidence
            self.assertTrue(review(data)[0])
    def test_preflight_hold(self):
        data = complete()
        data["preflight"]["endpoint_security"]["status"] = "HOLD"
        self.assertTrue(review(data)[1])
    def test_missing_case_invalid(self):
        data = complete()
        del data["cases"]["pair_hockey"]
        self.assertTrue(review(data)[0])
    def test_optional_failure_blocks(self):
        data = complete()
        data["cases"]["friends_parallel_capacity_21"]["status"] = "FAIL"
        self.assertTrue(review(data)[1])
    def test_pin_short_blocks(self):
        data = complete()
        data["pins"]["p5"] = "f891328"
        self.assertTrue(review(data)[1])
    def test_rotation_cannot_skip_game(self):
        data = complete()
        data["cases"]["solo_rotation_22"]["solo_games"] = list(GAMES[:-1])
        self.assertTrue(review(data)[0])
    def test_template_never_overwrites(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "field-report.json"
            self.assertEqual(main(["template", "--output", str(path)]), 0)
            original = path.read_bytes()
            self.assertEqual(main(["template", "--output", str(path)]), 2)
            self.assertEqual(path.read_bytes(), original)
    def test_read_only_reload_not_playable_rejoin(self):
        data = complete()
        data["cases"]["active_same_match_rejoin_21"]["rejoin_checks"]["hockey"]["live_input_after_reload"] = False
        self.assertTrue(review(data)[0])
    def test_old_schema_not_silently_complete(self):
        data = complete()
        data["schema"] = 1
        self.assertTrue(review(data)[0])
    def test_duplicate_json_key(self):
        with self.assertRaises(ValueError):
            unique_pairs([("schema", 1), ("schema", 2)])
    def test_malformed_type(self):
        self.assertTrue(review([])[0])
        data = complete()
        data["cases"]["solo_rotation_21"]["solo_games"] = [{"foo": 1}]
        self.assertTrue(review(data)[0])

if __name__ == "__main__":
    unittest.main()
