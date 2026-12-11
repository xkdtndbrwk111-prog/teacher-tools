const fs=require('fs'),vm=require('vm'),assert=require('node:assert/strict'),crypto=require('crypto');
const s=fs.readFileSync(process.argv[2],'utf8');
const url='https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta1/manifest.json';
const block=s.match(/  const DEFAULTS = \{[^\n]+\};\r?\n  const load = [^\n]+\r?\n  const save = [^\n]+\r?\n  let cfg = [^\n]+\r?\n  if \(typeof cfg\.manifestUrl[^\n]+/);
assert.ok(block);
for(const [saved,expected] of [[null,url],[{},url],[{manifestUrl:''},url],[{manifestUrl:'  '},url],[{manifestUrl:null},url],[{manifestUrl:12},url],[{manifestUrl:url},url],[{manifestUrl:'https://example.org/custom.json'},'https://example.org/custom.json']]){
  const ctx={CFG_KEY:'cfg',localStorage:{getItem:()=>saved===null?null:JSON.stringify({...saved,classId:'existing'}),setItem(){throw Error('No storage write during migration')}}};
  const cfg=vm.runInNewContext(block[0]+'\ncfg',ctx);
  assert.equal(cfg.manifestUrl,expected);
  assert.equal(cfg.classId,saved===null?'hojaboard':'existing');
  assert.equal(cfg.contentId,'hoja15-live');
  assert.equal(cfg.version,'v0.7-beta1');
  assert.equal(cfg.questionCompatibility,'hoja15-HOJA15-REMOTE-38-20261129-R5');
}
const envelope=JSON.parse(fs.readFileSync('stable/hoja15-live/v0.7-beta1/manifest.json'));
assert.equal(envelope.keyId,'hoja-content-2026-1');
const raw=Buffer.from(envelope.payload,'base64');
const pub=Buffer.concat([Buffer.from('302a300506032b6570032100','hex'),Buffer.from('WFr0p+z8bWhQ2Hftm+bVUzit4lQ4+FFIodV2muM0eJM=','base64')]);
assert.ok(crypto.verify(null,raw,crypto.createPublicKey({key:pub,format:'der',type:'spki'}),Buffer.from(envelope.signature,'base64')));
const p=JSON.parse(raw);
assert.equal(p.contentId,'hoja15-live');
assert.equal(p.version,'v0.7-beta1');
assert.equal(p.questionCompatibility,'hoja15-HOJA15-REMOTE-38-20261129-R5');
console.log('PASS 8 configuration cases; Ed25519 signature and manifest identity');
