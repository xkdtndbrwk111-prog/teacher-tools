/* Real broker projection. This module does not create or simulate a native host.
 * Host supplies an authenticated request callback over its private pipe. */
(function(root){"use strict";
const hex=s=>typeof s==="string"&&/^[a-f0-9]{48}$/.test(s);
function create(identity,request){
 if(!identity||!hex(identity.boardId)||typeof identity.classId!=="string"||!identity.classId||typeof identity.classLabel!=="string"||!identity.classLabel||typeof request!=="function")throw Error("native identity invalid");
 const board=Object.freeze({id:identity.boardId,classId:identity.classId,label:identity.classLabel});
 let boot=null,roomId=null;
 const own=b=>{if(b!==board)throw Error("board identity mismatch");};
 const isCoop=g=>g==="fish-bread"||g==="dance";
 const validGame=(g,n,d)=>Number.isInteger(n)&&Number.isInteger(d)&&n>=2&&(g==="puzzle-bubble"?n<=150&&d>=10&&d<=300:g==="infinite-stairs"?n<=30&&d===40:g==="fish-bread"?[2,4].includes(n)&&d===120:g==="dance"&&n===2&&d===63);
 function shared(g,v){const keys=g==="fish-bread"?["earned","served","lost","combo"]:["score","combo","miss"];if(!isCoop(g)||!v||Array.isArray(v)||typeof v!=="object"||Object.keys(v).length!==keys.length||keys.some(k=>!Object.hasOwn(v,k)||!Number.isSafeInteger(v[k])||v[k]<0||v[k]>1000000000))throw Error("invalid shared metrics");return Object.fromEntries(keys.map(k=>[k,v[k]]));}
 const supports=c=>!!c&&(!root.__hojaReleasePilot||c.game==="puzzle-bubble"&&c.expected<=20)&&c.scope==="private"&&c.mode==="individual"&&c.format==="normal"&&c.rounds===1&&validGame(c.game,c.expected,c.durationSec);
 function project(v){
  if(!v||v.kind!=="native-board-state-v1"||!hex(v.p5Boot)||!Number.isSafeInteger(v.revision)||v.revision<1||typeof v.controlReady!=="boolean"||typeof v.unresolved!=="boolean")throw Error("invalid native state");
  let room=null;const r=v.room;
  if(r!==null){
   if(!r||!hex(r.roomId)||r.hostBoardId!==board.id||!["puzzle-bubble","infinite-stairs","fish-bread","dance"].includes(r.game)||r.scope!=="private"||r.mode!=="individual"||!Array.isArray(r.classes)||r.classes.length!==1)throw Error("room scope invalid");
   const c=r.classes[0];if(c.boardId!==board.id||c.classId!==board.classId||c.classLabel!==board.label)throw Error("class scope invalid");
   if(!r.available||r.phase==="unavailable"||r.phase==="result-pending")throw Error("authoritative room unavailable");
   const stairs=r.game==="infinite-stairs",coop=isCoop(r.game);if(!validGame(r.game,r.seats,r.durationMs/1000))throw Error("invalid room capacity or duration");
   const phase={reserved:"waiting",waiting:"waiting",countdown:"waiting",playing:"playing",results:"results"}[r.phase];if(!phase)throw Error("unknown phase");
   if(phase==="results"&&typeof r.resultId!=="string")throw Error("result missing");
   const count=x=>x===null||x===undefined?null:Number.isInteger(x)&&x>=0&&x<=r.seats?x:(()=>{throw Error("invalid count")})();
   const joined=count(r.joined),connectedCount=count(r.connected);if(connectedCount!==null&&(joined===null||connectedCount>joined))throw Error("invalid connected count");
   let players=[],rosterKnown=false,remainingSec=null,sharedMetrics=null;
   if(r.liveStudents!==null&&r.liveStudents!==undefined){
    if(!Array.isArray(r.liveStudents)||joined===null||connectedCount===null||r.liveStudents.length!==joined||!["waiting","countdown","playing"].includes(r.phase))throw Error("invalid student state");
    let last=0,connected=0,total=0;
    players=r.liveStudents.map(p=>{if(!p||!Number.isInteger(p.number)||p.number<=last||p.number>150||!Number.isInteger(p.score)||p.score<0||p.score>1000000000-total||typeof p.connected!=="boolean"||(coop?(p.number>r.seats||p.score!==0||p.status!==(r.phase==="playing"?"cooperating":"waiting")):stairs?(p.number>r.seats||p.score>2000||p.status!==(r.phase==="playing"?"racing":"waiting")||p.status==="waiting"&&p.score!==0):(!["waiting","alive","support","out"].includes(p.status)||r.phase==="playing"&&p.status==="waiting")))throw Error("invalid student row");last=p.number;total+=p.score;if(p.connected)connected++;return {id:"number-"+p.number,number:p.number,status:p.status,score:coop?null:p.score,connected:p.connected};});
    if(connected!==connectedCount)throw Error("student connection mismatch");
    if(r.remainingMs!==null&&r.remainingMs!==undefined){if(!Number.isInteger(r.remainingMs)||r.remainingMs<0||r.remainingMs>r.durationMs)throw Error("invalid remaining time");remainingSec=Math.ceil(r.remainingMs/1000);}
    if(r.phase==="playing"&&remainingSec===null)throw Error("missing remaining time");if(coop&&r.phase==="playing"){if(joined!==r.seats)throw Error("incomplete cooperative roster");sharedMetrics=shared(r.game,r.sharedMetrics);}else if(r.sharedMetrics!=null)throw Error("unexpected live metrics");rosterKnown=true;
   }
   if(!rosterKnown&&r.sharedMetrics!=null)throw Error("metrics without roster");
   let finalFields={};
   if(coop&&r.final!=null){const f=r.final;if(phase!=="results"||f.reason!=="cooperative-complete"||f.winnerNumber!==null||!Array.isArray(f.students)||f.students.length!==r.seats)throw Error("invalid cooperative result");let last=0;players=f.students.map(p=>{if(!p||!Number.isInteger(p.number)||p.number<=last||p.number>r.seats||p.status!=="finished"||p.score!==null||p.rank!=null)throw Error("invalid cooperative row");last=p.number;return {id:"number-"+p.number,number:p.number,status:p.status,score:null};});sharedMetrics=shared(r.game,f.sharedMetrics);rosterKnown=true;finalFields={resultReason:f.reason};}else if(r.final?.sharedMetrics!=null)throw Error("unexpected final metrics");else if(stairs&&r.final!=null){const f=r.final;if(phase!=="results"||f.reason!=="race-complete"||f.winnerNumber!==null||!Array.isArray(f.students)||f.students.length<2||f.students.length>r.seats)throw Error("invalid race outcome");let last=0;players=f.students.map(p=>{if(!p||!Number.isInteger(p.number)||p.number<=last||p.number>r.seats||p.status!=="finished"||!Number.isInteger(p.score)||p.score<0||p.score>2000||!Number.isInteger(p.rank))throw Error("invalid race row");last=p.number;return {id:"number-"+p.number,number:p.number,status:p.status,score:p.score,rank:p.rank};});if(players.some(p=>p.rank!==1+players.filter(q=>q.score>p.score).length))throw Error("invalid race rank");rosterKnown=true;finalFields={resultReason:f.reason,ranks:players.slice().sort((p,q)=>p.rank-q.rank||p.number-q.number)};}else if(r.final!==null&&r.final!==undefined){const f=r.final;if(phase!=="results"||!Array.isArray(f.students)||f.students.length<2||f.students.length>r.seats||!["last-player","all-eliminated","time-limit"].includes(f.reason))throw Error("invalid final result");let last=0;players=f.students.map(p=>{if(!Number.isInteger(p.number)||p.number<=last||p.number>150||!["alive","out"].includes(p.status)||p.score!==null&&(!Number.isInteger(p.score)||p.score<0||p.score>1000000000))throw Error("invalid final row");last=p.number;return {id:"number-"+p.number,number:p.number,status:p.status,score:p.score};});const alive=players.filter(p=>p.status==="alive"),winner=alive.find(p=>p.number===f.winnerNumber);if(f.reason==="last-player"?(!winner||alive.length!==1):f.winnerNumber!==null||f.reason==="all-eliminated"&&alive.length!==0)throw Error("invalid final winner");rosterKnown=true;finalFields={winner:winner?{label:winner.number+"번"}:null,resultReason:f.reason};}
   room={id:r.roomId,revision:v.revision,hostBoardId:board.id,hostLabel:board.label,game:r.game,scope:r.scope,mode:r.mode,format:"normal",rounds:1,round:1,expected:r.seats,durationSec:r.durationMs/1000,phase,nativePhase:r.phase,canStart:r.canStart===true&&phase==="waiting"&&(!coop||joined===r.seats&&connectedCount===r.seats),canClose:false,canEnd:false,canRematch:false,canOpenNext:phase==="results",rosterKnown,joined,connectedCount,remainingSec,...(coop?{sharedMetrics}:{}),classes:[{id:board.classId,label:board.label,ready:c.ready===true,players}],...(phase==="results"?{resultId:r.resultId,...finalFields}:{} )};
  }
  const recovery=v.unresolved&&["missing","pending"].includes(v.recovery)?v.recovery:null;
  return {kind:"room-workspace-state",p5Boot:v.p5Boot,revision:v.revision,controlReady:v.controlReady&&!v.unresolved,recovery,room,rooms:[]};
 }
 let readSerial=0,appliedSerial=0;
 async function current(b){own(b);const serial=++readSerial;const v=project(await request("current",{}));if(serial<appliedSerial)throw Error("old native read");appliedSerial=serial;boot=v.p5Boot;roomId=v.room?.id??null;return v;}
 const command=(b,id,op)=>{own(b);if(id!==roomId)throw Error("room not current");return request(op,{roomId:id});};
 return Object.freeze({board,supports,current,recover(b){own(b);return request("recover",{});},async list(b){own(b);return [];},async open(b,c){own(b);if(!supports(c))throw Error("unsupported config");return request("open",{...(c.game!=="puzzle-bubble"?{game:c.game}:{}),seats:c.expected,durationMs:c.durationSec*1000});},setup:(b,id)=>command(b,id,"setup"),ready:(b,id)=>command(b,id,"ready"),start:(b,id)=>command(b,id,"start"),async invitation(b,id){own(b);const expectedBoot=boot;if(!expectedBoot||id!==roomId)throw Error("room not current");const v=await request("invitation",{roomId:id,p5Boot:expectedBoot});if(boot!==expectedBoot||roomId!==id||v?.roomId!==id||v.classId!==board.classId||v.p5Boot!==expectedBoot)throw Error("invitation scope invalid");const u=new URL(v.url);if(u.protocol!=="http:"||u.username||u.password||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error("invalid invitation");return {roomId:id,classId:board.classId,p5Boot:expectedBoot,url:v.url,rejoinOnly:v.rejoinOnly===true};},subscribe(){return ()=>{};}});
}
const api={create};if(typeof module!=="undefined")module.exports=api;else root.HojaNativeRoomAdapter=api;
})(typeof window==="undefined"?globalThis:window);
