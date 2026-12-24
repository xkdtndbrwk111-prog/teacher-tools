'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const { webcrypto } = require('node:crypto');
const { TextDecoder } = require('node:util');

const root = path.resolve(__dirname, '../..');
const out = process.env.HOJA_DOMAIN_OUTPUT;
assert.ok(out, 'build candidate first and set HOJA_DOMAIN_OUTPUT');
const read = (base, p) => fs.readFileSync(path.join(base, p), 'utf8');
const json = p => JSON.parse(read(root, p));
const legacy = 'https://xkdtndbrwk111-prog.github.io/teacher-tools/';
const mirror = 'https://hoja.kr/';
const inputs = {
  native: json('stable/native-v2/installer.json'),
  signed: json('stable/native-v2/latest.json'),
  android: json('stable/android-v1/installer.json')
};
const original = read(root, 'hoja-board/index.html');
const preview = read(out, 'hoja-board/index.html');
const scripts = html => Array.from(html.matchAll(/<script>([\s\S]*?)<\/script>/g), m => m[1]);
async function install(html, page, scenario = '') {
  const nodes = new Map(), calls = [];
  const get = id => {
    if (!nodes.has(id)) nodes.set(id, {hidden: true, textContent: '', href: '',
      removeAttribute(key) { delete this[key]; }, getContext() { return {fillRect() {}}; }});
    return nodes.get(id);
  };
  async function fetch(url, options) {
    const href = String(url);
    calls.push({href, options});
    if (scenario === 'network') throw Error('simulated unavailable');
    const response = data => ({ok: true, json: async () => structuredClone(data)});
    if (href === legacy + 'stable/native-v2/installer.json') {
      return response(scenario === 'file' ? {...inputs.native, file: '../evil.zip'} : inputs.native);
    }
    if (href === legacy + 'stable/native-v2/latest.json') {
      return response(scenario === 'signature' ? {...inputs.signed, signature: 'AAAA'} : inputs.signed);
    }
    if (href === legacy + 'stable/android-v1/installer.json') return response(inputs.android);
    if (href === legacy + 'stable/android-v1/HOJA-Classroom.apk' && options.method === 'HEAD') {
      return {ok: true, headers: {get: key => key === 'content-type' ? 'application/vnd.android.package-archive' :
        key === 'content-length' ? String(inputs.android.bytes + (scenario === 'size' ? 1 : 0)) : null}};
    }
    throw Error('unexpected network destination: ' + href);
  }
  const context = {document: {getElementById: get}, location: new URL(page),
    crypto: webcrypto, TextDecoder, Uint8Array, URL, atob, fetch};
  for (const script of scripts(html)) await vm.runInNewContext(script, context);
  return {get, calls};
}

test('legacy publisher still works with real signed release fixture', async () => {
  const {get, calls} = await install(original, legacy + 'hoja-board/');
  assert.equal(get('download').href, legacy + 'stable/native-v2/' + inputs.native.file);
  assert.equal(get('apk-download').href, legacy + 'stable/android-v1/HOJA-Classroom.apk');
  assert.equal(get('apk-qr').hidden, false);
  assert.ok(calls.every(c => c.options.credentials === 'same-origin'));
});

for (const origin of [mirror, 'https://candidate.example.invalid/']) {
  test('candidate pins public releases from ' + origin, async () => {
    const {get, calls} = await install(preview, origin + 'hoja-board/');
    assert.equal(get('download').href, legacy + 'stable/native-v2/' + inputs.native.file);
    assert.equal(get('apk-download').href, legacy + 'stable/android-v1/HOJA-Classroom.apk');
    assert.equal(get('apk-qr').hidden, false);
    assert.equal(calls.length, 4);
    assert.ok(calls.every(c => c.href.startsWith(legacy) && c.options.credentials === 'omit' && c.options.redirect === 'error'));
    assert.ok(preview.includes('href="' + legacy + 'hoja-board/"'));
  });
}

for (const scenario of ['network', 'signature', 'file', 'size']) {
  test('fails closed: ' + scenario, async () => {
    const {get} = await install(preview, mirror + 'hoja-board/', scenario);
    if (scenario !== 'size') {
      assert.equal(get('download').hidden, true);
      assert.equal(get('download').href, undefined);
    }
    if (scenario === 'network' || scenario === 'size') {
      assert.equal(get('apk-download').hidden, true);
      assert.equal(get('apk-qr').hidden, true);
    }
  });
}

test('hub relative navigation stays in its own origin; existing external routes stay unchanged', () => {
  const src = read(out, 'hub.js').split('function createIcon(')[0];
  const urls = base => vm.runInNewContext(src + '\nAPPS.map(a=>[a.id,navigationUrl(a)]);', {URL, document:{baseURI:base}});
  const a = Object.fromEntries(urls(legacy)), b = Object.fromEntries(urls(mirror));
  for (const [id, route] of [['hanja','hanja/'],['seating','seating/'],['dashboard','hoja-board/']]) {
    assert.equal(a[id], legacy + route);
    assert.equal(b[id], mirror + route);
  }
  for (const id of ['mario-game','hoja-minigames']) {
    assert.ok(a[id].startsWith('https://'));
    assert.equal(a[id], b[id]);
  }
});

test('shared roster is read-only and new origin can start empty', async () => {
  const src = read(out, 'shared/student-registry.js');
  const url = 'data:text/javascript;base64,' + Buffer.from(src.replace('import.meta.url', JSON.stringify(mirror + 'shared/student-registry.js'))).toString('base64');
  const {readStudents, ACTIVE_ROSTER_KEY, STUDENT_STORAGE_KEY} = await import(url);
  const values = new Map();
  const storage = {getItem: k => values.get(k) ?? null, setItem() { throw Error('unexpected write'); }};
  assert.equal(readStudents(storage).length, 0);
  values.set(STUDENT_STORAGE_KEY, JSON.stringify({students:[{id:'virtual-1',name:'가상학생'}]}));
  assert.equal(readStudents(storage)[0].id, 'virtual-1');
  values.set(ACTIVE_ROSTER_KEY, JSON.stringify({students:[{id:'virtual-2',name:'가상학생2'}]}));
  assert.equal(readStudents(storage)[0].id, 'virtual-2');
  assert.ok(readStudents(storage)[0].sprite.startsWith(mirror));
});

test('metrics remain off even with launch flag on on candidate origin', () => {
  vm.runInNewContext(read(out, 'usage-stats.js'), {
    window: {TT_LAUNCH_METRICS: {enabled: true}}, location: new URL(mirror),
    fetch() { throw Error('candidate must not access metrics'); }
  });
});

test('no signed payload, workflow, backend, or legacy release copies in candidate', () => {
  for (const rel of ['stable', '.github', 'tools', 'runtime-src', 'classroom/cloud', 'CNAME', 'feedback-auth-bridge.js']) {
    assert.equal(fs.existsSync(path.join(out, rel)), false, rel);
  }
  assert.equal(read(out, 'hub.js'), read(root, 'hub.js'));
  assert.notEqual(original, preview);
});

test('candidate class-life has no cloud implementation or working survey QR', async () => {
  for (const rel of ['classroom/host/life-cloud.mjs','classroom/host/life-cloud-config.mjs']) {
    assert.equal(fs.existsSync(path.join(out,rel)),false,rel);
    assert.equal(fs.existsSync(path.join(root,rel)),true,'legacy preserved: '+rel);
  }
  assert.match(read(out,'classroom/host/life-mount.js'),/id="life-phone-send" disabled/);
  const {normalizePresentation}=await import(require('node:url').pathToFileURL(path.join(out,'classroom/host/presentation-protocol.mjs')).href);
  for(const url of ['https://teacher-tools-class-life-397335421867.asia-northeast3.run.app/survey/','http://127.0.0.1:4188/','https://example.invalid/']){
    assert.throws(()=>normalizePresentation({kind:'life-qr',payload:{url,year:2027,month:3,className:'가상',open:true}},mirror),/서버폰 설문 QR/);
  }
  const src=mirror+'shared/assets/students/boy1_brown_green.png';
  assert.equal(normalizePresentation({kind:'pe',payload:{teams:[[{id:'a',name:'가상1',src}],[{id:'b',name:'가상2',src}]]}},mirror).kind,'pe');
  for(const rel of ['classroom/grades/google-config.mjs','classroom/grades/google-cloud.mjs']){
    assert.equal(read(out,rel),read(root,rel),rel);
  }
});
