// Teacher-only optional prizes: reuse native append-only ledger and existing teacher PIN.
(function(root){
'use strict';
const sid=x=>typeof x==='string'&&/^[a-f0-9]{48}$/.test(x),hash=x=>typeof x==='string'&&/^[a-f0-9]{64}$/.test(x);
const amountOK=x=>Number.isSafeInteger(x)&&x>=0&&x<=5;
function completed(record,sessionId){
 const r=record?.result;
 if(!sid(sessionId)||record?.sessionId!==sessionId||record.schema!==1||record.gameId!=='puzzle-bubble'||!hash(record.digest)||!hash(record.rulesBuild)||!Number.isInteger(record.round)||record.round<1||record.round>100||record.resultId!==sessionId+'-'+record.round||r?.round!==record.round||!['last-player','last-class','all-eliminated','time-limit'].includes(r.reason)||!Array.isArray(r.rows)||r.rows.length<2||r.rows.length>150)throw Error('확정 경기 결과를 확인할 수 없습니다.');
 const ids=new Set(),slots=new Set();for(const p of r.rows){const key=p?.classId+':'+p?.number;if(!sid(p?.id)||ids.has(p.id)||typeof p.classId!=='string'||!p.classId||!Number.isInteger(p.number)||p.number<1||p.number>150||slots.has(key)||!['alive','support','out'].includes(p.status))throw Error('경기 결과 학생 정보가 올바르지 않습니다.');ids.add(p.id);slots.add(key);}
 return record;
}
function mapped(record,binding){
 if(!binding||binding.sessionId!==record.sessionId||!hash(binding.revision)||!Array.isArray(binding.students)||!binding.students.length)throw Error('연동 명단이 없는 경기는 코인 상품을 지급하지 않습니다.');
 const students=new Map(),ids=new Set();for(const p of binding.students){if(!Number.isInteger(p.number)||students.has(p.number)||typeof p.studentId!=='string'||!p.studentId||ids.has(p.studentId))throw Error('학급 명단 매핑 오류');students.set(p.number,p);ids.add(p.studentId);}
 const out=new Map();for(const p of record.result.rows){if(p.classId!==binding.gameClassId)throw Error('다른 학급 경기 결과입니다.');const student=students.get(p.number);if(!student)throw Error('경기 참가자를 학급 명단과 연결할 수 없습니다.');out.set(p.id,student);}
 return out;
}
function selection(record,binding,awards){
 const bySeat=mapped(record,binding),seen=new Set(),out=[];
 if(!Array.isArray(awards)||awards.length>150)throw Error('상품 지급 대상 오류');
 for(const a of awards){if(!a||!bySeat.has(a.seatId)||seen.has(a.seatId)||!amountOK(a.amount))throw Error('상품 지급 대상 또는 금액 오류');seen.add(a.seatId);if(a.amount)out.push({id:bySeat.get(a.seatId).studentId,amount:a.amount});}
 if(!out.length)throw Error('지급할 상품을 선택하세요.');
 return out.sort((a,b)=>a.id<b.id?-1:a.id>b.id?1:0);
}
function findReceipt(events,binding,record,requested){
 const old=events.filter(e=>e.type==='multigame-prize-settle'&&e.cls===binding.classId&&e.sessionId===binding.sessionId);
 if(!old.length)return null;
 if(old.length!==1||old[0].resultId!==record.resultId||old[0].digest!==record.digest||JSON.stringify(old[0].requested)!==JSON.stringify(requested))throw Error('이 경기의 상품 지급이 이미 확정되었습니다. 중복 지급할 수 없습니다.');
 return old[0];
}
function prepare(snap,binding,record,awards,coins,at){
 completed(record,binding?.sessionId);const requested=selection(record,binding,awards);
 if(snap.roster?.cls!==binding.classId)throw Error('현재 학급이 경기 개설 당시 학급과 다릅니다.');
 const old=findReceipt(snap.events,binding,record,requested);if(old)return {already:true,events:[],receipt:old};
 if(snap.seatRevision!==binding.revision)throw Error('개설 당시 명단이 변경되어 상품 지급을 중지했습니다.');
 const st=coins.stateOf(snap.events,binding.classId);if(!st.settings.enabled)throw Error('코인 시스템이 꺼져 있습니다. 게임은 무료로 진행할 수 있습니다.');
 const events=[],results=[];
 for(const a of requested){const original=binding.students.find(p=>p.studentId===a.id),student=snap.roster.students.find(p=>p.id===a.id&&!p.excluded&&p.number===original.number&&typeof p.name==='string'&&p.name.normalize('NFC').trim()===original.name);if(!student)throw Error('학생 명단이 변경되어 상품 지급을 중지했습니다.');
  const g=coins.grant(st,{cls:binding.classId,students:[student],amount:a.amount,source:'dashboard',at});events.push(...g.events.map(e=>({...e,game:'퍼즐버블 멀티게임 상품',sessionId:binding.sessionId,resultId:record.resultId,digest:record.digest})));results.push(...g.results);
 }
 const receipt={at,cls:binding.classId,type:'multigame-prize-settle',sessionId:binding.sessionId,resultId:record.resultId,digest:record.digest,requested,results:results.map(({id,given,balance,capped})=>({id,given,balance,capped}))};
 return {already:false,events:[...events,receipt],receipt};
}
async function latest({transport,sessionId}){
 if(!transport||typeof transport.status!=='function'||typeof transport.results!=='function')throw Error('인증된 경기 결과 연결이 필요합니다.');
 const s=await transport.status();if(s.sessionId!==sessionId||s.phase!=='finished'||s.startAt!=null)throw Error('현재 경기가 종료된 뒤 결과를 확인하세요.');
 const response=await transport.results();if(!Array.isArray(response?.results))throw Error('서버 결과 조회 실패');
 const candidates=response.results.filter(r=>r.sessionId===sessionId&&r.round===s.round);
 if(candidates.length!==1)throw Error('완료 저장 결과가 아직 없습니다.');
 return completed(candidates[0],sessionId);
}
async function settle({transport,binding,selectedRecord,awards,coins=root.TTCoins,authorize,stillValid=()=>true,now=()=>new Date()}){
 if(!binding)throw Error('명단 연동이 없는 경기입니다.');
 const selected=completed(selectedRecord,binding.sessionId),requested=selection(selected,binding,awards);
 if(typeof authorize!=='function')throw Error('교사 인증이 필요합니다.');
 const valid=await authorize();if(typeof valid!=='function'||!valid()||!stillValid())throw Error('교사 인증이 취소되었습니다.');
 const record=await latest({transport,sessionId:binding.sessionId});if(record.resultId!==selected.resultId||record.digest!==selected.digest||JSON.stringify(record.result)!==JSON.stringify(selected.result))throw Error('경기 결과가 변경되었습니다. 다시 확인하세요.');
 const snap=await coins.snapshot(true);if(!valid()||!stillValid())throw Error('교사 인증이 취소되었습니다.');
 const p=prepare(snap,binding,record,awards,coins,now().toISOString());if(p.already)return p;
 try{await coins.commit(snap,p.events);return p;}catch(error){
  // Lost response or revision conflict: read the durable receipt, never blindly retry.
  let check;try{check=await coins.snapshot(true);}catch{throw Error('지급 결과 확인 실패. 다시 조회 후 확인하세요.');}
  if(check.roster?.cls!==binding.classId)throw Error('학급이 변경되었습니다. 원장을 확인하세요.');
  const old=findReceipt(check.events,binding,record,requested);if(old)return {already:true,events:[],receipt:old};
  throw error;
 }
}
const api=Object.freeze({completed,mapped,prepare,latest,settle});
if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaBoardPrize=api;
})(typeof window!=='undefined'?window:globalThis);
