/* Isolated opt-in client of the existing authenticated native request callback.
 * The native broker must separately validate and forward hockey fields. */
(function(root){'use strict';
const hex=x=>typeof x==='string'&&/^[a-f0-9]{48}$/.test(x);
const validConfig=c=>!!c&&c.game==='air-hockey'&&c.scope==='private'&&c.mode==='individual'&&c.format==='normal'&&c.rounds===1&&c.durationSec===90&&Number.isInteger(c.expected)&&c.expected>=2&&c.expected<=20&&c.expected%2===0;
function create(identity,request,{enabled=false,projection,namesForRoom=()=>null}={}){
 if(!enabled)throw Error('hockey candidate disabled');if(!identity||!hex(identity.boardId)||typeof identity.classId!=='string'||!identity.classId||typeof identity.classLabel!=='string'||!identity.classLabel||typeof request!=='function'||!projection?.project||typeof namesForRoom!=='function')throw Error('invalid native identity');
 const board=Object.freeze({id:identity.boardId,classId:identity.classId,label:identity.classLabel});let boot=null,roomId=null,revision=0,serial=0,applied=0,currentRoom=null;const retired=new Set();
 function own(b){if(b!==board)throw Error('board identity mismatch');}
 async function current(b){own(b);const n=++serial,v=await request('current',{});if(n<applied)throw Error('old read');if(!v||v.kind!=='native-board-state-v1'||!hex(v.p5Boot)||!Number.isSafeInteger(v.revision)||v.revision<1||typeof v.controlReady!=='boolean'||typeof v.unresolved!=='boolean')throw Error('invalid native state');
  if(retired.has(v.p5Boot))throw Error('retired boot');if(v.p5Boot===boot&&v.revision<revision)throw Error('old revision');const r=v.room;
  if(r!==null){if(!r||!hex(r.roomId)||r.hostBoardId!==board.id||!Array.isArray(r.classes)||r.classes.length!==1||r.classes[0].boardId!==board.id||r.classes[0].classId!==board.classId||r.classes[0].classLabel!==board.label||!['reserved','waiting','countdown','playing','result-pending','results','unavailable'].includes(r.phase))throw Error('room scope invalid');
   // Names must come from a caller that has verified the local roster belongs to this room.
   const names=namesForRoom({roomId:r.roomId,boardId:board.id,classId:board.classId});const model=projection.project(r,names&&typeof names==='object'?names:{});const joined=r.joined,connected=r.connected;if(joined!=null&&(!Number.isInteger(joined)||joined<0||joined>r.seats)||connected!=null&&(!Number.isInteger(connected)||joined==null||connected<0||connected>joined))throw Error('invalid counts');
   currentRoom={id:r.roomId,phase:r.phase,seats:r.seats,joined:joined??null,connected:connected??null,board:model,canStart:r.available===true&&v.controlReady&&!v.unresolved&&r.phase==='waiting'&&r.canStart===true&&joined===r.seats&&connected===r.seats&&r.classes[0].ready===true};
  }else currentRoom=null;
  if(boot&&boot!==v.p5Boot){if(retired.size>=64)throw Error('too many boots');retired.add(boot);}applied=n;boot=v.p5Boot;revision=v.revision;roomId=currentRoom?.id??null;return {kind:'hockey-candidate-state',p5Boot:boot,revision,controlReady:v.controlReady&&!v.unresolved,room:currentRoom};
 }
 function command(b,id,op){own(b);if(id!==roomId)throw Error('room not current');if(op==='start'&&!currentRoom?.canStart)throw Error('students not ready');return request(op,{roomId:id});}
 return Object.freeze({board,supports:validConfig,current,open(b,c){own(b);if(!validConfig(c))throw Error('unsupported config');return request('open',{game:'air-hockey',seats:c.expected,durationMs:90000});},setup:(b,id)=>command(b,id,'setup'),ready:(b,id)=>command(b,id,'ready'),start:(b,id)=>command(b,id,'start'),async invitation(b,id){own(b);const expectedBoot=boot;if(!expectedBoot||id!==roomId)throw Error('room not current');const v=await request('invitation',{roomId:id,p5Boot:expectedBoot});if(boot!==expectedBoot||roomId!==id||v?.roomId!==id||v.classId!==board.classId||v.p5Boot!==expectedBoot)throw Error('invitation scope invalid');const u=new URL(v.url);if(u.protocol!=='http:'||u.username||u.password||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error('invalid invitation');return {url:v.url,roomId:id,classId:board.classId,p5Boot:boot,rejoinOnly:v.rejoinOnly===true};}});
}
const api={create,validConfig};if(typeof module!=='undefined'&&module.exports)module.exports=api;else root.HojaHockeyNativeCandidate=api;
})(typeof window==='undefined'?globalThis:window);
