// PHONE-CONNECT-CARD: 멀티게임 card when unregistered, game menu when
// registered, HOJA phone notice only on the host event (PO 2026-12-20).
'use strict';
const assert=require('assert');
const path=require('path');
const card=require(path.join(__dirname,'phone-connect-card.js'));

function fakeWindow({dual=true,registered,webview=true}={}){
 const listeners={},docListeners=[];const posted=[];
 const body={children:[],append(...n){for(const c of n){this.children.push(c);}}};
 function el(tag){const e={tag,children:[],attrs:{},style:{},textContent:'',id:'',
  append(...n){this.children.push(...n);},setAttribute(k,v){this.attrs[k]=v;},
  remove(){body.children=body.children.filter(x=>x!==this);},showModal(){this.opened=true;}};return e;}
 const w={document:{body,createElement:el,addEventListener(n,f,capture){docListeners.push({n,f,capture});}},
  addEventListener(n,f){(listeners[n]=listeners[n]||[]).push(f);},fire(n){for(const f of listeners[n]||[])f();}};
 if(webview)w.chrome={webview:{postMessage(m){posted.push(m);}}};
 w.top=w;if(dual)w.__hojaDualTransportTrial=true;if(registered!==undefined)w.__hojaPhoneRegistered=registered;
 // Simulated 멀티게임 button: the page's own handler opens the game menu.
 w.menuOpened=0;
 w.clickMulti=()=>{
  let stopped=false;const target={closest:s=>s==='#hojaMultiOpen'?target:null};
  const ev={target,preventDefault(){},stopImmediatePropagation(){stopped=true;}};
  for(const l of docListeners)if(l.n==='click'&&l.capture)l.f(ev);
  if(!stopped)w.menuOpened++;
 };
 w.clickOther=()=>{const ev={target:{closest:()=>null},preventDefault(){},stopImmediatePropagation(){throw new Error('must not stop')}};for(const l of docListeners)if(l.n==='click')l.f(ev);};
 w.posted=posted;return w;
}
const byId=(w,id)=>w.document.body.children.filter(c=>c.id===id);
const texts=n=>[n.textContent,...(n.children||[]).flatMap(texts)].join(' ');
const tech=/IP|인증서|ADB|adb|JWT|토큰|token|JSON|주소|포트|트레이|알림 영역|디버깅/;

// 1. Unregistered: 멀티게임 shows the card "휴대폰 연결하기" with one 등록 button; menu not opened.
{const w=fakeWindow();assert.ok(card.install(w));
 w.clickMulti();assert.strictEqual(w.menuOpened,0);
 const c=byId(w,'hojaPhoneConnectCard');assert.strictEqual(c.length,1);assert.ok(c[0].opened);
 assert.strictEqual(c[0].children[0].textContent,'휴대폰 연결하기');
 const buttons=c[0].children.filter(x=>x.tag==='button');assert.deepStrictEqual(buttons.map(b=>b.textContent),['등록','닫기']);
 assert.ok(!tech.test(texts(c[0])),'no technical words in the card');
 w.clickMulti();assert.strictEqual(byId(w,'hojaPhoneConnectCard').length,1,'one card');
 buttons[0].onclick();assert.deepStrictEqual(w.posted,['{"kind":"hoja-board-register"}']);
 assert.strictEqual(byId(w,'hojaPhoneConnectCard').length,0);
 w.clickOther();}
// 1b. 닫기 sends nothing.
{const w=fakeWindow();card.install(w);w.clickMulti();
 byId(w,'hojaPhoneConnectCard')[0].children.find(x=>x.textContent==='닫기').onclick();
 assert.deepStrictEqual(w.posted,[]);assert.strictEqual(byId(w,'hojaPhoneConnectCard').length,0);}
// 2. Registered (host flag): the existing game menu, no card.
{const w=fakeWindow({registered:true});card.install(w);
 w.clickMulti();assert.strictEqual(w.menuOpened,1);assert.strictEqual(byId(w,'hojaPhoneConnectCard').length,0);}
// 2b. Registered during this session (pairing event): menu from then on, card closed.
{const w=fakeWindow();card.install(w);w.clickMulti();w.fire('hoja-native-paired');
 assert.strictEqual(byId(w,'hojaPhoneConnectCard').length,0);w.clickMulti();assert.strictEqual(w.menuOpened,1);}
// 3. HOJA phone attached (host event) while unregistered: one dismissible notice.
{const w=fakeWindow();card.install(w);w.fire('hoja-phone-attached');w.fire('hoja-phone-attached');
 const n=byId(w,'hojaPhoneAttachedNotice');assert.strictEqual(n.length,1);
 assert.strictEqual(n[0].children[0].textContent,'휴대폰이 연결되었습니다 · 등록하기');assert.ok(!tech.test(texts(n[0])));
 n[0].children[1].onclick();assert.strictEqual(byId(w,'hojaPhoneAttachedNotice').length,0);assert.deepStrictEqual(w.posted,[]);
 w.fire('hoja-phone-attached');byId(w,'hojaPhoneAttachedNotice')[0].children[0].onclick();
 assert.deepStrictEqual(w.posted,['{"kind":"hoja-board-register"}']);assert.strictEqual(byId(w,'hojaPhoneAttachedNotice').length,0);}
// 4. No HOJA phone (no event): no notice, no element at all until 멀티게임 is pressed.
{const w=fakeWindow();card.install(w);assert.strictEqual(w.document.body.children.length,0);assert.deepStrictEqual(w.posted,[]);}
// 4b. Registered PC: the event never shows a notice.
{const w=fakeWindow({registered:true});card.install(w);w.fire('hoja-phone-attached');assert.strictEqual(w.document.body.children.length,0);}
// 5. Ordinary board (not the dual trial page) or a frame: not installed, 멀티게임 unchanged.
{const w=fakeWindow({dual:false});assert.strictEqual(card.install(w),null);w.clickMulti();assert.strictEqual(w.menuOpened,1);
 w.fire('hoja-phone-attached');assert.strictEqual(w.document.body.children.length,0);
 const f=fakeWindow();f.top={};assert.strictEqual(card.install(f),null);}
// 6. Installs once; host bridge missing -> 등록 fails quietly (no throw).
{const w=fakeWindow({webview:false});const a=card.install(w);assert.ok(a);assert.strictEqual(card.install(w),null);
 w.clickMulti();byId(w,'hojaPhoneConnectCard')[0].children[2].onclick();}
console.log('HOJA_RESULT PHONE-CONNECT-CARD PASS card_when_unregistered_menu_when_registered_notice_only_with_hoja_phone_fixed_message');
