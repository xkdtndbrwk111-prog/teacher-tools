/* Only the trusted WebView2 host can install this transport. No browser fallback. */
(function(root){"use strict";
// confirm-result-review waits for the native teacher dialog (max 30 s) plus one
// host pipe reply (max 42 s): 90 s keeps the page waiting for the host verdict.
const ALLOWED=Object.freeze(["identity","current","open","open-linked","setup","ready","start","invitation","retry","recover","minimal-refresh","minimal-action","confirm-result-review"]);
const REVIEW_TIMEOUT_MS=90000,DEFAULT_TIMEOUT_MS=45000;
const timeoutFor=op=>op==="confirm-result-review"?REVIEW_TIMEOUT_MS:DEFAULT_TIMEOUT_MS;
function connect(web,adapter,onReady,usbOnly=false){
 if(!web||typeof web.postMessage!=="function"||typeof web.addEventListener!=="function"||!adapter)return null;
 let next=0,closed=false;const pending=new Map();
 const receive=e=>{let m=e.data;if(typeof m==="string"){try{m=JSON.parse(m)}catch{return}}if(!m||m.kind!=="hoja-native-reply"||!Number.isSafeInteger(m.id))return;const p=pending.get(m.id);if(!p)return;pending.delete(m.id);clearTimeout(p.timer);if(m.ok===true)p.resolve(m.data);else p.reject(Error("native operation unavailable"));};
 web.addEventListener("message",receive);
 const allowed=new Set(ALLOWED);
 function request(op,args){if(closed||!allowed.has(op)||pending.size>=2)return Promise.reject(Error("native unavailable"));const id=++next;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{pending.delete(id);reject(Error("native response unconfirmed"));},timeoutFor(op));pending.set(id,{resolve,reject,timer});try{web.postMessage(JSON.stringify({kind:"hoja-native-request",id,op,args}));}catch(e){clearTimeout(timer);pending.delete(id);reject(e)}});}
 async function initialize(){const identity=await request("identity",{});if(usbOnly&&identity?.usbWaiting===true&&Object.keys(identity).length===1)return null;if(identity?.paired===false)return false;const a=adapter.create(identity,request);onReady(a);return true;}
 function close(){closed=true;web.removeEventListener?.("message",receive);for(const p of pending.values()){clearTimeout(p.timer);p.reject(Error("document closed"));}pending.clear();}
 return {initialize,close};
}
// Only a broker-classified initial USB absence triggers a retry. Generic
// errors, unpaired identity, malformed responses and holds do not retry.
// Never repeat a teacher command or start a second transport owner.
// Dual trial (field 2026-12-20, B2): a registered board started before the
// phone was on USB waits the same way (the broker answers only identity until
// USB activates it). An unregistered dual board shows nothing and is started
// again by the registration event.
// Field 2026-12-20 (U1/U2): on an unregistered dual board the broker has no
// profile, so identity fails; that is not a hold (no "restart" notice) and the
// registration event must start the transport (reset + init), or the 멀티게임
// panel never gets the native transport and class.
function bootstrap(link,usbOnly,{schedule=setTimeout,cancel=clearTimeout,state=()=>{},dual=false,registered=()=>true}={}){
 let busy=false,closed=false,done=false,mounted=false,timer=null;const wait=usbOnly||dual;
 const init=async()=>{
  if(closed||busy||(wait&&done))return;
  if(timer!==null){cancel(timer);timer=null;}
  busy=true;
  try{
   const ready=await link.initialize();
   if(closed)return;
   if(wait){
    if(ready===null){state("waiting");timer=schedule(()=>{timer=null;void init();},1000);}
    else if(dual&&ready===false)state("ready");
    else{done=true;if(ready===true)mounted=true;state(ready===true?"ready":"hold");}
   }
  }catch{if(wait&&!closed){if(dual&&!registered())state("ready");else{done=true;state("hold");}}}
  finally{busy=false;}
 };
 const close=()=>{closed=true;if(timer!==null){cancel(timer);timer=null;}link.close();};
 const reset=()=>{if(closed||mounted)return;if(timer!==null){cancel(timer);timer=null;}done=false;};
 return {init,close,reset};
}
if(typeof module!=="undefined"){module.exports={connect,bootstrap,timeoutFor,ALLOWED};return;}
if(root!==root.top||!root.chrome?.webview||!root.HojaNativeRoomAdapter)return;
const usbOnly=root.__hojaUSBOnlyTrial===true,dual=!usbOnly&&root.__hojaDualTransportTrial===true;
const link=connect(root.chrome.webview,root.HojaNativeRoomAdapter,a=>{root.HojaMultigameTransport=Object.assign({},root.HojaMultigameTransport,{roomWorkspace:a});root.dispatchEvent(new Event("hoja-room-transport-ready"));},usbOnly||dual);
if(!link)return;
let notice=null;
function state(v){
 if(v==="ready"){notice?.remove();notice=null;return;}
 if(!notice){notice=document.createElement("div");notice.setAttribute("role","status");notice.style.cssText="position:fixed;bottom:8px;left:8px;z-index:1000;background:#222;color:white;font:14px sans-serif;padding:6px 10px;border-radius:6px;pointer-events:none";document.body.append(notice);}
 notice.textContent=dual?(v==="waiting"?"휴대폰 연결 대기 중":"휴대폰 연결을 확인하고 호자보드를 다시 시작해 주세요"):(v==="waiting"?"USB 서버폰 연결 대기 중":"USB 연결 확인 필요 · 보드 다시 시작");
}
const startup=bootstrap(link,usbOnly,{state,dual,registered:()=>root.__hojaPhoneRegistered===true});
root.addEventListener("hoja-native-paired",()=>{if(dual){startup.reset();state("ready");}void startup.init();});
root.addEventListener("pagehide",()=>startup.close(),{once:true});startup.init();
})(typeof window==="undefined"?globalThis:window);
