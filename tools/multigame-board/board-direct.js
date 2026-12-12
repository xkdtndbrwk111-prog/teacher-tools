// Candidate native same-origin bridge. No bearer in JS or localStorage.
(function(root){
'use strict';
function validBase(value,field){
 if(typeof value!=='string')return false;
 const m=/^http:\/\/(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3}):(\d{1,5})\/$/.exec(value);
 if(!m||m[0]!==value)return false;const n=m.slice(1).map(Number);
 if(n.some((x,i)=>String(x)!==m[i+1]||x>(i===4?65535:255))||n[4]<1024)return false;
 if(field===true)return n[0]===10||n[0]===172&&n[1]>=16&&n[1]<=31||n[0]===192&&n[1]===168;
 return n[0]===127&&n[1]===0&&n[2]===0&&n[3]===1;
}
function create(request=fetch){
 let studentBase=null;
 async function post(action,data={}){
  const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),5000);
  // The P6 controller uses a nonblocking lock during periodic reconciliation.
  // Retry explicit 503 responses only for read-only operations, within one deadline.
  // Never replay setup/start/release, an ambiguous timeout, or an auth failure.
  const readOnly=['status','invitations','results'].includes(action);
  try{
   for(let i=0;;i++){
    const r=await request('/api/multigame/'+action,{method:'POST',credentials:'same-origin',cache:'no-store',headers:{'Content-Type':'application/json'},body:JSON.stringify(data),signal:controller.signal});
    const v=await r.json();
    if(r.ok)return v;
    if(readOnly&&r.status===503&&i<3&&!controller.signal.aborted){await new Promise(resolve=>setTimeout(resolve,[120,240,480][i]));if(controller.signal.aborted)throw Error('게임 서버 연결 시간 초과');continue;}
    throw Error(v.error||'게임 서버 연결 실패');
   }
  }finally{clearTimeout(timer);}
 }
 return Object.freeze({
  get studentBase(){return studentBase;},
  async status(){const s=await post('status');if(!validBase(s.studentBase,s.fieldLan))throw Error('시험 서버 주소를 확인하세요.');studentBase=s.studentBase;return s;},
  setup:d=>post('setup',d),invitations:()=>post('invitations'),start:(sessionId,delayMs)=>post('start',{sessionId,delayMs}),release:(sessionId,id)=>post('release',{sessionId,id}),results:()=>post('results')
 });
}
if(typeof module!=='undefined'&&module.exports)module.exports={create};else if(!root.HojaMultigameTransport)root.HojaMultigameTransport=create();
})(typeof window!=='undefined'?window:globalThis);
