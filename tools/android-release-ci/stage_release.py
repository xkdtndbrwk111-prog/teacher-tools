#!/usr/bin/env python3
"""Stage verified release APK + installer metadata. Never pushes or publishes."""
import argparse
import hashlib
import json
import re
import shutil
import subprocess
from pathlib import Path

MAX_BYTES = 100_000_000
VERSION_RE = re.compile(r"\d+(?:\.\d+){1,3}(?:-[A-Za-z0-9.-]{1,64})?")
CERT_RE = re.compile(r"[0-9a-f]{64}")

def metadata(apk, badging, verification, expected_package, expected_cert, previous=None):
    apk = Path(apk)
    expected_cert = expected_cert.lower().replace(":", "")
    if not CERT_RE.fullmatch(expected_cert):
        raise ValueError("Expected release certificate SHA-256 is required")
    certs = re.findall(r"Signer #\d+ certificate SHA-256 digest:\s*([0-9A-Fa-f]{64})", verification)
    if len(certs) != 1 or certs[0].lower() != expected_cert:
        raise ValueError("Unexpected APK signing certificate")
    if "application-debuggable" in badging:
        raise ValueError("Debuggable APK is not publishable")
    package = re.search(r"^package: name='([^']+)' versionCode='(\d+)' versionName='([^']+)'", badging, re.M)
    if not package or package.group(1) != expected_package:
        raise ValueError("Unexpected Android application ID")
    code, version = int(package.group(2)), package.group(3)
    if code < 1 or not VERSION_RE.fullmatch(version):
        raise ValueError("Invalid Android version")
    size = apk.stat().st_size
    if not 0 < size <= MAX_BYTES:
        raise ValueError("Invalid APK size")
    with apk.open("rb") as stream:
        digest = hashlib.file_digest(stream, "sha256").hexdigest()
    record = dict(schema=1, status="ready", version=version, versionCode=code,
                  file="HOJA-Classroom.apk", sha256=digest, bytes=size,
                  packageName=expected_package, signingCertSha256=expected_cert)
    if previous:
        if previous.get("packageName") != expected_package or previous.get("signingCertSha256") != expected_cert:
            raise ValueError("Existing public app identity must match")
        old_code = previous.get("versionCode")
        if type(old_code) is not int or code < old_code:
            raise ValueError("Version downgrade or missing previous versionCode")
        if code == old_code and (digest != previous.get("sha256") or version != previous.get("version")):
            raise ValueError("VersionCode reuse with different APK")
    return record

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--apk", required=True, type=Path)
    p.add_argument("--aapt", required=True)
    p.add_argument("--apksigner", required=True)
    p.add_argument("--package", required=True)
    p.add_argument("--cert", required=True)
    p.add_argument("--previous", type=Path)
    p.add_argument("--out", required=True, type=Path)
    args = p.parse_args()
    if args.out.exists():
        raise SystemExit("Output directory must not exist")
    badging = subprocess.check_output([args.aapt, "dump", "badging", str(args.apk)], text=True)
    verification = subprocess.check_output([args.apksigner, "verify", "--verbose", "--print-certs", str(args.apk)], text=True)
    previous = json.loads(args.previous.read_text()) if args.previous else None
    record = metadata(args.apk, badging, verification, args.package, args.cert, previous)
    args.out.mkdir(parents=True)
    shutil.copyfile(args.apk, args.out / record["file"])
    (args.out / "installer.json").write_text(json.dumps(record, ensure_ascii=False, indent=2) + "\n")
    print(json.dumps(record, ensure_ascii=False))

if __name__ == "__main__":
    main()
