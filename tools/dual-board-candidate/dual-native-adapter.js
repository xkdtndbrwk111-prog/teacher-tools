/* Candidate: one authenticated native broker, one class identity, one current room.
 * Existing game-specific projection validators stay authoritative. No fallback transport. */
(function(root){'use strict';
const hex=x=>typeof x==='string'&&/^[a-f0-9]{48}$/.test(x);
const games=['puzzle-bubble','air-hockey'];
function supports(c){return !!c&&games.includes(c.game)&&c.scope==='private'&&c.mode==='individual'&&c.format==='normal'&&c.rounds===1&&Number.isInteger(c.expected)&&c.expected>=2&&c.expected<=22&&Number.isInteger(c.durationSec)&&(c.game==='air-hockey'?c.expected%2===0&&c.durationSec===90:c.durationSec>=10&&c.durationSec<=300);}
function create(identity,request,{enabled=false,bubble=root.HojaNativeRoomAdapter,hockey=root.HojaHockeyBoardCandidate,rosterTools=root.HojaSharedRoster,readRoster=()=>rosterTools.read()}={}){
 if(!enabled||!identity||!hex(identity.boardId)||typeof identity.classId!=='string'||!identity.classId||typeof identity.classLabel!=='string'||!identity.classLabel||typeof request!=='function'||!bubble?.create||!hockey?.project||!rosterTools?.resolveChoice)throw Error('common native adapter unavailable');
 const board=Object.freeze({id:identity.boardId,classId:identity.classId,label:identity.classLabel});
 const projection=bubble.create(identity,()=>{throw Error('projection only')});
 let last=null,busy=false;const retired=new Set();
 function own(b){if(b!==board)throw Error('board scope');}
 function clear(){last=null;}
 let boot=null,revision=0;
 async function exclusive(fn){if(busy)throw Error('native busy');busy=true;try{return await fn()}catch(e){clear();throw e}finally{busy=false}}
 function project(v){
  if(!v||v.kind!=='native-board-state-v1'||!hex(v.p5Boot)||!Number.isSafeInteger(v.revision)||v.revision<1||typeof v.controlReady!=='boolean'||typeof v.unresolved!=='boolean'||(v.admissionOpen!==undefined&&typeof v.admissionOpen!=='boolean')||retired.has(v.p5Boot)||v.p5Boot===boot&&v.revision<=revision)throw Error('stale or invalid native state');
  const r=v.room,ready=v.controlReady&&!v.unresolved,admissionOpen=v.admissionOpen!==false;
  let room=null;
  if(r!==null){
   if(!r||!hex(r.roomId)||!games.includes(r.game)||r.hostBoardId!==board.id||r.scope!=='private'||r.mode!=='individual'||r.classes?.length!==1||r.classes[0].boardId!==board.id||r.classes[0].classId!==board.classId||r.classes[0].classLabel!==board.label||!supports({game:r.game,scope:r.scope,mode:r.mode,format:'normal',rounds:1,expected:r.seats,durationSec:r.durationMs/1000})||!['reserved','waiting','countdown','playing','result-pending','results','unavailable'].includes(r.phase)||typeof r.available!=='boolean')throw Error('invalid room scope');
   const c=r.classes[0];const count=n=>n==null?null:Number.isInteger(n)&&n>=0&&n<=r.seats?n:(()=>{throw Error('invalid count')})();const joined=count(r.joined),connected=count(r.connected);
   if(connected!==null&&(joined===null||connected>joined))throw Error('invalid counts');
   if(r.roster!=null&&r.roster.classId!==board.classId)throw Error('roster scope');
   let model=null;
   if(r.available&&!['result-pending','unavailable'].includes(r.phase)){
    if(r.game==='air-hockey')model=hockey.project(r,{});
    else model=projection.project(v).room;
   }
   const finalVerified=r.phase==='results'&&r.available&&typeof r.resultId==='string'&&r.resultId.length>0&&(r.game==='air-hockey'?model?.available===true&&model.final===true:model?.rosterKnown===true&&!!r.final);
   const reviewAvailable=r.reviewAvailable===true&&finalVerified&&/^[a-f0-9]{48}-1$/.test(r.resultId);if(r.resultReviewed===true&&!reviewAvailable)throw Error("invalid review state");
   room={id:r.roomId,resultId:r.resultId||null,reviewAvailable,resultReviewed:reviewAvailable&&r.resultReviewed===true,game:r.game,phase:r.phase,seats:r.seats,durationSec:r.durationMs/1000,available:r.available,joined,connected,model,finalVerified,canStart:admissionOpen&&ready&&r.available&&r.phase==='waiting'&&r.canStart===true&&c.ready===true&&(r.game!=='air-hockey'||joined===r.seats&&connected===r.seats)};
  }
  if(boot&&boot!==v.p5Boot){if(retired.size>=64)throw Error('too many retired boots');retired.add(boot);}
  boot=v.p5Boot;revision=v.revision;
  return {p5Boot:boot,revision,controlReady:ready,admissionOpen,unresolved:v.unresolved,recovery:v.unresolved&&['pending','missing'].includes(v.recovery)?v.recovery:null,room,canOpen:admissionOpen&&ready&&(!room||room.finalVerified&&(!room.reviewAvailable||room.resultReviewed))};
 }
 async function current(b){own(b);return exclusive(async()=>last=project(await request('current',{})))}
 async function participants(b){own(b);const r=await readRoster();if(r!==null&&r.classId!==board.classId)throw Error('학급 명부 불일치');return r}
 async function open(b,c){own(b);return exclusive(async()=>{if(!last?.canOpen||!supports(c)||!Object.hasOwn(c,'rosterChoice'))throw Error('unsupported or unconfirmed open');
 const roster=await rosterTools.resolveChoice({choice:c.rosterChoice,classId:board.classId,expected:c.expected,max:22,even:c.game==='air-hockey',readRoster});
 const args={game:c.game,seats:c.expected,durationMs:c.durationSec*1000};clear();return roster?request('open-linked',{...args,roster}):request('open',args)})}
 function command(b,id,op){own(b);return exclusive(async()=>{const r=last?.room;if(!last?.controlReady||!last.admissionOpen||!r||r.id!==id||!r.available||op==='setup'&&r.phase!=='reserved'||op==='ready'&&r.phase!=='waiting'||op==='start'&&!r.canStart)throw Error('room not ready');clear();return request(op,{roomId:id})})}
 async function invitation(b,id){own(b);return exclusive(async()=>{const r=last?.room,expectedBoot=last?.p5Boot;if(!last?.controlReady||!r?.available||r.id!==id||!['waiting','countdown','playing'].includes(r.phase))throw Error('invitation unavailable');
 const v=await request('invitation',{roomId:id,p5Boot:expectedBoot});
 if(v?.roomId!==id||v.classId!==board.classId||v.p5Boot!==expectedBoot)throw Error('invitation scope');
 const u=new URL(v.url);if(u.protocol!=='http:'||u.username||u.password||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error('invitation URL');
 return {url:v.url,rejoinOnly:v.rejoinOnly===true,roomId:id,p5Boot:expectedBoot}})}
 function recover(b){own(b);return exclusive(async()=>{if(!last?.recovery)throw Error('no recoverable intent');clear();return request('recover',{})})}
 function confirmResult(b,id,resultId,expectedBoot){own(b);return exclusive(async()=>{const r=last?.room;if(!last?.controlReady||last.p5Boot!==expectedBoot||!r?.reviewAvailable||r.resultReviewed||r.id!==id||r.resultId!==resultId)throw Error("review unavailable");clear();const v=await request("confirm-result-review",{roomId:id,resultId,p5Boot:expectedBoot});if(v?.reviewed!==true||v.deletionAuthorized!==false)throw Error("review unconfirmed");return v;})}
 return Object.freeze({board,supports,current,participants,open,confirmResult,setup:(b,id)=>command(b,id,'setup'),ready:(b,id)=>command(b,id,'ready'),start:(b,id)=>command(b,id,'start'),invitation,recover});
}
const api={create,supports};if(typeof module!=='undefined')module.exports=api;else root.HojaDualNativeAdapter=api;
})(typeof window==='undefined'?globalThis:window);
