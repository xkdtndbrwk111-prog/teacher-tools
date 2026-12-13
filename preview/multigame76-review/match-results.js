/* Shared match grouping and result projection. Class identity is never replaced by team identity. */
(function(root){
"use strict";
const colors=["#3779ca","#c94b4b","#278965","#a37420"];
function planTeams(players,{seed=1}={}){
 if(!Array.isArray(players)||players.length<2||players.length>149)throw Error("invalid team roster");
 const ids=new Set(),classIds=new Set();
 for(const p of players){if(!p||typeof p.id!=="string"||!p.id||ids.has(p.id)||p.bot||typeof p.classId!=="string"||!p.classId)throw Error("invalid human");ids.add(p.id);classIds.add(p.classId);}
 if(classIds.size!==1)throw Error("in-class team mode requires one class");
 let x=(seed>>>0)||1;const next=()=>{x^=x<<13;x^=x>>>17;x^=x<<5;return (x>>>0)/4294967296;};
 const shuffled=[...players].sort((a,b)=>a.id.localeCompare(b.id));
 for(let i=shuffled.length-1;i>0;i--){const j=Math.floor(next()*(i+1));[shuffled[i],shuffled[j]]=[shuffled[j],shuffled[i]];}
 const teams=[{id:"blue",label:"파랑 팀",color:colors[0],players:[]},{id:"red",label:"빨강 팀",color:colors[1],players:[]}];
 shuffled.forEach((p,i)=>{const t=teams[i%2];t.players.push({...p,teamId:t.id,bot:false});});
 if(players.length%2){let id="bot:red";while(ids.has(id))id+=":bot";teams[1].players.push({id,classId:shuffled[0].classId,teamId:"red",name:"지원 봇",bot:true,number:null});}
 return {mode:"team",teams,players:teams.flatMap(t=>t.players)};
}
function project({mode,rows,groups=[],winner=null,reason="",selfId=null,series=null,round=1}){
 if(!["individual","class","team"].includes(mode)||!Array.isArray(rows))throw Error("invalid results");
 const people=rows.filter(p=>!p.bot);
 const label=p=>p.name||p.number+"번";
 const self=people.find(p=>p.id===selfId)||null;
 const groupKey=p=>mode==="team"?p.teamId:p.classId;
 const groupResults=mode==="individual"?[]:groups.map(g=>{const members=rows.filter(p=>groupKey(p)===g.id);return {...g,members,humans:members.filter(p=>!p.bot).length,bots:members.filter(p=>p.bot).length,alive:members.filter(p=>p.status==="alive").length,aliveHumans:members.filter(p=>!p.bot&&p.status==="alive").length,attacks:members.filter(p=>!p.bot).reduce((n,p)=>n+(p.attacks||0),0),defended:members.filter(p=>!p.bot).reduce((n,p)=>n+(p.defended||0),0)};});
 const winnerId=mode==="individual"?winner?.playerId:mode==="team"?winner?.teamId:winner?.classId;
 const winGroup=groupResults.find(g=>g.id===winnerId);
 const winPerson=people.find(p=>p.id===winnerId);
 const ranks=series?.rows?series.rows.filter(p=>people.some(q=>q.id===p.id)).map(p=>({...people.find(q=>q.id===p.id),...p})):null;
 const outcome=!winnerId?"draw":self&&(mode==="individual"?self.id:groupKey(self))===winnerId?"win":"loss";
 const best=key=>{const max=Math.max(0,...people.map(p=>p[key]||0));return max?people.filter(p=>p[key]===max).map(p=>({name:label(p),value:max})):[];};
 return {mode,round,reason,self,outcome,winnerName:winGroup?.label|| (winPerson?label(winPerson):""),groups:groupResults,people,ranks,series,awards:{attack:best("attacks"),defense:best("defended")},selfRank:ranks?.find(p=>p.id===selfId)?.rank??null};
}
const api={planTeams,project};
if(typeof module!=="undefined"&&module.exports)module.exports=api;else root.HojaMatchResults=api;
})(typeof window!=="undefined"?window:globalThis);
