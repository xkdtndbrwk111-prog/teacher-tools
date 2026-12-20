#!/usr/bin/env python3
"""Offline field evidence checklist. Validates report shape, never device behavior."""
import argparse
import json
import re
import sys
from pathlib import Path

GAMES = ("stairs", "bakery", "bubble", "hockey", "dance")
STATUS = ("PASS", "FAIL", "HOLD", "NOT TESTED")
PREFLIGHT = ("school_authorization", "endpoint_security", "pinned_artifacts",
             "isolated_roster_ledger", "phone_board_link", "rollback_ready")
# Optional per-game multi modes are reported explicitly, not silently accepted.
CASES = {
    "pair_bubble": (2, 0, True),
    "pair_hockey": (2, 0, True),
}
for n in (21, 22):
    CASES.update({
        f"registered_{n}": (n, 0, True),
        f"solo_rotation_{n}": (n, 0, True),
        f"hockey_teacher_{n}": (n, 22-n, True),
        f"bubble_teacher_{n}": (n, None, True),
        f"friends_bubble_{n}": (n, None, True),
        f"friends_hockey_{n}": (n, None, True),
        f"three_mode_transition_{n}": (n, None, True),
        f"reload_disconnect_policy_{n}": (n, None, True),
        f"active_same_match_rejoin_{n}": (n, None, True),
        f"ledger_receipt_reconcile_{n}": (n, None, True),
        f"consecutive_resource_{n}": (n, None, True),
        f"friends_parallel_capacity_{n}": (n, None, False),
    })
    for game in ("stairs", "bakery", "dance"):
        for mode in ("friends", "teacher"):
            CASES[f"{game}_{mode}_{n}"] = (n, None, False)

REJOIN_KEYS = ("same_host_match", "same_student_seat", "live_input_after_reload",
               "no_new_charge_grant_start", "original_result_receipt")

PIN_KEYS = ("board", "android", "p5", "host", "game_center")
HASH_KEYS = ("windows_kit", "android_apk", "center_bundle")

def blank_row():
    return {"status": "NOT TESTED", "evidence": [], "note": ""}

def template():
    return {
        "schema": 2, "environment": "UNSET", "session_date": "",
        "server_phones": None,
        "pins": dict.fromkeys(PIN_KEYS, ""),
        "artifact_sha256": dict.fromkeys(HASH_KEYS, ""),
        "preflight": {key: blank_row() for key in PREFLIGHT},
        "cases": {
            key: dict(blank_row(), humans=None, bots=None,
                      solo_games=[] if key.startswith("solo_rotation_") else None,
                      rejoin_checks={game: dict.fromkeys(REJOIN_KEYS, None)
                                     for game in ("bubble", "hockey")}
                      if key.startswith("active_same_match_rejoin_") else None)
            for key in CASES
        },
    }

def valid_hash(x, n):
    return isinstance(x, str) and bool(re.fullmatch("[0-9a-f]{" + str(n) + "}", x))

def obj(x):
    return x if isinstance(x, dict) else {}

def valid_evidence(value):
    # Only local, sanitized evidence IDs/relative filenames; no URLs or tokens.
    return (isinstance(value, list) and len(value) > 0
            and all(isinstance(x, str) and
                    bool(re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_.-]{0,119}", x))
                    and ".." not in x for x in value))

def review(report):
    errors, blocks, optional = [], [], []
    if not isinstance(report, dict):
        return ["report must be a JSON object"], [], []
    if type(report.get("schema")) is not int or report["schema"] != 2:
        errors.append("schema must be integer 2; preserve earlier reports, use reviewed v2 template")
    env = report.get("environment")
    if env not in ("PHYSICAL", "SYNTHETIC", "UNSET"):
        errors.append("invalid environment")
    if env != "PHYSICAL":
        blocks.append("not a physical field record")
    import datetime
    try:
        if not isinstance(report.get("session_date"), str):
            raise ValueError()
        datetime.date.fromisoformat(report["session_date"])
        if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", report["session_date"]):
            raise ValueError()
    except ValueError:
        blocks.append("valid session date missing")
    if type(report.get("server_phones")) is not int or report["server_phones"] != 1:
        blocks.append("one server phone not confirmed")
    for group, keys, size in (("pins", PIN_KEYS, 40),
                              ("artifact_sha256", HASH_KEYS, 64)):
        data = obj(report.get(group))
        for key in keys:
            if not valid_hash(data.get(key), size):
                blocks.append(f"{group}.{key}: full hash missing")
    def row_status(group, key, row, required):
        if not isinstance(row, dict) or row.get("status") not in STATUS:
            errors.append(f"{group}.{key}: missing/invalid row")
            return False
        s = row["status"]
        if s == "PASS":
            if not valid_evidence(row.get("evidence")):
                errors.append(f"{group}.{key}: PASS requires sanitized evidence IDs")
                return False
            return True
        message = f"{group}.{key}: {s}"
        if required or s == "FAIL":
            blocks.append(message)
        else:
            optional.append(message)
        return False
    gates = obj(report.get("preflight"))
    for key in PREFLIGHT:
        row_status("preflight", key, gates.get(key), True)
    cases = obj(report.get("cases"))
    if set(gates) - set(PREFLIGHT) or set(cases) - set(CASES):
        errors.append("unknown checklist IDs")
    for key, (humans, bots, required) in CASES.items():
        row = cases.get(key)
        if not row_status("cases", key, row, required):
            continue
        h, b = row.get("humans"), row.get("bots")
        if type(h) is not int or h != humans:
            errors.append(f"cases.{key}: expected {humans} distinct human seats")
        if type(b) is not int or not 0 <= b <= 22-humans:
            errors.append(f"cases.{key}: invalid bot count")
        elif bots is not None and b != bots:
            errors.append(f"cases.{key}: expected {bots} bots")
        if key.startswith("solo_rotation_"):
            games = row.get("solo_games")
            if (not isinstance(games, list) or any(not isinstance(x, str) for x in games)
                    or len(games) != len(GAMES) or set(games) != set(GAMES)):
                errors.append(f"cases.{key}: five-game rotation evidence required")
        if key.startswith("active_same_match_rejoin_"):
            checks = obj(row.get("rejoin_checks"))
            for game in ("bubble", "hockey"):
                assessment = obj(checks.get(game))
                if any(assessment.get(k) is not True for k in REJOIN_KEYS):
                    errors.append(f"cases.{key}.{game}: existing active match rejoin evidence incomplete")
    if any(row.get("status") == "PASS" for row in cases.values() if isinstance(row, dict)):
        if any(obj(gates.get(k)).get("status") != "PASS" for k in PREFLIGHT):
            blocks.append("case PASS recorded before all preflight gates confirmed")
    return errors, blocks, optional

def unique_pairs(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate JSON key")
        result[key] = value
    return result

def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    create = sub.add_parser("template", help="emit blank JSON to stdout or create a UTF-8 report")
    create.add_argument("--output", type=Path, help="new file; never overwrite an existing report")
    check = sub.add_parser("check", help="read-only review; exit 0 means record complete, not field PASS")
    check.add_argument("report", type=Path)
    args = parser.parse_args(argv)
    if args.command == "template":
        payload = json.dumps(template(), indent=2) + "\n"
        if args.output is None:
            print(payload, end="")
        else:
            try:
                with args.output.open("x", encoding="utf-8") as file:
                    file.write(payload)
            except OSError:
                print("Cannot create report; existing file preserved", file=sys.stderr)
                return 2
        return 0
    try:
        if args.report.stat().st_size > 1024*1024:
            raise ValueError("report too large")
        with args.report.open(encoding="utf-8-sig") as file:
            report = json.load(file, object_pairs_hook=unique_pairs)
    except (OSError, ValueError):
        print("INVALID_RECORD: unreadable/malformed JSON", file=sys.stderr)
        return 2
    errors, blocks, optional = review(report)
    for line in errors:
        print("INVALID:", line)
    for line in blocks:
        print("HOLD:", line)
    for line in optional:
        print("OPTIONAL:", line)
    if errors:
        print("INVALID_RECORD")
        return 2
    if blocks:
        print("INCOMPLETE_RECORD — physical readiness not established")
        return 1
    print("EVIDENCE_RECORD_COMPLETE — human review required; not an automatic field PASS or release approval")
    return 0

if __name__ == "__main__":
    sys.exit(main())
