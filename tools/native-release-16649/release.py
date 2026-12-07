import base64,json,zipfile,sys,subprocess
from pathlib import Path
sys.path.insert(0,str(Path('native-source/tools/webview-lab').resolve()))
from native_dual_track import verify_signature,prepare,stage
from native_update_candidate import read_package,digest
root=Path(sys.argv[1]);feed=Path('stable/native-v1');base=root/'base';candidate=root/'candidate'
if sys.argv[2]=='prepare':
    old=json.loads((feed/'installer.json').read_bytes());assert old['version']=='1.66.48'
    archive=feed/old['file'];assert digest(archive.read_bytes())==old['sha256']=='cd63c57044340682f8bbdf1621dee50ebc76fdcd4ad09dc1a36cf2d8ac56e24d'
    signed=json.loads((feed/'latest.json').read_bytes());raw=base64.b64decode(signed['payload'],validate=True)
    verify_signature(raw,base64.b64decode(signed['signature'],validate=True));manifest=json.loads(raw);assert manifest['version']=='1.66.48'
    with zipfile.ZipFile(archive) as z:
        assert z.testzip() is None and all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in z.namelist())
        z.extractall(base)
    version,files=read_package(base);assert version=='1.66.48' and len(files)==33
    assert {x['path']:x['sha256'] for x in manifest['files']}=={n:digest(v) for n,v in files.items()}
elif sys.argv[2]=='build':
    report=prepare(base,root/'overlay',candidate)
    assert report['target']=='1.66.49' and set(report['changed_files'])=={'local/TeacherToolsLocal/dashboard.html','local/TeacherToolsLocal/update-ui.js','local/TeacherToolsLocal/release.json'}
    installer=candidate/report['installer'];guide=(base/'SmartScreen.svg').read_bytes()
    with zipfile.ZipFile(installer,'a',zipfile.ZIP_DEFLATED) as z:
        assert z.read('Setup.exe')==(base/'Setup.exe').read_bytes() and b'SmartScreen.svg' in z.read('READ-ME.md')
        z.writestr('SmartScreen.svg',guide)
    report['installer_sha256']=digest(installer.read_bytes())
    (candidate/'release-report.json').write_text(json.dumps(report,indent=2),encoding='utf-8')
elif sys.argv[2]=='stage':
    raw=(candidate/'unsigned-native-v1/payload.json').read_bytes();signature=(root/'signature/signature.bin').read_bytes()
    signed=root/'signed.json';signed.write_text(json.dumps({'payload':base64.b64encode(raw).decode(),'signature':base64.b64encode(signature).decode()},separators=(',',':')),encoding='ascii')
    stage(candidate,signed,root/'public')
    print('PASS production signature, identical manual installer and automatic update')
else:raise ValueError('action')
