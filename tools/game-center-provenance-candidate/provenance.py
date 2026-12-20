"""Offline consistency check for independently collected build evidence; never field approval."""
import argparse
import hashlib
import json
import re
import sys
from pathlib import Path

PINS = ("android_commit", "p5_commit", "game_commit")
APK_FIELDS = PINS + ("package", "android_run", "android_artifact", "apk_sha256")
KIT_FIELDS = APK_FIELDS + ("board_commit", "windows_run", "windows_artifact",
                           "launcher_sha256", "broker_sha256", "inventory_sha256")
APK_BUILD_FIELDS = APK_FIELDS + ("apk_archive_sha256", "p5_lib_sha256", "signer_sha256")
KIT_BUILD_FIELDS = KIT_FIELDS + ("windows_archive_sha256",)
SCOPE = ("school_baseline", "game_center")
EXTRA = ("frontend_commit", "frontend_ci_run")

def format_value(key, value):
    if key.endswith("_commit"):
        return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{40}", value) is not None
    if key.endswith("_sha256"):
        return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None
    if key.endswith(("_run", "_artifact")):
        return type(value) is int and value > 0
    if key == "package":
        return isinstance(value, str) and re.fullmatch(r"[a-zA-Z0-9_]+(?:\.[a-zA-Z0-9_]+)+", value) is not None
    return False

def compare(record):
    errors = []
    if not isinstance(record, dict):
        return ["record: expected object"]
    scope = record.get("scope")
    if scope not in SCOPE:
        errors.append("scope: invalid")
    if record.get("schema") != 1 or type(record.get("schema")) is not int:
        errors.append("schema: expected 1")
    if record.get("evidence_kind") != "CI_RECORD":
        errors.append("evidence_kind: expected CI_RECORD, not physical or release approval")
    expected_keys = set(APK_BUILD_FIELDS + KIT_BUILD_FIELDS)
    if scope == "game_center":
        expected_keys.update(EXTRA)
    sections = {
        "expected": expected_keys,
        "apk_notice": set(APK_BUILD_FIELDS),
        "kit_notice": set(KIT_BUILD_FIELDS),
    }
    if scope == "game_center":
        sections["frontend_evidence"] = set(EXTRA)
        # Only the proposed bundled-front-end topology is supported. An isolated
        # frontend CI alone must never qualify as linkage to an APK/kit.
        sections["apk_notice"].add("frontend_commit")
        sections["kit_notice"].add("frontend_commit")
    unknown = set(record) - {"schema", "scope", "evidence_kind", *sections}
    for key in sorted(unknown):
        errors.append(f"unexpected record field: {key}")
    for section, fields in sections.items():
        values = record.get(section)
        if not isinstance(values, dict):
            errors.append(f"{section}: missing object")
            continue
        for key in sorted(fields):
            if not format_value(key, values.get(key)):
                errors.append(f"{section}.{key}: missing or invalid")
        for key in sorted(set(values) - fields):
            errors.append(f"{section}.{key}: unexpected field")
    if errors:
        return errors
    expected = record["expected"]
    for section in ("apk_notice", "kit_notice") + (("frontend_evidence",) if scope == "game_center" else ()):
        for key, observed in record[section].items():
            if expected[key] != observed:
                errors.append(f"{section}.{key}: mismatch against approved expected record")
    for key in APK_FIELDS + (("frontend_commit",) if scope == "game_center" else ()):
        if record["apk_notice"][key] != record["kit_notice"][key]:
            errors.append(f"cross-notice.{key}: mismatch")
    return errors

def check_files(record, paths):
    """Optional local *actual archive/APK* file checks. Does not inspect APK internals."""
    problems = []
    keys = {"apk": "apk_sha256", "apk_archive": "apk_archive_sha256",
            "windows_archive": "windows_archive_sha256"}
    for name, path in paths.items():
        if path is None:
            continue
        digest = hashlib.sha256()
        try:
            with Path(path).open("rb") as handle:
                for chunk in iter(lambda: handle.read(1024 * 1024), b""):
                    digest.update(chunk)
        except OSError:
            problems.append(f"file.{name}: unreadable")
            continue
        if digest.hexdigest() != record["expected"][keys[name]]:
            problems.append(f"file.{name}: hash mismatch")
    return problems

def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("record")
    parser.add_argument("--apk")
    parser.add_argument("--apk-archive")
    parser.add_argument("--windows-archive")
    args = parser.parse_args(argv)
    try:
        with open(args.record, encoding="utf-8") as handle:
            record = json.load(handle, object_pairs_hook=unique_object)
    except (OSError, ValueError):
        print("HOLD: unreadable/invalid evidence JSON", file=sys.stderr)
        return 2
    problems = compare(record)
    if not problems:
        problems = check_files(record, {k: getattr(args, k) for k in
                                        ("apk", "apk_archive", "windows_archive")})
    if problems:
        print("HOLD\n" + "\n".join(problems))
        return 1
    print("CONSISTENT_RECORD_ONLY — no signature verification, physical PASS or release authorization")
    return 0

def unique_object(pairs):
    obj = {}
    for key, value in pairs:
        if key in obj:
            raise ValueError("duplicate key")
        obj[key] = value
    return obj

if __name__ == "__main__":
    sys.exit(main())
