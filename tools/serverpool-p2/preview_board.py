"""Generate a non-installable 1.66.74 dashboard preview from the pinned archive."""
import hashlib
import sys
import zipfile
from pathlib import Path

EXPECTED='cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123'
NEEDLE="  const settingsBox=h('section',{class:'settings-box',hidden:true},h('h3',{},'교사용 서버폰 연결'),pairBox);"

def patch(data):
    text=data.decode('utf-8')
    if text.count(NEEDLE)!=1:raise ValueError('unexpected board layout')
    snippet=(Path(__file__).parent/'board-status-snippet.js').read_text(encoding='utf-8').rstrip('\n')
    return text.replace(NEEDLE,snippet,1).encode('utf-8')

def main():
    archive=Path(sys.argv[1]);output=Path(sys.argv[2]);raw=archive.read_bytes()
    if hashlib.sha256(raw).hexdigest()!=EXPECTED:raise ValueError('baseline SHA mismatch')
    with zipfile.ZipFile(archive) as z:
        if z.testzip() is not None:raise ValueError('bad archive')
        data=z.read('payload/local/TeacherToolsLocal/dashboard.html')
    output.parent.mkdir(parents=True,exist_ok=True);output.write_bytes(patch(data))
    print('1.66.74 pinned archive SHA verified; isolated HTML preview only; signature not independently checked')

if __name__=='__main__':main()
