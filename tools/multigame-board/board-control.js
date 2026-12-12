(function(root){
'use strict';
const hex=x=>typeof x==='string'&&/^[a-f0-9]{48}$/.test(x);
async function status(transport,sessionId){
 if(!transport||typeof transport.status!=='function'||!hex(sessionId))throw Error('경기 서버 연결을 확인하세요.');
 const s=await transport.status();if(s.sessionId!==sessionId||!['waiting','playing','finished'].includes(s.phase)||!Number.isInteger(s.round)||!Array.isArray(s.roster)||!Number.isInteger(s.connected))throw Error('다른 경기 또는 연결 정보입니다.');
 return s;
}
async function invitations(transport,sessionId,gameClassId=null){
 const d=await transport.invitations();if(d.sessionId!==sessionId||!Array.isArray(d.classes)||!d.classes.length||d.classes.some(c=>!hex(c.entryToken)||typeof c.classLabel!=='string'||typeof c.classId!=='string'||!c.classId)||new Set(d.classes.map(c=>c.classId)).size!==d.classes.length)throw Error('입장 링크를 확인하지 못했습니다.');
 // Endpoint comes from the authenticated transport, never from an untrusted student message.
 const base=new URL(transport.studentBase);if(!['http:','https:'].includes(base.protocol)||base.username||base.password||base.search||base.hash||base.pathname!=='/')throw Error('학생 접속 주소를 확인하세요.');
 // No label or first-entry fallback in a multi-class match.
 const own=gameClassId===null?(d.classes.length===1&&d.classes[0].classId==='A'?d.classes[0]:null):d.classes.find(c=>c.classId===gameClassId);
 if(!own)throw Error('우리 반 경기 연결을 확인하세요.');
 return [own].map(c=>{const u=new URL(base);u.hash='entry='+c.entryToken;return {classLabel:c.classLabel,url:u.href};});
}
async function start(transport,sessionId){const s=await status(transport,sessionId);if(s.phase!=='waiting'||s.startAt!=null||!s.admissionOpen||s.roster.length<2)throw Error('학생 2명 이상 입장한 뒤 시작하세요.');return transport.start(sessionId,3000);}
async function release(transport,sessionId,id){const s=await status(transport,sessionId);if(!s.admissionOpen||!s.roster.some(p=>p.id===id))throw Error('입장 해제 가능 상태가 아닙니다.');return transport.release(sessionId,id);}
function projection(s){
 const v=s.scoreboard;if(!v||v.round!==s.round||v.phase!==s.phase||!Array.isArray(v.players)||!(v.remainingMs===null||Number.isFinite(v.remainingMs)&&v.remainingMs>=0&&v.remainingMs<=300000))return null;
 const byId=new Map(),known=new Set(s.roster.map(p=>p.id));
 for(const p of v.players){if(!known.has(p.id)||byId.has(p.id)||!['alive','support','out'].includes(p.status)||!Number.isFinite(p.score)||p.score<0)return null;byId.set(p.id,{status:p.status,score:p.score});}
 if(s.phase!=='waiting'&&(v.remainingMs===null||byId.size!==known.size))return null;
 return {remainingMs:v.remainingMs,players:byId};
}
const api=Object.freeze({status,invitations,start,release,projection});if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaBoardControl=api;
})(typeof window!=='undefined'?window:globalThis);
