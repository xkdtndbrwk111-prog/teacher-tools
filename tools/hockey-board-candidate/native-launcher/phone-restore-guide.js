// Phone-registration hint across backup/restore (PO 2026-12-20). NOT RELEASE.
// Active only in the dual native trial page (window.__hojaDualTransportTrial,
// set by the native host). The backup carries ONE non-secret boolean,
// phoneRegistered:true, and only when this PC holds a committed phone
// registration (window.__hojaPhoneRegistered from the native host, or the
// host's 'hoja-native-paired' event after a registration in this session).
// No board ID, class, code, key or token is ever written. After a restore on
// a PC without a registration, the replace guidance is shown once. Absent
// marker (never used, or an old backup): nothing is added or shown.
(function(root,factory){
 const api=factory();
 if(typeof module==='object'&&module.exports)module.exports=api;else api.install(root);
})(typeof window!=='undefined'?window:globalThis,function(){
 'use strict';
 const KEY='hoja-phone-replace-guide-v1';
 const TEXT='이 백업은 휴대폰과 연결해 쓰던 호자보드에서 만들었습니다. 이 PC에서도 휴대폰과 연결하려면 화면 오른쪽 아래 알림 영역의 호자보드 아이콘에서 \'멀티게임 메인 서버 연결\'을 열고 \'이전 보드 교체\'를 눌러 안내를 따라 주세요.';
 function install(w){
  if(!w||w.top!==w||w.__hojaDualTransportTrial!==true||w.__hojaPhoneRestore)return null;
  let registered=w.__hojaPhoneRegistered===true;
  w.addEventListener('hoja-native-paired',()=>{registered=true;});
  const d=w.document;
  const api={
   // Spread into the backup object: {} (unchanged backup) unless registered.
   backupMarker(){return registered?{phoneRegistered:true}:{};},
   // Called after a successful restore with the decoded backup file.
   restored(raw){
    try{
     if(raw&&typeof raw==='object'&&raw.phoneRegistered===true&&!registered)w.localStorage.setItem(KEY,'1');
     else w.localStorage.removeItem(KEY);
    }catch(e){}
   },
   // Shows the guidance once (the restore reloads the page first).
   showPending(){
    let v=null;try{v=w.localStorage.getItem(KEY);}catch(e){return false;}
    if(v!=='1')return false;
    try{w.localStorage.removeItem(KEY);}catch(e){}
    if(registered||!d||!d.body)return false;
    const dlg=d.createElement('dialog');dlg.id='hojaPhoneRestoreGuide';
    const p=d.createElement('p');p.textContent=TEXT;
    const ok=d.createElement('button');ok.type='button';ok.textContent='확인';ok.onclick=()=>{if(typeof dlg.close==='function')dlg.close();dlg.remove();};
    dlg.append(p,ok);d.body.append(dlg);
    if(typeof dlg.showModal==='function')dlg.showModal();else dlg.setAttribute('open','');
    return true;
   }
  };
  Object.defineProperty(w,'__hojaPhoneRestore',{value:Object.freeze(api),writable:false,configurable:false});
  if(d&&d.readyState==='loading')d.addEventListener('DOMContentLoaded',()=>api.showPending());else api.showPending();
  return api;
 }
 return {install,KEY,TEXT};
});
