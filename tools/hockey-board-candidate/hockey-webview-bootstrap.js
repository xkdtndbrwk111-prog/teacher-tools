/* Candidate only: the trusted native host must install the explicit marker and
 * provide the existing private-pipe bridge. Never enable this in release 76. */
(function(root){'use strict';
if(root!==root.top||root.__hojaHockeyCandidate!==true||!root.chrome?.webview||!root.HojaHockeyNativeCandidate||!root.HojaHockeyBoardCandidate||!root.HojaHockeyWorkspaceCandidate)return;
const host=root.document.getElementById('hojaHockeyCandidate');if(!host)return;
const web=root.chrome.webview,pending=new Map();let serial=0,closed=false,workspace=null;
const receive=e=>{let m=e.data;if(typeof m==='string'){try{m=JSON.parse(m)}catch{return}}if(!m||m.kind!=='hoja-native-reply'||!Number.isSafeInteger(m.id))return;const p=pending.get(m.id);if(!p)return;pending.delete(m.id);clearTimeout(p.timer);if(m.ok===true)p.resolve(m.data);else p.reject(Error('native unavailable'));};web.addEventListener('message',receive);
// confirm-result-review: native teacher dialog (max 30 s) + one host pipe reply (max 42 s) < 90 s.
function request(op,args){if(closed||!['identity','current','open','open-linked','setup','ready','start','invitation','minimal-refresh','minimal-action','confirm-result-review'].includes(op)||pending.size>=2)return Promise.reject(Error('native unavailable'));const id=++serial;return new Promise((resolve,reject)=>{const timer=setTimeout(()=>{pending.delete(id);reject(Error('native response unconfirmed'));},op==='confirm-result-review'?90000:45000);pending.set(id,{resolve,reject,timer});try{web.postMessage(JSON.stringify({kind:'hoja-native-request',id,op,args}));}catch(e){clearTimeout(timer);pending.delete(id);reject(e)}});}
request('identity',{}).then(identity=>{if(closed||identity?.paired===false)return;const adapter=root.HojaHockeyNativeCandidate.create(identity,request,{enabled:true,projection:root.HojaHockeyBoardCandidate,namesForRoom:scope=>root.HojaHockeyRosterNames?.forRoom?.(scope)??null});workspace=root.HojaHockeyWorkspaceCandidate.mount(host,{adapter,projection:root.HojaHockeyBoardCandidate,qrEncoder:root.HojaRoomQR});}).catch(()=>{host.textContent='네이티브 연결을 확인할 수 없습니다.';});
root.addEventListener('pagehide',()=>{closed=true;workspace?.destroy();web.removeEventListener?.('message',receive);for(const p of pending.values()){clearTimeout(p.timer);p.reject(Error('document closed'));}pending.clear();},{once:true});
})(window);
