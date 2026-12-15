'use strict';
// Pure board-side candidate. The canonical lesson function is injected from the
// pinned dashboard source by tests, not copied or evaluated in production.
function project({scope,epoch,sequence,now,validUntil,rosterRevision,clock,week,times,weekConfirmed,timesConfirmed,weekDate,routineLocked,coinEnabled,enabled,quotes,warningLeadMs},lessonPlan){
 const base={scope,epoch,sequence,issuedAt:now,validUntil,rosterRevision,available:false,reason:'POLICY_UNKNOWN',quotes:[],warningAt:null,stopAt:null};
 if(typeof lessonPlan!=='function'||!Number.isSafeInteger(now)||!Number.isSafeInteger(validUntil)||validUntil<=now||
 !weekConfirmed||!timesConfirmed||!clock||clock.date!==weekDate||typeof routineLocked!=='boolean')return base;
 // A classroom clock is authoritative; don't combine a cached date with today's clock.
 const d=new Date(now+9*3600000);
 if(d.toISOString().slice(0,10)!==clock.date||d.getUTCDay()!==clock.day)return base;
 if(routineLocked)return {...base,reason:'ROUTINE_LOCKED'};
 if(enabled!==true)return {...base,reason:'GAME_DISABLED'};
 if(coinEnabled!==true)return {...base,reason:'COINS_DISABLED'};
 if(!Array.isArray(quotes)||!quotes.length||!Number.isSafeInteger(warningLeadMs)||warningLeadMs<30000)return base;
 const plan=lessonPlan(clock,week,times,now);
 // Unknown schedule, empty day or after last lesson does not imply unlimited play.
 if(!plan)return base;
 if(plan.locked)return {...base,reason:'LESSON_LOCKED'};
 const warningAt=plan.start-warningLeadMs,stopAt=warningAt+30000;
 if(now>=warningAt)return {...base,reason:'LESSON_LOCKED'};
 const seen=new Set();
 for(const q of quotes){
  if(!q||typeof q.gameId!=='string'||!/^[A-Za-z0-9_-]{1,96}$/.test(q.gameId)||!['solo','friends'].includes(q.mode)||!Number.isSafeInteger(q.coins)||q.coins<0||seen.has(q.gameId+':'+q.mode))return base;
  seen.add(q.gameId+':'+q.mode);
 }
 return {...base,available:true,reason:null,quotes:quotes.map(q=>({gameId:q.gameId,mode:q.mode,coins:q.coins})),warningAt,stopAt};
}
module.exports={project};
