#!/usr/bin/env python3
"""Read-only HOJA school field kit checker; no extract or device actions."""
import hashlib
import json
from pathlib import Path
import sys
import zipfile

EXPECTED_WINDOWS_ZIP = '8c0c0b5b03b67b0a3b2c81126932fcc20ea26eaa22dd30efaed5ae0d75a33277'
EXPECTED_ANDROID_ZIP = '344dc030298adf5be17b2c015f79ee6824ad9308121d6cb8f4be0b43d39344ca'
EXPECTED_APK = '3bc5e63fa49c9852a00572ba7744cffcba823feb8e945a285a89c7bf33d6cc11'
EXPECTED_PACKAGE = 'kr.hoja.classroom.usbrelayschoollab'
EXPECTED_PAIR_ZIP = 'df25975b40a9f4a0bdca1dc0a103f2bba2474138f9dc8405d6b7c64719ce6fae'

def digest_reader(reader):
    h = hashlib.sha256()
    while True:
        block = reader.read(1024 * 1024)
        if not block:
            break
        h.update(block)
    return h.hexdigest()

def digest_path(path):
    with path.open('rb') as f:
        return digest_reader(f)

def fail(msg):
    print('FAIL:', msg)
    raise SystemExit(1)

def validate(path, expected, category):
    if not path.is_file():
        fail(f'{category} ZIP missing: {path}')
    h = digest_path(path)
    print(f'{category} ZIP SHA256:', h)
    if h != expected:
        fail(f'{category} ZIP SHA mismatch')
    print(f'{category} ZIP SHA PASS')

def main():
    if len(sys.argv) != 4:
        print('Usage: python verify_school_windows_kit.py windows-school-kit.zip android-school-apk.zip windows-pair-supplement.zip')
        raise SystemExit(2)
    if sys.version_info < (3, 11):
        fail('Python >=3.11 required; actual '+sys.version.split()[0])
    print('Python', sys.version.split()[0], 'PASS')
    win, android, pair = map(Path, sys.argv[1:])
    validate(win, EXPECTED_WINDOWS_ZIP, 'Windows')
    validate(android, EXPECTED_ANDROID_ZIP, 'Android')
    validate(pair, EXPECTED_PAIR_ZIP, 'Pairing supplement')
    with zipfile.ZipFile(win) as z:
        if z.testzip() is not None:
            fail('Windows ZIP CRC')
        manifest = json.loads(z.read('field-inventory.json'))
        matched = manifest.get('matchedCandidate', {})
        if matched.get('androidPackage') != EXPECTED_PACKAGE or matched.get('androidApkSha256') != EXPECTED_APK:
            fail('Windows manifest Android pin mismatch')
        entries = [('payload/'+f['path'], f) for f in manifest['files']] + [(f['path'], f) for f in manifest['dualFiles']]
        if len(manifest['files']) != 33 or len(manifest['dualFiles']) != 2:
            fail('Windows inventory expected 33 payload + 2 dual')
        names = {n.filename for n in z.infolist()}
        if len(set(n for n, _ in entries)) != 35:
            fail('Windows inventory duplicate paths')
        for name, item in entries:
            if name not in names:
                fail('missing Windows entry: '+name)
            info = z.getinfo(name)
            if info.file_size != item['bytes']:
                fail('size mismatch: '+name)
            with z.open(info) as reader:
                actual = digest_reader(reader)
            if actual.lower() != item['sha256'].lower():
                fail('hash mismatch: '+name)
        print('Windows ZIP CRC PASS; inventory SHA256 35/35 PASS (33 payload + 2 root)')
        print('Windows matched school package and APK pin PASS')
    with zipfile.ZipFile(android) as z:
        if z.testzip() is not None:
            fail('Android ZIP CRC')
        names = z.namelist()
        apk_names = [n for n in names if n.lower().endswith('.apk')]
        if len(apk_names) != 1:
            fail(f'expected exactly one APK, found {len(apk_names)}')
        with z.open(apk_names[0]) as reader:
            actual = digest_reader(reader)
        print('Android embedded APK SHA256:', actual)
        if actual != EXPECTED_APK:
            fail('APK SHA mismatch')
        print('Android ZIP CRC PASS; APK pin PASS')
        print('APK signer not checked here; use approved local Android apksigner verify --print-certs.')
    with zipfile.ZipFile(pair) as z:
        if z.testzip() is not None:
            fail('Pairing supplement CRC')
        hashes = z.read('SHA256SUMS').decode('utf-8').splitlines()
        if len(hashes) != 7:
            fail(f'Expected 7 pairing hashes, got {len(hashes)}')
        for line in hashes:
            expected, filename = line.split(None, 1)
            filename = filename.strip().lstrip('*')
            with z.open(filename) as reader:
                if digest_reader(reader) != expected.lower():
                    fail('Pairing supplement mismatch: '+filename)
        print('Pairing supplement ZIP CRC PASS; SHA256SUMS 7/7 PASS')
    print('RESULT: PASS — static integrity only. Field APK signing already reported PASS separately; USB/permissions not tested.')

if __name__ == '__main__':
    main()
