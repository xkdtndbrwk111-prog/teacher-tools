#!/usr/bin/env node
// HOJA IPC operation-surface consistency (static, read-only). Node 22, no deps.
// Usage: node allowlist-consistency.mjs --root <e65a10f checkout> --p5 <94de67d checkout>
// Prints a matrix of operations per layer and HOJA_RESULT I4 lines for every
// operation present in some layer of a runtime chain and missing in another.
// Exit 0 = extraction succeeded (findings are OBSERVED, not failures).
// Exit 1 = extraction failed (pattern/guard not found) = harness error.
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const argv = process.argv.slice(2);
const opt = (name, def) => { const i = argv.indexOf(name); return i >= 0 && argv[i + 1] ? argv[i + 1] : def; };
const ROOT = opt('--root', '.');
const P5 = opt('--p5', 'p5-source');

class ExtractionError extends Error {}
const fail = (msg) => { throw new ExtractionError(msg); };
const read = (base, rel) => {
  try { return readFileSync(join(base, rel), 'utf8').replace(/^﻿/, '').replace(/\r\n/g, '\n'); }
  catch (e) { fail(`cannot read ${rel}: ${e.code || e.message}`); }
};
const opsIn = (text) => [...text.matchAll(/["']([a-z][a-z-]*)["']/g)].map((m) => m[1]);
const nonEmpty = (name, set) => { if (!set.size) fail(`empty op set: ${name}`); return set; };
const must = (name, text, needle) => { if (!text.includes(needle)) fail(`guard not found in ${name}: ${needle.slice(0, 90)}`); };

// ---------- JS bootstrap allowlists
function jsSet(name, text, re) {
  const m = text.match(re); if (!m) fail(`allowlist not found: ${name}`);
  return nonEmpty(name, new Set(opsIn(m[1])));
}
// ---------- UI callers: request('op' / request("op" and command(b,id,'op')
function uiCalls(name, text) {
  const s = new Set();
  for (const m of text.matchAll(/\brequest\(\s*["']([a-z][a-z-]*)["']/g)) s.add(m[1]);
  for (const m of text.matchAll(/\bcommand\(\s*b\s*,\s*id\s*,\s*["']([a-z][a-z-]*)["']\s*\)/g)) s.add(m[1]);
  return nonEmpty(name, s);
}
// ---------- C# pipe Allowed(): Map op -> 'Y' (always reachable) | 'D' (dualTrial-gated)
function csAllowed(name, text) {
  const start = text.search(/bool Allowed\(string op,\s*Dictionary<string,object> a\)\s*\{/);
  if (start < 0) fail(`Allowed() not found: ${name}`);
  const end = text.indexOf('default:return false;', start);
  if (end < 0) fail(`Allowed() default not found: ${name}`);
  const body = text.slice(start, end);
  const out = new Map();
  for (const line of body.split('\n')) {
    const labels = [...line.matchAll(/case\s+"([a-z][a-z-]*)"\s*:/g)].map((m) => m[1]);
    if (!labels.length) continue;
    const gated = /:\s*return\s+dualTrial\s*&&/.test(line);
    for (const op of labels) out.set(op, out.get(op) === 'Y' ? 'Y' : gated ? 'D' : 'Y');
  }
  if (!out.size) fail(`no case labels: ${name}`);
  return out;
}
// ---------- Go functions
function goFunc(name, text, sig) {
  const i = text.indexOf(sig); if (i < 0) fail(`function not found: ${name} ${sig}`);
  const j = text.indexOf('\nfunc', i + sig.length);
  return text.slice(i, j < 0 ? text.length : j);
}
function goOps(name, body) {
  const s = new Set();
  for (const m of body.matchAll(/q\.Op\s*[!=]=\s*"([a-z][a-z-]*)"/g)) s.add(m[1]);
  for (const m of body.matchAll(/^\s*case\s+((?:"[a-z][a-z-]*"\s*,?\s*)+):/gm)) for (const op of opsIn(m[1])) s.add(op);
  return nonEmpty(name, s);
}

const rows = [];
const results = [];
const emit = (id, status, detail) => results.push(`HOJA_RESULT ${id} ${status} ${detail}`);

try {
  // (a) bootstraps
  const nbootT = read(ROOT, 'tools/multigame76/native-webview-bootstrap.js');
  const hbootT = read(ROOT, 'tools/hockey-board-candidate/hockey-webview-bootstrap.js');
  const dbootT = read(ROOT, 'tools/dual-board-candidate/dual-bootstrap.js');
  const BOOT_N = jsSet('native-webview-bootstrap.js', nbootT, /const allowed=new Set\(\[([^\]]*)\]\)/);
  const BOOT_H = jsSet('hockey-webview-bootstrap.js', hbootT, /!\[([^\]]*)\]\.includes\(op\)/);
  const BOOT_D = jsSet('dual-bootstrap.js', dbootT, /const allowed=new Set\(\[([^\]]*)\]\)/);
  // UI callers (adapter + bootstrap's own identity call)
  const UI_N = uiCalls('native-room-adapter.js', read(ROOT, 'tools/multigame76/native-room-adapter.js') + '\n' + nbootT.replace(/const allowed=new Set\(\[[^\]]*\]\)/, ''));
  const UI_H = uiCalls('hockey-native-adapter.js', read(ROOT, 'tools/hockey-board-candidate/hockey-native-adapter.js') + '\n' + hbootT.replace(/!\[[^\]]*\]\.includes\(op\)/, ''));
  const UI_D = uiCalls('dual-native-adapter.js', read(ROOT, 'tools/dual-board-candidate/dual-native-adapter.js') + '\n' + dbootT.replace(/const allowed=new Set\(\[[^\]]*\]\)/, ''));

  // (b) C# pipes
  const PIPE_N = csAllowed('native-webview-pipe.cs', read(ROOT, 'tools/multigame76/native-webview-pipe.cs'));
  const PIPE_D = csAllowed('dual-webview-pipe.cs', read(ROOT, 'tools/dual-board-candidate/dual-webview-pipe.cs'));
  // Generated copies: verify the pinned patch scripts keep the case-label set.
  const hpatch = read(ROOT, 'tools/hockey-board-candidate/native-launcher/patch_hockey_launcher.py');
  must('patch_hockey_launcher.py', hpatch, `'case "open-linked":return LinkedRoster(a,"air-hockey",20);'`);
  const upatch = read(ROOT, 'tools/hockey-board-candidate/native-launcher/patch_usbonly_launcher.py');
  must('patch_usbonly_launcher.py', upatch, `'case "minimal-refresh":return dualTrial&&!usbOnlyTrial&&Keys(a);'`);
  must('patch_usbonly_launcher.py', upatch, `'case "minimal-action":return dualTrial&&!usbOnlyTrial&&Keys(a,"roomId","action")'`);
  // Hockey copy: same labels; constructed with dualTrial=false -> 'D' ops unreachable.
  const PIPE_H = new Map([...PIPE_N].filter(([, v]) => v === 'Y'));
  // usb-only copy: dualTrial=true, minimal-* denied by !usbOnlyTrial.
  const PIPE_U = new Map([...PIPE_N].filter(([op]) => op !== 'minimal-refresh' && op !== 'minimal-action').map(([op]) => [op, 'Y']));
  const PIPE_NL = new Map([...PIPE_N].filter(([, v]) => v === 'Y'));      // native pipe dualTrial=false
  const PIPE_ND = new Map([...PIPE_N].map(([op]) => [op, 'Y']));          // native pipe dualTrial=true

  // (c) Go hockey/dual broker (e65a10f)
  const NB = 'tools/hockey-board-candidate/native-broker/internal/nativeboard/';
  const brokerT = read(ROOT, NB + 'broker.go');
  const dualT = read(ROOT, NB + 'dual_broker.go');
  const usbT = read(ROOT, NB + 'usb_only.go');
  const startT = read(ROOT, NB + 'usb_only_startup.go');
  const legacyBody = goFunc('broker.go', brokerT, 'func(b *Broker)runLegacy(');
  const GO_LEGACY = goOps('runLegacy', legacyBody);
  const runBody = goFunc('dual_broker.go', dualT, 'func(b *Broker)run(');
  must('dual run', runBody, 'if b.usbOnly!=nil{return b.runUSBOnly(ctx,q)}');
  must('dual run', runBody, 'if b.dual==nil{return b.runLegacy(ctx,q)}');
  must('dual run', runBody, 'if q.Op=="transport-status"{');
  must('dual run', runBody, 'if q.Op=="pair-request"||q.Op=="pair-claim"{return nil,errAutoHold}');
  must('dual run', runBody, 'return b.runLegacy(fenced,q)');
  must('dual run', runBody, 'if a.mode!="supabase"{return nil,errAutoHold}');
  const cloudIdx = runBody.indexOf('if a.mode!="supabase"{return nil,errAutoHold}');
  const GO_DUAL_CLOUD = new Set(['transport-status', ...goOps('dual run (supabase)', runBody.slice(cloudIdx))]);
  const GO_DUAL_USB = new Set(['transport-status', ...[...GO_LEGACY].filter((op) => op !== 'pair-request' && op !== 'pair-claim')]);
  const usbBody = goFunc('usb_only.go', usbT, 'func(b *Broker)runUSBOnly(');
  must('runUSBOnly', usbBody, 'if q.Op=="transport-status"{');
  must('runUSBOnly', usbBody, 'if a.mode!="usb"||q.Op=="pair-request"||q.Op=="pair-claim"||q.Op=="minimal-refresh"||q.Op=="minimal-action"{return nil,errAutoHold}');
  must('runUSBOnly', usbBody, 'return b.runLegacy(fenced,q)');
  const GO_USBONLY = new Set(['transport-status', ...[...GO_LEGACY].filter((op) => !['pair-request', 'pair-claim', 'minimal-refresh', 'minimal-action'].includes(op))]);
  must('usb_only_startup.go', startT, 'q.Op!="identity"');
  const GO_STARTUP = new Set(['identity']);

  // (e) bubble broker that the school kit embeds for the default (non-dual) path
  const bubbleT = read(P5, 'tools/serverpool-p5/internal/nativeboard/broker.go');
  const BUBBLE = goOps('94de67d run', goFunc('94de67d broker.go', bubbleT, 'func(b *Broker)run('));

  // ---------- matrix
  const layers = [
    ['UI-native', UI_N], ['BOOT-native', BOOT_N], ['PIPE-native', PIPE_N],
    ['UI-hockey', UI_H], ['BOOT-hockey', BOOT_H],
    ['UI-dualcand', UI_D], ['BOOT-dualcand', BOOT_D], ['PIPE-dualcand', PIPE_D],
    ['GO-legacy', GO_LEGACY], ['GO-dual-usb', GO_DUAL_USB], ['GO-dual-cloud', GO_DUAL_CLOUD],
    ['GO-usbonly', GO_USBONLY], ['GO-usbstartup', GO_STARTUP], ['BUBBLE-94de67d', BUBBLE],
  ];
  const all = new Set(); for (const [, s] of layers) for (const op of s.keys()) all.add(op);
  const ops = [...all].sort();
  const cell = (s, op) => (s instanceof Map ? (s.get(op) ?? '.') : s.has(op) ? 'Y' : '.');
  const w = Math.max(...ops.map((o) => o.length));
  console.log('# Operation matrix (Y=present, D=pipe case gated by dualTrial, .=absent)');
  layers.forEach(([n], i) => console.log(`#  c${String(i + 1).padStart(2, '0')} = ${n}`));
  console.log(`# ${'op'.padEnd(w)} ${layers.map((_, i) => `c${String(i + 1).padStart(2, '0')}`).join(' ')}`);
  for (const op of ops) console.log(`# ${op.padEnd(w)} ${layers.map(([, s]) => ` ${cell(s, op)} `).join(' ')}`);

  // ---------- runtime chains (what a page message can actually reach)
  const HOST_ONLY = new Set(['pair-request', 'pair-claim']);
  const chains = [
    ['school-default', 'multigame flag, no dual flag: native pipe dualTrial=false -> embedded bubble broker 94de67d',
      [['UI', UI_N], ['BOOT', BOOT_N], ['PIPE', PIPE_NL], ['BROKER', BUBBLE]]],
    ['school-dual-usb', 'dual-transport-trial flag, USB mode: native pipe dualTrial=true -> hockey broker run() usb branch',
      [['UI', UI_N], ['BOOT', BOOT_N], ['PIPE', PIPE_ND], ['BROKER', GO_DUAL_USB]]],
    ['school-dual-cloud', 'dual-transport-trial flag, Supabase mode: native pipe dualTrial=true -> hockey broker run() supabase branch',
      [['UI', UI_N], ['BOOT', BOOT_N], ['PIPE', PIPE_ND], ['BROKER', GO_DUAL_CLOUD]]],
    ['school-hockey', 'hockey flag: hockey pipe dualTrial=false -> hockey broker runLegacy (no --dual-trial)',
      [['UI', UI_H], ['BOOT', BOOT_H], ['PIPE', PIPE_H], ['BROKER', GO_LEGACY]]],
    ['usbonly-build', 'usb-only-board.yml build (not the school kit): usbonly pipe -> runUSBOnly',
      [['UI', UI_N], ['BOOT', BOOT_N], ['PIPE', PIPE_U], ['BROKER', GO_USBONLY]]],
    ['dualcand-compare', 'dual-board-candidate (comparison only, not shipped) -> runLegacy surface',
      [['UI', UI_D], ['BOOT', BOOT_D], ['PIPE', PIPE_D], ['BROKER', GO_LEGACY]]],
  ];
  const has = (s, op) => (s instanceof Map ? s.has(op) : s.has(op));
  let n = 0;
  for (const [cid, desc, cols] of chains) {
    console.log(`# chain ${cid}: ${desc}`);
    const u = new Set(); for (const [, s] of cols) for (const op of s.keys()) if (!HOST_ONLY.has(op)) u.add(op);
    for (const op of [...u].sort()) {
      const present = cols.filter(([, s]) => has(s, op)).map(([c]) => c);
      const missing = cols.filter(([, s]) => !has(s, op)).map(([c]) => c);
      if (!missing.length) continue;
      const P = new Set(present);
      let kind = 'layer-mismatch';
      if (P.has('BROKER') && !P.has('PIPE')) kind = (P.has('UI') ? 'ui-calls-but-host-blocks' : 'broker-op-unreachable-from-page');
      else if (P.has('PIPE') && !P.has('BROKER')) kind = 'host-forwards-broker-rejects';
      else if (P.has('UI') && !P.has('BOOT')) kind = 'ui-calls-but-bootstrap-blocks';
      else if (P.has('BOOT') && !P.has('UI') && P.has('PIPE') && P.has('BROKER')) kind = 'allowed-but-unused-by-ui';
      else if (P.has('BOOT') && !P.has('PIPE')) kind = 'bootstrap-allows-host-blocks';
      emit('I4', 'OBSERVED', `chain=${cid} op=${op} kind=${kind} present=${present.join(',') || '-'} missing=${missing.join(',')}`);
      n++;
    }
    for (const [c, s] of cols) if (c !== 'BROKER') for (const op of HOST_ONLY) if (has(s, op)) { emit('I4', 'OBSERVED', `chain=${cid} op=${op} kind=host-only-op-exposed layer=${c}`); n++; }
  }
  // Specific, named observations used by the validation plan
  emit('I4.REVIEW', 'OBSERVED', `confirm-result-review GO-legacy=${GO_LEGACY.has('confirm-result-review')} PIPE-native=${PIPE_N.has('confirm-result-review')} BOOT-native=${BOOT_N.has('confirm-result-review')} UI-native=${UI_N.has('confirm-result-review')} PIPE-dualcand=${PIPE_D.has('confirm-result-review')} BOOT-dualcand=${BOOT_D.has('confirm-result-review')} UI-dualcand=${UI_D.has('confirm-result-review')}`);
  emit('I4.TRANSPORT', 'OBSERVED', `transport-status GO-dual=${GO_DUAL_USB.has('transport-status')} PIPE-native=${PIPE_N.has('transport-status')} BOOT-native=${BOOT_N.has('transport-status')}`);
  emit('I4.BUBBLE-LINKED', 'OBSERVED', `open-linked PIPE-native(dualTrial=false)=${PIPE_NL.has('open-linked')} UI-native=${UI_N.has('open-linked')} BUBBLE-94de67d=${BUBBLE.has('open-linked')}`);
  emit('I4.SUMMARY', 'OBSERVED', `ops=${ops.length} chain-mismatches=${n}`);
  for (const r of results) console.log(r);
  process.exit(0);
} catch (e) {
  if (e instanceof ExtractionError) { console.log(`HOJA_RESULT HARNESS ERROR extraction: ${e.message}`); process.exit(1); }
  console.log(`HOJA_RESULT HARNESS ERROR ${e && e.name}: ${e && e.message}`); process.exit(1);
}
