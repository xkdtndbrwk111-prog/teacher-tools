(function(root){'use strict';
const int=(n,max)=>Number.isSafeInteger(n)&&n>=0&&n<=max;
function project(v,round,names,now=Date.now()){
 if(!v||!round||v.classId!==round.classId||v.roundId!==round.roundId||!Array.isArray(v.roster)||v.roster.length>30||!Number.isFinite(v.receivedAt)||now-v.receivedAt>3000||v.receivedAt>now+1000)return null;
 const seen=new Set(),rows=[];
 for(const p of v.roster){if(!int(p.slot,30)||p.slot<1||seen.has(p.slot)||!int(p.score,Number.MAX_SAFE_INTEGER)||!int(p.answered,10000)||!int(p.correct,p.answered)||typeof p.online!=='boolean'||typeof p.done!=='boolean'||typeof p.playing!=='boolean')return null;seen.add(p.slot);rows.push({number:p.slot,name:names?.get(p.slot)||'',score:p.score,answered:p.answered,correct:p.correct,complete:p.done,online:p.online,playing:p.playing});}
 rows.sort((a,b)=>b.score-a.score||a.number-b.number);let rank=0;for(let i=0;i<rows.length;i++){if(!i||rows[i].score!==rows[i-1].score)rank=i+1;rows[i].rank=rank;}return rows;
}
const api={project};if(typeof module!=='undefined'&&module.exports){module.exports=api;return;}
let cached=null,pending=false,bound='',names=new Map();
async function refresh(){
 const round=root.HOJA_CLASSROOM_PANEL?.state?.round,t=root.HojaMultigameTransport;
 const key=round?round.classId+':'+round.roundId:'';
 if(key!==bound){bound=key;cached=null;names=new Map();}
 if(!key||!t||typeof t.hoja15Display!=='function'||pending)return;
 pending=true;
 try{
 const roster=await root.HojaSharedRoster.read();if(roster?.classId===round.boardCls)names=new Map(roster.students.filter(p=>round.boardStudents?.[p.number]===p.studentId).map(p=>[p.number,p.name]));
 const v=await t.hoja15Display({classId:round.classId,roundId:round.roundId});if(bound===key)cached={...v,receivedAt:Date.now()};
 }catch{if(bound===key)cached=null;}finally{pending=false;}
}
root.Hoja15LiveProjection=Object.freeze({read(round){return project(cached,round,names);}});
setInterval(()=>{if(!root.document.getElementById('hojaDisplayOverlay')?.hidden)void refresh();},1000);
})(typeof window!=='undefined'?window:globalThis);
