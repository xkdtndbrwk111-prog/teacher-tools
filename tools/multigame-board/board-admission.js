// Candidate bridge: same-origin existing seating API; no network to phone here.
// The host supplies the authenticated game transport; student IDs remain on this board.
(function(root){
'use strict';
const validName=s=>typeof s==='string'&&s.trim().length>0&&s.length<=64&&!/[\p{C}]/u.test(s);
const validId=s=>typeof s==='string'&&s.length>0&&s.length<=256&&!/[\p{C}]/u.test(s);
function linkedRoster(raw,coins){
 const r=coins.rosterOf(raw);if(!r.cls||!r.students.length)return null;
 if(!validId(r.cls)||typeof r.className!=='string'||!r.className.trim()||r.className.length>24||/[\p{C}]/u.test(r.className))throw Error('학급 정보를 확인하세요.');
 const students=r.students.filter(s=>!s.excluded),numbers=new Set(),ids=new Set();
 if(!students.length)return null;
 if(students.length>150)throw Error('명단이 150명을 초과합니다.');
 const rows=students.map(s=>{if(!Number.isInteger(s.number)||s.number<1||s.number>150||numbers.has(s.number)||!validId(s.id)||ids.has(s.id)||!validName(s.name))throw Error('학생 번호·이름·ID가 중복되거나 올바르지 않습니다.');numbers.add(s.number);ids.add(s.id);return Object.freeze({number:s.number,name:s.name.normalize('NFC').trim(),studentId:s.id});}).sort((a,b)=>a.number-b.number);
 return Object.freeze({classId:r.cls,label:r.className.trim(),rows:Object.freeze(rows)});
}
async function readRoster({request=fetch,coins=root.TTCoins}={}){
 if(!coins?.rosterOf)throw Error('기존 학급 명단 모듈을 불러오지 못했습니다.');
 const r=await request('/api/seating',{cache:'no-store'});if(r.status===404)return null;if(!r.ok)throw Error('학급 명단을 읽지 못했습니다.');
 const revision=r.headers.get('X-TT-Seating-Revision');if(!/^[a-f0-9]{64}$/.test(revision||''))throw Error('학급 명단 변경 확인을 지원하지 않는 서버입니다.');
 const roster=linkedRoster(await r.json(),coins);return roster?Object.freeze({...roster,revision}):null;
}
function plan({sessionId,capacity,linked=false,roster,label='우리 반',seats,expected=null,durationMs=90000}){
 if(!/^[a-f0-9]{48}$/.test(sessionId||'')||!Number.isInteger(capacity)||capacity<2||capacity>150)throw Error('시험 서버 상태를 확인하세요.');
 if(linked&&!roster)throw Error('연동 가능한 학생 명단이 없습니다.');
 const n=linked?roster.rows.length:seats;
 if(!Number.isInteger(n)||n<2||n>capacity)throw Error('서버 최대 좌석 '+capacity+'명 이내로 설정하세요.');
 if(!(expected===null||Number.isInteger(expected)&&expected>=2&&expected<=n))throw Error('목표 인원을 확인하세요.');
 if(!Number.isInteger(durationMs)||durationMs<10000||durationMs>300000)throw Error('제한 시간을 확인하세요.');
 const cls={label:linked?roster.label:label.trim(),capacity:n};
 if(!cls.label||cls.label.length>24||/[\p{C}]/u.test(cls.label))throw Error('학급 이름을 확인하세요.');
 if(linked)cls.roster=roster.rows.map(p=>({number:p.number,name:p.name}));
 const payload={sessionId,mode:'individual',classes:[cls],durationMs,expected};
 return {payload,localBinding:linked?{classId:roster.classId,gameClassId:'A',revision:roster.revision,students:roster.rows.map(p=>({...p}))}:null};
}
async function createMatch({transport,options,displayedRoster,request=fetch,coins=root.TTCoins}){
 if(!transport||typeof transport.status!=='function'||typeof transport.setup!=='function')throw Error('메인 서버 연결이 필요합니다.');
 let roster=null;if(options.linked){roster=await readRoster({request,coins});if(!roster||!displayedRoster||roster.revision!==displayedRoster.revision||roster.classId!==displayedRoster.classId||JSON.stringify(roster.rows)!==JSON.stringify(displayedRoster.rows))throw Error('학급 명단이 변경됐습니다. 새로 고침 후 다시 개설하세요.');}
 const s=await transport.status();if(s.phase!=='waiting'||s.startAt!=null||s.roster?.length)throw Error('이미 입장 또는 경기가 시작되었습니다.');
 const p=plan({...options,sessionId:s.sessionId,capacity:s.capacity,roster});
 const created=await transport.setup(p.payload);
 if(!/^[a-f0-9]{48}$/.test(created?.sessionId||'')||created.sessionId===s.sessionId)throw Error('새 경기 개설 결과를 확인하지 못했습니다.');
 return {sessionId:created.sessionId,localBinding:p.localBinding?{...p.localBinding,sessionId:created.sessionId}:null};
}
const api=Object.freeze({linkedRoster,readRoster,plan,createMatch});
if(typeof module!=='undefined'&&module.exports)module.exports=api;
else root.HojaBoardAdmission=api;
})(typeof window!=='undefined'?window:globalThis);
