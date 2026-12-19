// PHONE-RESTORE-GUIDE: backup marker + one-time replace guidance (PO 2026-12-20).
'use strict';
const assert=require('assert');
const path=require('path');
const guide=require(path.join(__dirname,'phone-restore-guide.js'));

function fakeWindow({dual=true,registered,store}={}){
 const listeners={};const body={children:[],append(...n){for(const c of n){c.parent=body;this.children.push(c);}}};
 function el(tag){return {tag,children:[],attrs:{},textContent:'',append(...n){this.children.push(...n);},setAttribute(k,v){this.attrs[k]=v;},remove(){body.children=body.children.filter(x=>x!==this);},showModal(){this.opened=true;},close(){this.opened=false;}};}
 const w={document:{readyState:'complete',body,createElement:el,addEventListener(){}},
  localStorage:store,addEventListener(n,f){(listeners[n]=listeners[n]||[]).push(f);},fire(n){for(const f of listeners[n]||[])f();}};
 w.top=w;if(dual)w.__hojaDualTransportTrial=true;if(registered!==undefined)w.__hojaPhoneRegistered=registered;
 return w;
}
function storage(){const m=new Map();return {m,getItem:k=>m.has(k)?m.get(k):null,setItem:(k,v)=>m.set(k,String(v)),removeItem:k=>m.delete(k)};}
const dialogs=w=>w.document.body.children.filter(c=>c.id==='hojaPhoneRestoreGuide');
// Simulates the dashboard's backup object with the patched spread.
const backup=w=>({format:'teacher-tools-transfer',version:2,profile:'with-students',photosIncluded:false,...(w.__hojaPhoneRestore?.backupMarker()||{}),values:{}});

// 1. Registered source PC -> marker is exactly one boolean.
{const w=fakeWindow({registered:true,store:storage()});guide.install(w);
 const b=backup(w);assert.strictEqual(b.phoneRegistered,true);
 assert.deepStrictEqual(Object.keys(b),['format','version','profile','photosIncluded','phoneRegistered','values']);
 assert.ok(!/board|class|token|code|key/i.test(JSON.stringify({phoneRegistered:b.phoneRegistered})));}
// 1b. Registration committed during this session (event) -> marker.
{const w=fakeWindow({store:storage()});guide.install(w);
 assert.deepStrictEqual(w.__hojaPhoneRestore.backupMarker(),{});w.fire('hoja-native-paired');
 assert.deepStrictEqual(w.__hojaPhoneRestore.backupMarker(),{phoneRegistered:true});}
// 2. Never used -> backup object identical to today's (no marker key at all).
{const w=fakeWindow({store:storage()});guide.install(w);
 const b=backup(w);assert.ok(!('phoneRegistered' in b));
 assert.deepStrictEqual(Object.keys(b),['format','version','profile','photosIncluded','values']);}
// 3. Marker present, new unregistered PC -> guidance exactly once (across reloads).
{const st=storage();let w=fakeWindow({store:st});guide.install(w);
 w.__hojaPhoneRestore.restored({format:'teacher-tools-transfer',phoneRegistered:true});
 assert.strictEqual(dialogs(w).length,0,'not before reload');
 w=fakeWindow({store:st});guide.install(w);assert.strictEqual(dialogs(w).length,1,'shown after reload');
 const d=dialogs(w)[0];assert.ok(d.opened);assert.ok(d.children[0].textContent.includes("'멀티게임'")&&d.children[0].textContent.includes('교체')&&!d.children[0].textContent.includes('알림 영역'));
 assert.ok(!/IP|인증서|ADB|JWT|토큰|token/i.test(d.children[0].textContent),'no technical words');
 w=fakeWindow({store:st});guide.install(w);assert.strictEqual(dialogs(w).length,0,'only once');
 assert.strictEqual(st.m.size,0);}
// 4. Marker absent / old backup / settings-only legacy -> no guidance, storage untouched.
for(const raw of [{format:'teacher-tools-transfer',version:2},{format:'teacher-tools-backup',version:1},{phoneRegistered:'true'},{phoneRegistered:1},null]){
 const st=storage();st.setItem('class-theme','dark');let w=fakeWindow({store:st});guide.install(w);
 w.__hojaPhoneRestore.restored(raw);w=fakeWindow({store:st});guide.install(w);
 assert.strictEqual(dialogs(w).length,0);assert.deepStrictEqual([...st.m.keys()],['class-theme']);}
// 5. Marker present but this PC is already registered -> no guidance.
{const st=storage();let w=fakeWindow({registered:true,store:st});guide.install(w);
 w.__hojaPhoneRestore.restored({phoneRegistered:true});w=fakeWindow({registered:true,store:st});guide.install(w);
 assert.strictEqual(dialogs(w).length,0);assert.strictEqual(st.m.size,0);}
// 6. Not the dual trial page (ordinary board) -> not installed: no marker, no guidance.
{const st=storage();st.setItem(guide.KEY,'1');const w=fakeWindow({dual:false,registered:true,store:st});
 assert.strictEqual(guide.install(w),null);assert.strictEqual(w.__hojaPhoneRestore,undefined);
 assert.deepStrictEqual(Object.keys(backup(w)),['format','version','profile','photosIncluded','values']);assert.strictEqual(dialogs(w).length,0);}
console.log('HOJA_RESULT PHONE-RESTORE-GUIDE PASS marker_only_when_registered_guidance_once_absent_marker_unchanged');
