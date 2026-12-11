const fs=require('node:fs'),vm=require('node:vm'),assert=require('node:assert/strict');
const s=fs.readFileSync(process.argv[2],'utf8');
const old='https://xkdtndbrwk111-prog.github.io/teacher-tools/stable/hoja15-live/v0.7-beta1/manifest.json',url=old.replace('v0.7-beta1','v0.7-beta2'),custom='https://example.org/custom.json';
const block=s.match(/  const DEFAULTS = \{[^\n]+\};\r?\n  const load = [^\n]+\r?\n  const save = [^\n]+\r?\n  let cfg = [^\n]+\r?\n  if \(typeof cfg\.manifestUrl[^\n]+\r?\n  if \(cfg\.manifestUrl === [^\n]+\r?\n  if \(cfg\.manifestUrl === DEFAULTS\.manifestUrl\)[^\n]+\r?\n  else if \(!Object\.prototype\.hasOwnProperty[^\n]+/);
assert.ok(block,'configuration block missing');
for(const [saved,address,version] of [[null,url,'v0.7-beta2'],[{},url,'v0.7-beta2'],[{manifestUrl:'',version:'v0.7-beta1'},url,'v0.7-beta2'],[{manifestUrl:old,version:'v0.7-beta1'},url,'v0.7-beta2'],[{manifestUrl:url,version:'v0.7-beta1'},url,'v0.7-beta2'],[{manifestUrl:custom,version:'custom-version'},custom,'custom-version'],[{manifestUrl:custom},custom,'v0.7-beta1']]){
 const cfg=vm.runInNewContext(block[0]+'\ncfg',{CFG_KEY:'cfg',localStorage:{getItem:()=>saved===null?null:JSON.stringify({...saved,classId:'existing'}),setItem(){throw Error('unexpected write')}}});
 assert.equal(cfg.manifestUrl,address);assert.equal(cfg.version,version);assert.equal(cfg.classId,saved===null?'hojaboard':'existing');assert.equal(cfg.questionCompatibility,'hoja15-HOJA15-REMOTE-38-20261129-R5');
}
console.log('PASS 7 default URL/version migration cases');
