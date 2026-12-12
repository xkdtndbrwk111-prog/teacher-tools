// Candidate native same-origin bridge. No bearer in JS or localStorage.
(function(root){
'use strict';
function create(request=fetch){
 let studentBase=null;
 async function post(action,data={}){
  const controller=new AbortController(),timer=setTimeout(()=>controller.abort(),5000);
  try{const r=await request('/api/multigame/'+action,{method:'POST',credentials:'same-origin',cache:'no-store',headers:{'Content-Type':'application/json'},body:JSON.stringify(data),signal:controller.signal});const v=await r.json();if(!r.ok)throw Error(v.error||'게임 서버 연결 실패');return v;}finally{clearTimeout(timer);}
 }
 return Object.freeze({
  get studentBase(){return studentBase;},
  async status(){const s=await post('status');if(!/^http:\/\/127\.0\.0\.1:[0-9]{1,5}\/$/.test(s.studentBase||''))throw Error('시험 서버 주소를 확인하세요.');studentBase=s.studentBase;return s;},
  setup:d=>post('setup',d),invitations:()=>post('invitations'),start:(sessionId,delayMs)=>post('start',{sessionId,delayMs}),release:(sessionId,id)=>post('release',{sessionId,id}),results:()=>post('results')
 });
}
if(typeof module!=='undefined'&&module.exports)module.exports={create};else if(!root.HojaMultigameTransport)root.HojaMultigameTransport=create();
})(typeof window!=='undefined'?window:globalThis);
