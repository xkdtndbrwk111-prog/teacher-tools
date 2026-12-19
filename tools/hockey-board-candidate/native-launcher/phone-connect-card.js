// Board entry points for USB registration (PO 2026-12-20). NOT RELEASE.
// Dual native trial page only (window.__hojaDualTransportTrial from the host).
// (1) The bottom '멀티게임' button on a PC without a phone registration shows
//     one card "휴대폰 연결하기" with one '등록' button; once registered the
//     button opens the existing game menu unchanged.
// (2) 'hoja-phone-attached' (sent by the native host only when a phone with
//     the HOJA classroom app is attached over the approved link) shows one
//     dismissible notice "휴대폰이 연결되었습니다 · 등록하기". Without that event
//     nothing is shown: a teacher who never connects a HOJA phone sees no change.
// '등록' sends one fixed message; the native host opens its own dialog, which
// asks the phone. Nothing else (no ID, code or key) is sent or read here.
(function(root,factory){
 const api=factory();
 if(typeof module==='object'&&module.exports)module.exports=api;else api.install(root);
})(typeof window!=='undefined'?window:globalThis,function(){
 'use strict';
 const MESSAGE='{"kind":"hoja-board-register"}';
 const CARD_TITLE='휴대폰 연결하기';
 const CARD_TEXT='휴대폰과 연결하면 멀티게임을 쓸 수 있습니다.\n1. 휴대폰을 USB로 연결하고 휴대폰 앱에서 \'교실 서버 시작\'을 누르세요.\n2. 아래 \'등록\'을 누르고, 휴대폰에 요청이 뜨면 \'승인\'을 눌러 주세요.';
 const NOTICE_TEXT='휴대폰이 연결되었습니다 · 등록하기';
 function install(w){
  if(!w||w.top!==w||w.__hojaDualTransportTrial!==true||w.__hojaPhoneConnect)return null;
  const d=w.document;let registered=w.__hojaPhoneRegistered===true;let card=null,notice=null;
  const post=()=>{try{w.chrome.webview.postMessage(MESSAGE);return true;}catch(e){return false;}};
  function hideAll(){if(card){card.remove();card=null;}if(notice){notice.remove();notice=null;}}
  function button(text,onclick){const b=d.createElement('button');b.type='button';b.textContent=text;b.onclick=onclick;return b;}
  function showCard(){
   if(registered)return false;if(notice){notice.remove();notice=null;}if(card)return true;
   card=d.createElement('dialog');card.id='hojaPhoneConnectCard';
   const h=d.createElement('h3');h.textContent=CARD_TITLE;
   const p=d.createElement('p');p.textContent=CARD_TEXT;p.style.whiteSpace='pre-line';
   const reg=button('등록',()=>{hideAll();post();});const close=button('닫기',()=>hideAll());
   card.append(h,p,reg,close);d.body.append(card);
   if(typeof card.showModal==='function')card.showModal();else card.setAttribute('open','');
   return true;
  }
  function showNotice(){
   if(registered||card||notice)return false;
   notice=d.createElement('div');notice.id='hojaPhoneAttachedNotice';notice.setAttribute('role','status');
   notice.style.cssText='position:fixed;right:24px;bottom:24px;z-index:2147480001;display:flex;gap:8px;align-items:center;padding:12px 14px;border-radius:12px;background:#223a53;color:#edf3fb;font:600 17px system-ui';
   const go=button(NOTICE_TEXT,()=>{hideAll();post();});const x=button('×',()=>{if(notice){notice.remove();notice=null;}});x.setAttribute('aria-label','닫기');
   notice.append(go,x);d.body.append(notice);return true;
  }
  // Capture phase: runs before the existing 멀티게임 handler only while unregistered.
  d.addEventListener('click',e=>{
   if(registered)return;
   const t=e.target&&typeof e.target.closest==='function'?e.target.closest('#hojaMultiOpen'):null;
   if(!t)return;
   e.preventDefault();e.stopImmediatePropagation();showCard();
  },true);
  w.addEventListener('hoja-phone-attached',()=>{showNotice();});
  w.addEventListener('hoja-native-paired',()=>{registered=true;hideAll();});
  const api=Object.freeze({showCard,showNotice,isRegistered:()=>registered});
  Object.defineProperty(w,'__hojaPhoneConnect',{value:api,writable:false,configurable:false});
  return api;
 }
 return {install,MESSAGE,CARD_TITLE,CARD_TEXT,NOTICE_TEXT};
});
