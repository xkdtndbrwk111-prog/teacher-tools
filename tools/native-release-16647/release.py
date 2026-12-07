import base64,json,hashlib,zipfile,sys,subprocess
from pathlib import Path
sys.path.insert(0,str(Path('native-source/tools/webview-lab').resolve()))
from native_dual_track import verify_signature,prepare,stage
from native_update_candidate import read_package,digest,mutable
root=Path(sys.argv[1]);feed=Path('stable/native-v1')
base=root/'base'
# Compare canonical Git bytes, not platform-dependent checkout line endings.
def guide_bytes():
    return subprocess.check_output(['git','show','HEAD:hoja-board/SmartScreen.svg'])
if sys.argv[2]=='prepare':
    old=json.loads((feed/'installer.json').read_bytes());assert old['version']=='1.66.46'
    archive=feed/old['file'];assert old['file']=='HOJA-NativeOnly-1.66.46.zip'
    assert digest(archive.read_bytes())==old['sha256']=='8639a1e0758ac5be192fd9207d0e3d90b257ba54c1922db9fea9fc45388c20ea'
    signed=json.loads((feed/'latest.json').read_bytes());raw=base64.b64decode(signed['payload'],validate=True)
    verify_signature(raw,base64.b64decode(signed['signature'],validate=True))
    manifest=json.loads(raw);assert manifest['version']=='1.66.46'
    with zipfile.ZipFile(archive) as z:
        assert z.testzip() is None and all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in z.namelist())
        z.extractall(base)
    version,files=read_package(base);assert version=='1.66.46' and len(files)==33
    assert {x['path']:x['sha256'] for x in manifest['files']}=={n:digest(v) for n,v in files.items()}
    legacy=feed/'HOJA-NativeOnly-1.66.44.zip'
    assert digest(legacy.read_bytes())=='0e6753b9bf1dabd1d5395755ade9082291c9ef02e6004f7637005070c277bc03'
    with zipfile.ZipFile(legacy) as z:
        assert z.testzip() is None and all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in z.namelist())
        z.extractall(root/'base44')
    legacy_version,legacy_files=read_package(root/'base44')
    assert legacy_version=='1.66.44' and len(legacy_files)==33
    prior=feed/'HOJA-NativeOnly-1.66.45.zip'
    assert digest(prior.read_bytes())=='2ed1d582405a6801df1e3abd912df489222dd646e1ece6b555139cf0cc9fabcf'
    with zipfile.ZipFile(prior) as z:
        assert z.testzip() is None and all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in z.namelist())
        z.extractall(root/'base45')
    assert read_package(root/'base45')[0]=='1.66.45'
elif sys.argv[2]=='build':
    report=prepare(base,root/'overlay',root/'candidate',extra=(root/'base44',root/'base45'))
    assert report['target']=='1.66.47'
    assert set(report['changed_files'])=={'local/TeacherToolsLocal/dashboard.html','local/TeacherToolsLocal/update-ui.js','local/TeacherToolsLocal/release.json'}
    assert set(report['bases'])=={digest((p/'payload/local/TeacherToolsLocal/release.json').read_bytes()) for p in (base,root/'base44',root/'base45')}
    candidate=root/'candidate'
    installer=candidate/report['installer']
    guide=guide_bytes()
    assert (base/'SmartScreen.svg').read_bytes()==guide
    with zipfile.ZipFile(installer,'a',zipfile.ZIP_DEFLATED) as z:
        assert 'SmartScreen.svg' not in z.namelist()
        assert b'SmartScreen.svg' in z.read('READ-ME.md')
        z.writestr('SmartScreen.svg',guide)
    report['installer_sha256']=digest(installer.read_bytes())
    (candidate/'release-report.json').write_text(json.dumps(report,indent=2),encoding='utf-8')
    print('PASS exact 33-file baseline; only three approved mutable files changed; setup and all fixed native bytes unchanged')
elif sys.argv[2]=='stage':
    candidate=root/'candidate'
    payload=(candidate/'unsigned-native-v1/payload.json').read_bytes()
    signature=(root/'signature/signature.bin').read_bytes()
    signed=root/'signed.json'
    signed.write_text(json.dumps({'payload':base64.b64encode(payload).decode(),'signature':base64.b64encode(signature).decode()},separators=(',',':')),encoding='ascii')
    report=json.loads((candidate/'release-report.json').read_bytes())
    with zipfile.ZipFile(candidate/report['installer']) as z:
        assert z.testzip() is None and z.read('SmartScreen.svg')==guide_bytes()
        assert b'SmartScreen.svg' in z.read('READ-ME.md') and 'SmartScreen.webp' not in z.namelist()
    stage(candidate,signed,root/'public')
    print('PASS independently verified production signature, identical installer/snapshot and all update blobs')
else: raise ValueError('action')
