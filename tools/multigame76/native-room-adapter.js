/* Real broker projection. This module does not create or simulate a native host.
 * Host supplies an authenticated request callback over its private pipe. */
(function(root){"use strict";
const hex=s=>typeof s==="string"&&/^[a-f0-9]{48}$/.test(s);
// Teacher result review (P5 reviewAvailable/resultReviewed). Review is only a record that the
// teacher saw the final; it is not payment approval. Inconsistent flags fail closed so a pending
// review can never silently become "open next game allowed".
const REVIEW_RESULT=/^[a-f0-9]{48}-1$/;
function reviewOf(r,finalVerified){
 if(r.reviewAvailable!==undefined&&typeof r.reviewAvailable!=="boolean"||r.resultReviewed!==undefined&&typeof r.resultReviewed!=="boolean")throw Error("invalid review state");
 const available=r.reviewAvailable===true;
 if(r.resultReviewed===true&&!available)throw Error("invalid review state");
 if(available&&(!finalVerified||r.phase!=="results"||r.available!==true||typeof r.resultId!=="string"||!REVIEW_RESULT.test(r.resultId)||!Number.isInteger(r.seats)||r.seats>22||r.game!=="puzzle-bubble"&&r.game!=="air-hockey"))throw Error("invalid review state");
 const reviewed=available&&r.resultReviewed===true;
 return {reviewAvailable:available,resultReviewed:reviewed,reviewPending:available&&!reviewed};
}
// Exact Go open-linked contract (runLegacy strict keys + decodeRoomRoster). Checked before
// sending so the page never relies on the host or broker to strip fields.
function linkedArgs(game,seats,durationMs,roster,classId,max){
 if(!roster||typeof roster!=="object"||Array.isArray(roster)||Object.keys(roster).length!==2||!Object.hasOwn(roster,"classId")||!Object.hasOwn(roster,"students"))throw Error("명부 형식 오류");
 if(roster.classId!==classId||typeof classId!=="string"||!/^[A-Za-z0-9_-]{1,64}$/.test(classId))throw Error("학급 명부 불일치");
 if(!Number.isInteger(seats)||seats<2||seats>max||!Array.isArray(roster.students)||roster.students.length!==seats)throw Error("참가 인원 확인 필요");
 const seen=new Set(),students=roster.students.map(p=>{if(!p||typeof p!=="object"||Object.keys(p).length!==2||!Number.isInteger(p.number)||p.number<1||p.number>150||seen.has(p.number)||typeof p.name!=="string"||!p.name||p.name!==p.name.trim()||p.name.length>64||/\p{C}/u.test(p.name))throw Error("명부 오류");seen.add(p.number);return {number:p.number,name:p.name};});
 return {game,seats,durationMs,roster:{classId,students}};
}
function minimalProjection(v){
 if(!v||v.kind!=="native-board-minimal-v1"||v.mode!=="supabase"||!hex(v.p5Boot)||typeof v.unresolved!=="boolean"||typeof v.canCommand!=="boolean"||!["idle","reserved","prepared","started","complete","unavailable"].includes(v.phase)||v.unresolved&&v.canCommand||v.phase==="idle"&&v.roomId!==undefined||v.phase!=="idle"&&v.phase!=="unavailable"&&!hex(v.roomId)||v.roomId!==undefined&&!hex(v.roomId)||Object.keys(v).some(k=>!["kind","mode","p5Boot","roomId","phase","unresolved","canCommand","nextAction"].includes(k)))throw Error("invalid minimal state");
 const action=v.nextAction;
 if(v.canCommand!==!!action||action&&(!hex(v.roomId)||!((v.phase==="reserved"&&action==="setup")||(v.phase==="prepared"&&["ready","start"].includes(action)))))throw Error("invalid minimal action");
 return {kind:"native-minimal-display-v1",p5Boot:v.p5Boot,phase:v.phase,unresolved:v.unresolved,room:null,controlReady:false,nextAction:action??null};
}
function create(identity,request,{rosterTools=root.HojaSharedRoster,hockeyProjection=root.HojaHockeyBoardCandidate,readRoster=()=>{if(!root.HojaSharedRoster?.read)throw Error("명부 모듈 없음");return root.HojaSharedRoster.read();}}={}){
 if(!identity||!hex(identity.boardId)||typeof identity.classId!=="string"||!identity.classId||typeof identity.classLabel!=="string"||!identity.classLabel||typeof request!=="function")throw Error("native identity invalid");
 const board=Object.freeze({id:identity.boardId,classId:identity.classId,label:identity.classLabel});
 let boot=null,roomId=null,minimalActive=false,minimalRoom=null,minimalAction=null;
 const own=b=>{if(b!==board)throw Error("board identity mismatch");};
 const dualHockey=root.__hojaReleasePilot===true&&root.__hojaDualTransportTrial===true&&typeof hockeyProjection?.project==="function";
 const isCoop=g=>g==="fish-bread"||g==="dance";
 const validGame=(g,n,d)=>Number.isInteger(n)&&Number.isInteger(d)&&n>=2&&(g==="puzzle-bubble"?n<=150&&d>=10&&d<=300:g==="air-hockey"?dualHockey&&n<=22&&n%2===0&&d===90:g==="infinite-stairs"?n<=30&&d===40:g==="fish-bread"?[2,4].includes(n)&&d===120:g==="dance"&&n===2&&d===63);
 function shared(g,v){const keys=g==="fish-bread"?["earned","served","lost","combo"]:["score","combo","miss"];if(!isCoop(g)||!v||Array.isArray(v)||typeof v!=="object"||Object.keys(v).length!==keys.length||keys.some(k=>!Object.hasOwn(v,k)||!Number.isSafeInteger(v[k])||v[k]<0||v[k]>1000000000))throw Error("invalid shared metrics");return Object.fromEntries(keys.map(k=>[k,v[k]]));}
 // 22 = classroom goal and the largest room P5/broker can still project as reviewable.
 // Same limit in the C# host (open/open-linked) for school default and dual modes.
 const maxTrialSeats=22;
 const supports=c=>!!c&&(!root.__hojaReleasePilot||c.game==="puzzle-bubble"&&c.expected<=maxTrialSeats||dualHockey&&c.game==="air-hockey")&&c.scope==="private"&&c.mode==="individual"&&c.format==="normal"&&c.rounds===1&&validGame(c.game,c.expected,c.durationSec);
 function project(v){
  if(v?.kind==="native-board-minimal-v1")return minimalProjection(v);
  if(!v||v.kind!=="native-board-state-v1"||!hex(v.p5Boot)||!Number.isSafeInteger(v.revision)||v.revision<1||typeof v.controlReady!=="boolean"||typeof v.unresolved!=="boolean")throw Error("invalid native state");
  let room=null;const r=v.room;
  if(r!==null){
   if(!r||!hex(r.roomId)||r.hostBoardId!==board.id||!(["puzzle-bubble","infinite-stairs","fish-bread","dance"].includes(r.game)||dualHockey&&r.game==="air-hockey")||r.scope!=="private"||r.mode!=="individual"||!Array.isArray(r.classes)||r.classes.length!==1)throw Error("room scope invalid");
   const c=r.classes[0];if(c.boardId!==board.id||c.classId!==board.classId||c.classLabel!==board.label)throw Error("class scope invalid");
   // Room cancel (2026-12-21): a not-started room P5 offers to close (canCancel)
   // is shown even when unavailable (host restarted before the start), with
   // only "방 닫기"; it no longer throws (that looped on "상세 경기 정보 확인 중").
   const cancelable=r.canCancel===true&&["reserved","waiting","unavailable"].includes(r.phase);
   if((!r.available||r.phase==="unavailable")&&cancelable){
    if(!validGame(r.game,r.seats,r.durationMs/1000))throw Error("invalid room capacity or duration");
    const room={id:r.roomId,revision:v.revision,hostBoardId:board.id,hostLabel:board.label,game:r.game,scope:r.scope,mode:r.mode,format:"normal",rounds:1,round:1,expected:r.seats,durationSec:r.durationMs/1000,phase:"waiting",nativePhase:r.phase,stale:true,canStart:false,canClose:true,canEnd:false,canRematch:false,canOpenNext:false,reviewAvailable:false,resultReviewed:false,rosterKnown:false,joined:null,connectedCount:null,remainingSec:null,classes:[{id:board.classId,label:board.label,ready:false,players:[]}]};
    return {kind:"room-workspace-state",p5Boot:v.p5Boot,revision:v.revision,controlReady:!v.unresolved,recovery:v.unresolved&&["missing","pending"].includes(v.recovery)?v.recovery:null,room,rooms:[]};
   }
   if(!r.available||r.phase==="unavailable"||r.phase==="result-pending")throw Error("authoritative room unavailable");
   const stairs=r.game==="infinite-stairs",coop=isCoop(r.game);if(!validGame(r.game,r.seats,r.durationMs/1000))throw Error("invalid room capacity or duration");
   const phase={reserved:"waiting",waiting:"waiting",countdown:"waiting",playing:"playing",results:"results"}[r.phase];if(!phase)throw Error("unknown phase");
   if(phase==="results"&&typeof r.resultId!=="string")throw Error("result missing");
   const count=x=>x===null||x===undefined?null:Number.isInteger(x)&&x>=0&&x<=r.seats?x:(()=>{throw Error("invalid count")})();
   const joined=count(r.joined),connectedCount=count(r.connected);if(connectedCount!==null&&(joined===null||connectedCount>joined))throw Error("invalid connected count");
   if(r.game==="air-hockey"){
    if(r.roster!=null&&r.roster.classId!==board.classId)throw Error("hockey roster scope invalid");
    const hockeyModel=hockeyProjection.project(r);
    const review=reviewOf(r,phase==="results"&&hockeyModel.available===true&&hockeyModel.final===true);
    const room={id:r.roomId,revision:v.revision,hostBoardId:board.id,hostLabel:board.label,game:r.game,scope:r.scope,mode:r.mode,format:"normal",rounds:1,round:1,expected:r.seats,durationSec:90,phase,nativePhase:r.phase,canStart:r.available===true&&r.phase==="waiting"&&r.canStart===true&&joined===r.seats&&connectedCount===r.seats&&c.ready===true,canClose:cancelable,canEnd:false,canRematch:false,canOpenNext:phase==="results"&&hockeyModel.available===true&&!review.reviewPending,reviewAvailable:review.reviewAvailable,resultReviewed:review.resultReviewed,rosterKnown:false,joined,connectedCount,remainingSec:null,hockeyModel,classes:[{id:board.classId,label:board.label,ready:c.ready===true,players:[]}],...(phase==="results"?{resultId:r.resultId}:{})};
    return {kind:"room-workspace-state",p5Boot:v.p5Boot,revision:v.revision,controlReady:v.controlReady&&!v.unresolved,recovery:v.unresolved&&["missing","pending"].includes(v.recovery)?v.recovery:null,room,rooms:[]};
   }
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
   if(r.roster!=null){const q=r.roster;if(r.game!=="puzzle-bubble"||q.classId!==board.classId||!Array.isArray(q.students)||q.students.length!==r.seats)throw Error("명부 범위 불일치");const names=new Map();let last=0;for(const p of q.students){if(!Number.isInteger(p.number)||p.number<=last||p.number>150||typeof p.name!=="string"||!p.name.trim()||p.name.length>64||/\p{C}/u.test(p.name))throw Error("명부 오류");last=p.number;names.set(p.number,p.name);}for(const p of players){if(!names.has(p.number))throw Error("학생 번호 불일치");p.name=names.get(p.number);}if(finalFields.winner){const n=r.final?.winnerNumber;if(!names.has(n))throw Error("승자 명부 불일치");finalFields.winner.label=names.get(n);}}
   const review=reviewOf(r,phase==="results"&&r.final!=null&&rosterKnown);
   room={id:r.roomId,revision:v.revision,hostBoardId:board.id,hostLabel:board.label,game:r.game,scope:r.scope,mode:r.mode,format:"normal",rounds:1,round:1,expected:r.seats,durationSec:r.durationMs/1000,phase,nativePhase:r.phase,canStart:r.canStart===true&&phase==="waiting"&&(!coop||joined===r.seats&&connectedCount===r.seats),canClose:cancelable,canEnd:false,canRematch:false,canOpenNext:phase==="results"&&!review.reviewPending,reviewAvailable:review.reviewAvailable,resultReviewed:review.resultReviewed,rosterKnown,joined,connectedCount,remainingSec,...(coop?{sharedMetrics}:{}),classes:[{id:board.classId,label:board.label,ready:c.ready===true,players}],...(phase==="results"?{resultId:r.resultId,...finalFields}:{} )};
  }
  const recovery=v.unresolved&&["missing","pending"].includes(v.recovery)?v.recovery:null;
  return {kind:"room-workspace-state",p5Boot:v.p5Boot,revision:v.revision,controlReady:v.controlReady&&!v.unresolved,recovery,room,rooms:[]};
 }
 let readSerial=0,appliedSerial=0,lastView=null;
 async function current(b){own(b);const serial=++readSerial;const raw=await request("current",{}),v=project(raw);if(serial<appliedSerial)throw Error("old native read");if(v.kind==="native-minimal-display-v1"&&boot&&v.p5Boot!==boot)throw Error("minimal boot mismatch");appliedSerial=serial;minimalActive=v.kind==="native-minimal-display-v1";minimalRoom=minimalActive?raw.roomId??null:null;minimalAction=minimalActive?v.nextAction:null;if(!minimalActive)boot=v.p5Boot;roomId=v.room?.id??null;lastView=minimalActive?null:v;return v;}
 // UI-level ordering only; P5 enforces "review before next open" server-side independently.
 const openBlocked=()=>minimalActive||!!lastView?.room&&lastView.room.canOpenNext!==true;
 const command=(b,id,op)=>{own(b);if(id!==roomId)throw Error("room not current");return request(op,{roomId:id});};
 return Object.freeze({board,async refreshMinimal(b){own(b);if(!minimalActive)throw Error("minimal mode unavailable");return request("minimal-refresh",{});},async actMinimal(b,action){own(b);if(!minimalActive||!minimalRoom||minimalAction!==action)throw Error("minimal action unavailable");minimalAction=null;return request("minimal-action",{roomId:minimalRoom,action});},supports,current,project,async participants(b){own(b);const r=await readRoster();if(r!==null&&(!r||r.classId!==board.classId))throw Error("학급 명부 불일치");return r;},recover(b){own(b);return request("recover",{});},async list(b){own(b);return [];},async open(b,c){own(b);if(!supports(c))throw Error("unsupported config");if(openBlocked())throw Error("결과 확인 후 다음 경기를 개설하세요");const args={game:c.game,seats:c.expected,durationMs:c.durationSec*1000};if(c.game!=="puzzle-bubble"&&c.game!=="air-hockey")return request("open",args);const hockey=c.game==="air-hockey",openArgs=hockey?args:{seats:c.expected,durationMs:c.durationSec*1000},linkedMax=hockey||root.__hojaReleasePilot?maxTrialSeats:150;if(Object.hasOwn(c,"rosterChoice")){if(!rosterTools?.resolveChoice)throw Error("명부 선택 모듈 없음");const chosen=await rosterTools.resolveChoice({choice:c.rosterChoice,classId:board.classId,expected:c.expected,max:maxTrialSeats,even:hockey,readRoster});return chosen?request("open-linked",linkedArgs(args.game,args.seats,args.durationMs,chosen,board.classId,linkedMax)):request("open",openArgs);}const r=await readRoster();if(r===null)return request("open",openArgs);if(!r||r.classId!==board.classId||!Array.isArray(r.students)||r.students.length!==c.expected)throw Error("저장 명부 학급 또는 인원 불일치");const students=r.students.map(({number,name})=>({number,name}));const again=await readRoster();if(!again||JSON.stringify(again)!==JSON.stringify(r))throw Error("명부 변경 · 다시 개설하세요");return request("open-linked",linkedArgs(args.game,args.seats,args.durationMs,{classId:board.classId,students},board.classId,linkedMax));},async confirmResult(b,id,resultId,expectedBoot){own(b);const r=lastView?.room;if(minimalActive||!lastView?.controlReady||!hex(expectedBoot)||boot!==expectedBoot||lastView.p5Boot!==expectedBoot||!r||r.id!==id||roomId!==id||r.resultId!==resultId||r.phase!=="results"||r.reviewAvailable!==true||r.resultReviewed===true||typeof resultId!=="string"||!REVIEW_RESULT.test(resultId))throw Error("review unavailable");lastView={...lastView,controlReady:false};const v=await request("confirm-result-review",{roomId:id,resultId,p5Boot:expectedBoot});if(!v||typeof v!=="object"||Object.keys(v).length!==2||v.reviewed!==true||v.deletionAuthorized!==false)throw Error("review unconfirmed");return v;},setup:(b,id)=>command(b,id,"setup"),ready:(b,id)=>command(b,id,"ready"),start:(b,id)=>command(b,id,"start"),close:(b,id)=>command(b,id,"cancel"),async invitation(b,id){own(b);const expectedBoot=boot;if(!expectedBoot||id!==roomId)throw Error("room not current");const v=await request("invitation",{roomId:id,p5Boot:expectedBoot});if(boot!==expectedBoot||roomId!==id||v?.roomId!==id||v.classId!==board.classId||v.p5Boot!==expectedBoot)throw Error("invitation scope invalid");const u=new URL(v.url);if(u.protocol!=="http:"||u.username||u.password||!/^#entry=[a-f0-9]{48}$/.test(u.hash))throw Error("invalid invitation");return {roomId:id,classId:board.classId,p5Boot:expectedBoot,url:v.url,rejoinOnly:v.rejoinOnly===true};},subscribe(){return ()=>{};}});
}
const api={create,reviewOf,linkedArgs};if(typeof module!=="undefined")module.exports=api;else root.HojaNativeRoomAdapter=api;
})(typeof window==="undefined"?globalThis:window);
