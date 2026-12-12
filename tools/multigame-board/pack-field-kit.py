from pathlib import Path
import hashlib,json,shutil,sys
temp=Path(sys.argv[1]); out=temp/'p6-field-board-kit'
assert not out.exists()
out.mkdir()
here=Path(__file__).resolve().parent
for name in ('field-board.cjs','FIELD_KIT_README.md'):
    shutil.copy2(here/name,out/name)
for name in ('HOJA-Native-Direct-TEST.exe','p6bridge-TEST.exe'):
    shutil.copy2(temp/name,out/name)
shutil.copy2(temp/'hoja-board-preview'/'dashboard-preview.html',out/'dashboard-preview.html')
shutil.copytree(temp/'hoja-ui-assets',out/'assets')
(out/'SOURCE_PINS.json').write_text(json.dumps({'board':'c0d5ccb4d8a4b0e9f7f90e6b2e912d7ecf8fb740','full_chain_test':'6733fd36592cf53d2a9a9e0f424e6f2f498d8e51','native':'616116fac378054b215f79a40b460cdeb66a494d','p5_controller':'e0aeb80bd38b47b11916b95c0b6a45ce9bc7f47b','game':'71b1a4c1c515f8c4533a8010c8e52a52f46d8b89','archive_sha256':'cc61be4b49112f66f59c3079a5660e879ba570c6154dcd3f99fecaae05a59123'},indent=2),encoding='utf-8')
lines=[hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.relative_to(out).as_posix() for p in sorted(out.rglob('*')) if p.is_file()]
(out/'SHA256SUMS').write_text('\n'.join(lines)+'\n',encoding='ascii')
print('FIELD_KIT_PACKED',len(lines))
