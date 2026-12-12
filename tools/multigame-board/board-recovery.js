// Minimal board-local resume marker, never a second student database or ledger.
(function(root){
'use strict';
const KEY='hoja-multigame-resume-v1',sid=x=>typeof x==='string'&&/^[a-f0-9]{48}$/.test(x),hash=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
function validate(m){
 if(!m||m.version!==1||!sid(m.sessionId)||typeof m.linked!=='boolean'||(m.linked?(!hash(m.revision)):m.revision!==null))throw Error('저장된 경기 연결 정보가 올바르지 않습니다.');
 return {version:1,sessionId:m.sessionId,linked:m.linked,revision:m.revision};
}
function save(storage,creation){
 const b=creation?.localBinding;
 if(b&&b.sessionId!==creation.sessionId)throw Error('경기 명단 연결 정보 오류');
 const m=validate({version:1,sessionId:creation?.sessionId,linked:!!b,revision:b?.revision??null});
 storage.setItem(KEY,JSON.stringify(m));
 if(JSON.stringify(load(storage))!==JSON.stringify(m))throw Error('경기 복원 정보 저장 실패');
 return m;
}
function load(storage){
 const raw=storage.getItem(KEY);if(raw===null)return null;if(typeof raw!=='string'||raw.length>512)throw Error('경기 복원 정보 오류');
 try{return validate(JSON.parse(raw));}catch{throw Error('저장된 경기 연결 정보가 올바르지 않습니다.');}
}
async function restore({storage,transport,readRoster}){
 const m=load(storage);if(!m)return null;
 if(!transport||typeof transport.status!=='function')throw Error('기존 경기 복원: 인증된 서버 연결이 필요합니다.');
 const s=await transport.status();
 if(!sid(s?.sessionId)||!['waiting','playing','finished'].includes(s.phase)||!Array.isArray(s.roster)||!Number.isInteger(s.round))throw Error('기존 경기 복원: 서버 상태를 확인하지 못했습니다.');
 if(s.sessionId!==m.sessionId)return {kind:'different-session',saved:m,canForget:s.phase==='waiting'&&s.admissionOpen===true&&s.startAt==null&&s.roster.length===0};
 let binding=null,warning='';
 if(m.linked){try{
  const r=await readRoster();
  const cls=s.settings?.classes;
  // Only reconstruct from the same exact revision and authoritative linked setup.
  // No fallback to names alone or a newly selected class.
  if(!r||r.revision!==m.revision||s.settings?.mode!=='individual'||!Array.isArray(cls)||cls.length!==1||cls[0].id!=='A'||!Array.isArray(cls[0].roster))throw Error('명단 변경');
  const phone=cls[0].roster.map(p=>({number:p.number,name:p.name})).sort((a,b)=>a.number-b.number);
  const board=r.rows.map(p=>({number:p.number,name:p.name}));
  if(JSON.stringify(phone)!==JSON.stringify(board))throw Error('명단 불일치');
  binding={sessionId:m.sessionId,classId:r.classId,gameClassId:'A',revision:r.revision,students:r.rows.map(p=>({...p}))};
 }catch{warning='개설 당시 명단을 확인할 수 없어 코인 상품 지급을 중지했습니다. 게임 관리는 계속할 수 있습니다.';}}
 return {kind:'restored',creation:{sessionId:m.sessionId,localBinding:binding},status:s,warning};
}
async function forget({storage,transport,expectedSessionId}){
 const r=await restore({storage,transport,readRoster:async()=>null});
 if(r?.kind!=='different-session'||!r.canForget||r.saved.sessionId!==expectedSessionId)throw Error('기존 경기 연결을 삭제할 수 없습니다. 서버 상태를 다시 확인하세요.');
 storage.removeItem(KEY);if(load(storage)!==null)throw Error('기존 경기 연결 정보 삭제 실패');
}
const api=Object.freeze({save,load,restore,forget});
if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaBoardRecovery=api;
})(typeof window!=='undefined'?window:globalThis);
