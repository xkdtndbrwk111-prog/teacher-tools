"""CI-only legacy R8 verification of a WebView2 research PR.

Never alter the committed source, published feed, or production release validator.
The output is a disposable unsigned snapshot, not an approved release candidate.
"""
import argparse
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys
import tempfile

import validate as v


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('source', type=pathlib.Path)
    parser.add_argument('old', type=pathlib.Path)
    parser.add_argument('out', type=pathlib.Path)
    args = parser.parse_args()
    v.require(os.environ.get('GITHUB_ACTIONS') == 'true'
              and os.environ.get('GITHUB_EVENT_NAME') == 'pull_request'
              and os.environ.get('GITHUB_HEAD_REF') == 'research/hoja-webview2-phase1',
              'research verification only')
    source, old, out = args.source, args.old, args.out
    runner = pathlib.Path(os.environ['RUNNER_TEMP']).resolve()
    v.require(out.resolve().parent == runner and not out.exists(), 'fresh runner-only output required')
    v.require(source.is_dir() and not source.is_symlink(), 'source must be directory')
    files = sorted(source.iterdir(), key=lambda p: p.name)
    v.require(all(p.is_file() and not p.is_symlink() and v.allowed(p.name) for p in files),
              'unexpected or non-program source')
    v.require(v.REQUIRED <= {p.name for p in files}, 'required program missing')
    rel = v.parse((source / 'release.json').read_bytes().decode('utf-8-sig'))
    current, _, _ = v.current_contract(old)  # verifies the actual signed feed
    version = v.version(rel['version'])
    v.require(version >= current, 'research source behind published feed')
    builder = pathlib.Path(__file__).with_name('source-build.py')
    cmd = [sys.executable, str(builder), 'build']
    if version > current:
        subprocess.run(cmd + [str(source), str(old), str(out)], check=True)
    else:
        # Demonstrate that the strict release gate still rejects the actual unchanged version.
        with tempfile.TemporaryDirectory(dir=runner, prefix='r8-research-') as temp:
            scratch = pathlib.Path(temp)
            rejected = subprocess.run(cmd + [str(source), str(old), str(scratch / 'reject')],
                                      capture_output=True, text=True, encoding='utf-8', errors='replace')
            v.require(rejected.returncode != 0 and 'non-increasing version' in rejected.stderr,
                      'equal-version release must be rejected')
            staged = scratch / 'source'
            shutil.copytree(source, staged)
            new_version = '.'.join(map(str, (*version[:2], version[2] + 1)))
            v.version(new_version)
            expected = r'\d{4}-\d{2}-\d{2}-V' + re.escape(rel['version']) + r'-STABLE-PILOT'
            v.require(re.fullmatch(expected, rel['release']) is not None, 'release identity mismatch')
            original = rel['version']
            rel['version'] = new_version
            rel['release'] = rel['release'].replace('-V' + original + '-', '-V' + new_version + '-')
            (staged / 'release.json').write_text(json.dumps(rel, ensure_ascii=False, indent=2) + '\n', encoding='utf-8')
            # Only update displayed version markers in the temporary dashboard copy.
            dashboard = staged / 'dashboard.html'
            raw = dashboard.read_bytes()
            old_marker = ('V' + original).encode('ascii')
            new_marker = ('V' + new_version).encode('ascii')
            v.require(old_marker in raw, 'dashboard version marker missing')
            dashboard.write_bytes(raw.replace(old_marker, new_marker))
            subprocess.run(cmd + [str(staged), str(old), str(out)], check=True)
            print('PASS strict equal-version release rejection; temporary research version', new_version)
    print('RESEARCH VERIFICATION ONLY: no production artifact or feed publication')


if __name__ == '__main__':
    main()
