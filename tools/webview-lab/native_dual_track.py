"""Produce the two release tracks from one reviewed native baseline and web overlay.
No key access, network, or publication. A matching independently signed envelope
is required before constructing the public native-v1 directory.
"""
import argparse
import base64
import hashlib
import hmac
import json
import re
import tempfile
import zipfile
from pathlib import Path
from xml.etree import ElementTree as ET
from native_update_candidate import build, compose, digest, read_package, RELEASE, mutable, require

HERE = Path(__file__).resolve().parent
FEED = "stable/native-v1"
MAX_BASES = 80

def checked_bases(base, target, extra):
    _, new = read_package(target)
    hashes = []
    target_setup = (target / "Setup.exe").read_bytes()
    for root in [base, *extra]:
        _, old = read_package(root)
        require(old.keys() == new.keys(), "base inventory drift")
        require(all(old[n] == new[n] for n in old if not mutable(n)), "base native bytes drift")
        require((root / "Setup.exe").read_bytes() == target_setup, "base setup drift")
        from native_update_candidate import version
        require(version(json.loads(old[RELEASE].decode("utf-8-sig"))["version"]) <
                version(json.loads(new[RELEASE].decode("utf-8-sig"))["version"]), "base version")
        hashes.append(digest(old[RELEASE]))
    result = sorted(set(hashes))
    require(1 <= len(result) <= MAX_BASES, "base count")
    return result

def make_zip(root, path):
    # Keep the original approved executable and exactly the validated payload.
    read_package(root)
    with zipfile.ZipFile(path, "x", zipfile.ZIP_DEFLATED, compresslevel=9) as z:
        for p in sorted(root.rglob("*")):
            if p.is_file():
                require(not p.is_symlink(), "linked archive member")
                z.write(p, p.relative_to(root).as_posix())

def prepare(base, overlay, out, extra=()):
    base, overlay, out = map(Path, (base, overlay, out))
    extra = list(map(Path, extra))
    require(not out.exists(), "output exists")
    with tempfile.TemporaryDirectory() as temp:
        target = compose(base, overlay, Path(temp) / "target")
        readme = base / "READ-ME.md"
        if readme.is_file():
            require(not readme.is_symlink(), "linked readme")
            (target / "READ-ME.md").write_bytes(readme.read_bytes())
        bases = checked_bases(base, target, extra)
        out.mkdir(parents=True)
        report = build(base, target, out / "unsigned-native-v1")
        path = out / "unsigned-native-v1" / "payload.json"
        manifest = json.loads(path.read_bytes())
        manifest["bases"] = bases
        raw = json.dumps(manifest, ensure_ascii=True, separators=(",", ":")).encode("ascii")
        require(len(raw) <= 262144, "payload too large")
        path.write_bytes(raw)
        setup = out / ("HOJA-NativeOnly-" + manifest["version"] + ".zip")
        make_zip(target, setup)
        report.update(payload_sha256=digest(raw), installer=setup.name,
                      installer_sha256=digest(setup.read_bytes()), bases=bases,
                      publish_ready=False, feed=FEED)
        (out / "release-report.json").write_text(json.dumps(report, indent=2), encoding="utf-8")
    return report

def verify_signature(raw, signature):
    # Exact RSA PKCS#1 v1.5 SHA-256 encoding; trust the launcher's pinned public key.
    source = (HERE / "online-native-start.cs").read_text(encoding="utf-8-sig")
    match = re.search(r'const string PublisherKey="(<RSAKeyValue>.*?</RSAKeyValue>)";', source)
    require(match is not None, "publisher key missing")
    key = ET.fromstring(match.group(1))
    n = int.from_bytes(base64.b64decode(key.findtext("Modulus"), validate=True), "big")
    e = int.from_bytes(base64.b64decode(key.findtext("Exponent"), validate=True), "big")
    require(n.bit_length() == 2048 and e == 65537 and len(signature) == 256, "key/signature size")
    sig = int.from_bytes(signature, "big")
    require(sig < n, "signature range")
    info = bytes.fromhex("3031300d060960864801650304020105000420") + hashlib.sha256(raw).digest()
    expected = b"\x00\x01" + b"\xff" * (256 - len(info) - 3) + b"\x00" + info
    require(hmac.compare_digest(pow(sig, e, n).to_bytes(256, "big"), expected), "publisher signature rejected")

def stage(prepared, signed, destination):
    prepared, signed, destination = map(Path, (prepared, signed, destination))
    require(not destination.exists(), "destination exists")
    report = json.loads((prepared / "release-report.json").read_bytes())
    source = prepared / "unsigned-native-v1"
    raw = (source / "payload.json").read_bytes()
    require(len(raw) <= 262144 and digest(raw) == report["payload_sha256"], "payload mismatch")
    envelope = signed.read_bytes()
    require(len(envelope) <= 524288, "envelope size")
    data = json.loads(envelope)
    require(set(data) == {"payload", "signature"}, "envelope fields")
    require(base64.b64decode(data["payload"], validate=True) == raw, "signed payload mismatch")
    verify_signature(raw, base64.b64decode(data["signature"], validate=True))
    manifest = json.loads(raw)
    require(manifest["schema"] == "TT-NATIVE-SNAPSHOT-1" and manifest["channel"] == "online-pilot"
            and manifest["version"] == report["target"], "snapshot contract")
    installer_name = "HOJA-NativeOnly-" + manifest["version"] + ".zip"
    require(report["installer"] == installer_name, "installer name")
    installer = prepared / installer_name
    require(digest(installer.read_bytes()) == report["installer_sha256"], "installer hash")
    with zipfile.ZipFile(installer) as z:
        require(len(z.namelist()) == len(set(z.namelist())), "duplicate ZIP entry")
        for f in manifest["files"]:
            content = z.read("payload/" + f["path"])
            require(len(content) == f["bytes"] and digest(content) == f["sha256"], "installer snapshot mismatch")
            if mutable(f["path"]):
                blob = source / "blobs" / (f["sha256"] + ".bin")
                require(blob.read_bytes() == content, "update blob mismatch")
    # Directory is staged only after validation. Publish blobs and ZIP before latest.json.
    feed = destination / FEED
    (feed / "blobs").mkdir(parents=True)
    for f in manifest["files"]:
        if mutable(f["path"]):
            name = f["sha256"] + ".bin"
            (feed / "blobs" / name).write_bytes((source / "blobs" / name).read_bytes())
    (feed / installer_name).write_bytes(installer.read_bytes())
    (feed / "installer.json").write_text(json.dumps({
        "version": manifest["version"], "file": installer_name,
        "sha256": report["installer_sha256"], "bytes": installer.stat().st_size
    }, indent=2), encoding="utf-8")
    (feed / "latest.json").write_bytes(envelope)

if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    sub = p.add_subparsers(dest="cmd", required=True)
    a = sub.add_parser("prepare")
    for x in ("base", "overlay", "output"):
        a.add_argument(x, type=Path)
    a.add_argument("--compatible-base", action="append", type=Path, default=[])
    b = sub.add_parser("stage")
    for x in ("prepared", "signed", "destination"):
        b.add_argument(x, type=Path)
    args = p.parse_args()
    if args.cmd == "prepare":
        print(json.dumps(prepare(args.base, args.overlay, args.output, args.compatible_base), indent=2))
    else:
        stage(args.prepared, args.signed, args.destination)
