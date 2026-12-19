/* Only the trusted WebView2 host can install this transport. No browser fallback. */
(function(root){"use strict";
function connect(web,adapter,onReady){
 if(!web||typeof web.postMessage!=="function"||typeof web.addEventListener!=="function"||!adapter)return null;
 let next=0,closed=false;const pending=new Map();
 const receive=e=>{let m=e.data;if(typeof m==="string"){try{m=JSON.parse(m)}catch{return}}if(!m||m.kind!=="hoja-native-reply"||!Number.isSafeInteger(m.id))return;const p=pending.get(m.id);if(!p)return;pending.delete(m.id);clearTimeout(p.timer);if(m.ok===true)p.resolve(m.data);else p.reject(Error("native operation unavailable"));};
 web.addEventListener("message",receive);
 const allowed=new Set(["identity","current","open","open-linked","setup","ready","start","invitation","retry","recover","confirm-result-review"]);
 function request(op,args){if(closed||!allowed.has(op)||pending.size>=2)return Promise.reject(Error("native unavailable"));const id=++next;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{pending.delete(id);reject(Error("native response unconfirmed"));},op==="confirm-result-review"?90000:45000);pending.set(id,{resolve,reject,timer});try{web.postMessage(JSON.stringify({kind:"hoja-native-request",id,op,args}));}catch(e){clearTimeout(timer);pending.delete(id);reject(e)}});}
 async function initialize(){const identity=await request("identity",{});if(identity?.usbWaiting===true&&Object.keys(identity).length===1)return null;if(identity?.paired===false)return false;const a=adapter.create(identity,request);onReady(a);return true;}
 function close(){closed=true;web.removeEventListener?.("message",receive);for(const p of pending.values()){clearTimeout(p.timer);p.reject(Error("document closed"));}pending.clear();}
 return {initialize,close};
}
if(typeof module!=="undefined"){module.exports={connect};return;}
if(root!==root.top||!root.chrome?.webview||!root.HojaNativeRoomAdapter)return;
const link=connect(root.chrome.webview,{create:(identity,request)=>root.HojaDualNativeAdapter.create(identity,request,{enabled:true})},a=>{root.HojaMultigameTransport=Object.assign({},root.HojaMultigameTransport,{roomWorkspace:a});root.dispatchEvent(new Event("hoja-room-transport-ready"));});
if(!link)return;
// Started without USB (phone off, rebooting, debugging not yet on): the broker answers
// only {usbWaiting:true}; ask again every 3 s so the phone's short debugging window
// is caught (field 2026-12-19). The broker alone decides; nothing else is sent.
let busy=false,again=false,wait=null;const init=()=>{if(busy){again=true;return;}if(wait){clearTimeout(wait);wait=null;}busy=true;link.initialize().then(r=>{if(r===null&&!again)wait=setTimeout(init,3000);},()=>{}).finally(()=>{busy=false;if(again){again=false;init();}});};
root.addEventListener("hoja-native-paired",init);root.addEventListener("pagehide",()=>{if(wait)clearTimeout(wait);link.close();},{once:true});init();
})(typeof window==="undefined"?globalThis:window);
