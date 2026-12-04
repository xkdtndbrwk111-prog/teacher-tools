import base64,json,hashlib,zipfile,sys
from pathlib import Path
sys.path.insert(0,str(Path('native-source/tools/webview-lab').resolve()))
from native_dual_track import verify_signature,prepare,stage
from native_update_candidate import read_package,digest,mutable
root=Path(sys.argv[1]);feed=Path('stable/native-v1')
base=root/'base'
if sys.argv[2]=='prepare':
    old=json.loads((feed/'installer.json').read_bytes());assert old['version']=='1.66.45'
    archive=feed/old['file'];assert old['file']=='HOJA-NativeOnly-1.66.45.zip'
    assert digest(archive.read_bytes())==old['sha256']=='2ed1d582405a6801df1e3abd912df489222dd646e1ece6b555139cf0cc9fabcf'
    signed=json.loads((feed/'latest.json').read_bytes());raw=base64.b64decode(signed['payload'],validate=True)
    verify_signature(raw,base64.b64decode(signed['signature'],validate=True))
    manifest=json.loads(raw);assert manifest['version']=='1.66.45'
    with zipfile.ZipFile(archive) as z:
        assert z.testzip() is None and all(not Path(n).is_absolute() and '..' not in Path(n).parts for n in z.namelist())
        z.extractall(base)
    version,files=read_package(base);assert version=='1.66.45' and len(files)==33
    assert {x['path']:x['sha256'] for x in manifest['files']}=={n:digest(v) for n,v in files.items()}
elif sys.argv[2]=='build':
    report=prepare(base,root/'overlay',root/'candidate')
    assert report['target']=='1.66.46'
    assert set(report['changed_files'])=={'local/TeacherToolsLocal/dashboard.html','local/TeacherToolsLocal/update-ui.js','local/TeacherToolsLocal/release.json'}
    assert report['bases']==[digest((base/'payload/local/TeacherToolsLocal/release.json').read_bytes())]
    print('PASS exact 33-file baseline; only three approved mutable files changed; setup and all fixed native bytes unchanged')
elif sys.argv[2]=='stage':
    candidate=root/'candidate'
    payload=(candidate/'unsigned-native-v1/payload.json').read_bytes()
    signature=(root/'signature/signature.bin').read_bytes()
    signed=root/'signed.json'
    signed.write_text(json.dumps({'payload':base64.b64encode(payload).decode(),'signature':base64.b64encode(signature).decode()},separators=(',',':')),encoding='ascii')
    stage(candidate,signed,root/'public')
    print('PASS independently verified production signature, identical installer/snapshot and all update blobs')
else: raise ValueError('action')
