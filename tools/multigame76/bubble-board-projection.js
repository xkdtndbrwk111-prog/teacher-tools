/* Project authenticated game-host status into the common teacher room UI.
 * Caller owns LAN auth, room/session binding, sequencing and actual server capabilities.
 * No transport, synthetic results or ledger mutations here.
 */
(function(root){"use strict";
const fail=()=>{throw Error("경기 데이터 또는 연결 정보가 일치하지 않습니다.");};
const id=x=>typeof x==="string"&&x.length>0&&x.length<=128;
const int=(x,min=0,max=Number.MAX_SAFE_INTEGER)=>Number.isSafeInteger(x)&&x>=min&&x<=max;
const states=new Set(["alive","support","out"]);
const score=x=>int(x)?x:null;
function project({room,status,board,resultRecord=null}={}){
 if(!room||!status||!board||!id(room.id)||!id(board.id)||!id(board.classId)||!id(room.sessionId)||room.sessionId!==status.sessionId||!id(room.hostBoot)||room.hostBoot!==status.hostBoot||!int(room.revision,0)||!id(room.hostBoardId)||!["private","public"].includes(room.scope)||!["individual","team","class"].includes(room.mode)||room.game!=="puzzle-bubble"||room.mode!==status.settings?.mode||!int(status.round,1,100)||!["waiting","playing","finished"].includes(status.phase))fail();
 if(room.scope==="private"?room.mode==="class"||room.hostBoardId!==board.id:room.mode!=="class")fail();
 const map=room.classes;if(!Array.isArray(map)||!Array.isArray(status.settings.classes)||map.length!==status.settings.classes.length||map.length<1||map.length>5||new Set(map.map(c=>c.id)).size!==map.length||new Set(map.map(c=>c.hostClassId)).size!==map.length||!map.some(c=>c.id===board.classId)||map.some(c=>!id(c.id)||!id(c.hostClassId)||!id(c.label)))fail();
 if(room.mode==="class"?map.length<2:map.length!==1)fail();
 const hostClasses=new Map(status.settings.classes.map(c=>[c.id,c]));if(map.some(c=>!hostClasses.has(c.hostClassId)))fail();
 if(!Array.isArray(status.roster)||status.roster.length>150||!Array.isArray(status.scoreboard?.players)||status.scoreboard.players.length>150||status.scoreboard.round!==status.round||status.scoreboard.phase!==status.phase)fail();
 const roster=new Map(),seats=new Set(),classByHost=new Map(map.map(c=>[c.hostClassId,c]));
 for(const p of status.roster){const key=p.classId+":"+p.number;if(!id(p.id)||roster.has(p.id)||!classByHost.has(p.classId)||!int(p.number,1,150)||seats.has(key))fail();roster.set(p.id,p);seats.add(key);}
 const live=new Map();let bot=null;
 for(const p of status.scoreboard.players){if(!id(p.id)||live.has(p.id)||!states.has(p.status)||score(p.score)===null)fail();if(p.bot===true){if(room.mode!=="team"||bot||roster.has(p.id)||p.teamId!=="red")fail();bot=p;}else if(!roster.has(p.id))fail();if(room.mode==="team"&&!["red","blue"].includes(p.teamId))fail();live.set(p.id,p);}
 if(status.phase==="waiting"?live.size!==0:live.size!==roster.size+(bot?1:0))fail();
 if(status.phase!=="waiting"&&room.mode==="team"){const vals=[...live.values()];if(vals.filter(p=>p.teamId==="blue").length!==vals.filter(p=>p.teamId==="red").length||Number(!!bot)!==roster.size%2)fail();}
 const ownName=(p,c)=>c.id===board.classId&&typeof p.name==="string"&&p.name.length<=16?p.name:undefined;
 const classes=map.map(c=>({id:c.id,label:c.label,ready:c.ready===true,players:[...roster.values()].filter(p=>p.classId===c.hostClassId).sort((a,b)=>a.number-b.number).map(p=>{const q=live.get(p.id);return {id:p.id,number:p.number,...(ownName(p,c)?{name:ownName(p,c)}:{}),status:q?.status??"waiting",score:q?score(q.score):null,connected:typeof p.connected==="boolean"?p.connected:null,...(room.mode==="team"&&q?{teamId:q.teamId}: {})};})}));
 if(bot)classes[0].players.push({id:bot.id,number:null,bot:true,teamId:bot.teamId,status:bot.status,score:bot.score,connected:null});
 const out={id:room.id,hostBoardId:room.hostBoardId,hostLabel:room.hostLabel,scope:room.scope,game:room.game,mode:room.mode,format:room.format,rounds:room.rounds,durationSec:room.durationSec,expected:room.expected,phase:status.phase==="finished"?"results":status.phase,round:status.round,revision:room.revision,remainingSec:Number.isFinite(status.scoreboard.remainingMs)&&status.scoreboard.remainingMs>=0?Math.ceil(status.scoreboard.remainingMs/1000):null,canStart:room.canStart===true&&status.phase==="waiting",canClose:room.canClose===true,canEnd:room.canEnd===true,canRematch:room.canRematch===true,classes};
 if(status.phase!=="finished")return out;
 // Prefer the exact durable record; status result is provisional and never a settlement authority.
 if(resultRecord!==null&&(!id(resultRecord.resultId)||resultRecord.sessionId!==room.sessionId||resultRecord.gameId!=="puzzle-bubble"||resultRecord.round!==status.round||typeof resultRecord.digest!=="string"||!/^[a-f0-9]{64}$/.test(resultRecord.digest)))fail();
 const result=resultRecord?.result??status.scoreboard.result;
 if(!result){out.resultPending=true;return out;}
 if(result.round!==status.round||result.mode!==undefined&&result.mode!==room.mode||!Array.isArray(result.rows)||result.rows.length!==roster.size||new Set(result.rows.map(p=>p.id)).size!==roster.size||!Object.prototype.hasOwnProperty.call(result,"winner"))fail();
 const final=new Map();for(const p of result.rows){const seat=roster.get(p.id),q=live.get(p.id);if(!seat||!q||seat.classId!==p.classId||seat.number!==p.number||p.bot===true||!states.has(p.status)||p.status!==q.status||room.mode==="team"&&p.teamId!==q.teamId||p.score!==undefined&&(score(p.score)===null||p.score!==q.score))fail();final.set(p.id,p);}
 if(bot){const bots=result.bots;if(!Array.isArray(bots)||bots.length!==1||bots[0].id!==bot.id||bots[0].bot!==true||bots[0].teamId!==bot.teamId||bots[0].status!==bot.status||bots[0].score!==undefined&&bots[0].score!==bot.score)fail();}else if(result.bots?.length)fail();
 const w=result.winner;if(w===null)out.winner=null;else if(room.mode==="individual"&&w&&id(w.playerId)&&final.has(w.playerId)){const p=classes.flatMap(c=>c.players).find(p=>p.id===w.playerId);if(p.status!=="alive")fail();out.winner={playerId:p.id,label:p.name||p.number+"번"};}
 else if(room.mode==="class"&&w&&classByHost.has(w.classId)){const c=classByHost.get(w.classId);out.winner={classId:c.id,label:c.label};}
 else if(room.mode==="team"&&w&&["red","blue"].includes(w.teamId))out.winner={teamId:w.teamId,label:w.teamId==="red"?"빨강 팀":"파랑 팀"};else fail();
 // Show final score only if persisted on the result itself; older records have no final score.
 for(const c of classes)for(const p of c.players){const f=p.bot?result.bots[0]:final.get(p.id);p.score=score(f.score);p.attacks=int(f.attacks)?f.attacks:null;p.defended=int(f.defended)?f.defended:null;}
 out.resultReason=typeof result.reason==="string"?result.reason:"";out.resultPending=!resultRecord;out.resultId=resultRecord?.resultId??null;
 return out;
}
const api=Object.freeze({project});if(typeof module!=="undefined"&&module.exports)module.exports=api;else root.HojaBubbleBoardProjection=api;
})(typeof window!=="undefined"?window:globalThis);
