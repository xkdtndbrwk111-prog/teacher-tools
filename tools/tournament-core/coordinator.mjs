import {createTournament,plan,apply} from './core.mjs';
import {randomInt,randomUUID} from 'node:crypto';
export function shuffle(ids){for(let i=ids.length-1;i>0;i--){const j=randomInt(i+1);[ids[i],ids[j]]=[ids[j],ids[i]];}return ids;}
const clone=structuredClone;
const reject=msg=>{throw Error(msg);};
function canonical(x){if(x===null||typeof x!=='object')return JSON.stringify(x);if(Array.isArray(x))return '['+x.map(canonical).join(',')+']';return '{'+Object.keys(x).sort().map(k=>JSON.stringify(k)+':'+canonical(x[k])).join(',')+'}';}
export class Coordinator {
  #state; #receipts=new Map(); #owner; #id; #profiles; #policy; #clock; #generation=0; #startAt=null; #lease=null;
  constructor({id=randomUUID(),owner,players,profiles,policy,clock=Date.now,randomize=shuffle,pool=null,game=null}){
    if(typeof id!=='string'||!id||typeof owner!=='string'||!owner||typeof profiles!=='function'||typeof clock!=='function')reject('invalid config');
    if(!policy||!['maxAgeMs','p95','p99','loss','jitter'].every(k=>Number.isFinite(policy[k])&&policy[k]>=0)||policy.loss>1)reject('invalid policy');
    this.#id=id;this.#owner=owner;this.#profiles=profiles;this.#policy=clone(policy);this.#clock=clock;this.#state=createTournament(players,randomize);if(pool)this.#lease=pool.register(id,{game});
  }
  #teacher(p){return p?.role==='teacher'&&p.id===this.#owner;}
  #server(p,m){return p?.role==='server'&&p.id===m?.server;}
  #eligible(now){
    const profiles=this.#profiles();
    if(!Array.isArray(profiles)||profiles.some(s=>!s||typeof s.id!=='string'||!s.id)||new Set(profiles.map(s=>s.id)).size!==profiles.length)reject('invalid profiles');
    return profiles;
  }
  #scope(now){return this.#eligible(now).filter(s=>s.authorized===true).map(s=>s.id);}
  #available(now){return this.#lease?this.#lease.available(this.#scope(now)):this.#eligible(now);}
  #counts(matches){const m=new Map();for(const x of matches)m.set(x.server,(m.get(x.server)||0)+x.players.length);return m;}
  snapshot(principal){
    if(!this.#teacher(principal))reject('forbidden');
    return clone({...this.#state,tournament:this.#id,generation:this.#generation,startAt:this.#startAt});
  }
  // Trusted, authenticated transport must supply principal, never a client body.
  assignment(principal){
    if(principal?.role!=='student'||typeof principal.id!=='string')reject('forbidden');
    const s=this.#state,m=s.matches.find(x=>x.players.includes(principal.id));
    if(!m?.server||!['ready','playing'].includes(s.phase))return null;
    return clone({tournament:this.#id,round:s.round,match:m.id,server:m.server,player:principal.id,generation:this.#generation,startAt:this.#startAt});
  }
  execute(principal,command){
    if(!command||command.tournament!==this.#id||typeof command.id!=='string'||!command.id||command.id.length>128||!Number.isSafeInteger(command.revision))reject('invalid envelope');
    const s=this.#state,m=s.matches.find(x=>x.id===command.match);
    const isServer=['ready','result'].includes(command.type);
    // Receipts for older rounds may be replayed only by their original authenticated actor.
    if(isServer?principal?.role!=='server'||typeof principal.id!=='string':!this.#teacher(principal))reject('forbidden');
    const key=JSON.stringify([principal.role,principal.id,command.id]),body=canonical(command),prev=this.#receipts.get(key);
    if(prev){if(prev.body!==body)reject('request id conflict');return clone(prev.response);}
    if(isServer&&!this.#server(principal,m))reject('forbidden');
    if(command.revision!==s.revision)reject('stale revision');
    if(this.#receipts.size>=10000)reject('receipt limit');
    const now=this.#clock();if(!Number.isSafeInteger(now)||now<0)reject('invalid clock');
    let next,gen=this.#generation,start=this.#startAt;
    switch(command.type){
      case 'allocate': {
        if(!['planning','ready'].includes(s.phase))reject('allocation locked');
        // Pre-start reallocation resets all readiness; invalidate old generation.
        const planning=clone(s);planning.phase='planning';for(const x of planning.matches){x.server=null;x.ready=[];}
        const assignments=plan(planning.matches,this.#available(now),this.#policy,now);
        if(!assignments)reject('insufficient qualified capacity');
        next=apply(planning,{type:'assign',revision:s.revision,assignments});if(this.#lease)this.#lease.replace(this.#counts(next.matches),this.#scope(now),this.#policy,now);gen++;start=null;break;
      }
      case 'ready':
      case 'result':
        if(command.generation!==gen)reject('stale generation');
        if(command.type==='result'&&(start===null||now<start))reject('not started');
        next=apply(s,{type:command.type,revision:s.revision,match:command.match,server:principal.id,player:command.player,winner:command.winner});if(this.#lease&&command.type==='result'&&next.phase==='complete')this.#lease.finish();break;
      case 'start': {
        if(s.phase!=='ready')reject('not ready');
        const profiles=this.#available(now);
        for(const id of new Set(s.matches.map(x=>x.server))){
          const group=s.matches.filter(x=>x.server===id);
          if(!plan(group,profiles.filter(x=>x.id===id),this.#policy,now))reject('assigned server no longer qualified');
        }
        next=apply(s,{type:'start',revision:s.revision});if(this.#lease)this.#lease.activate(this.#counts(s.matches),this.#scope(now),this.#policy,now);start=now+5000;break;
      }
      case 'release': {
        if(s.phase!=='ready')reject('allocation locked');
        next=clone(s);next.phase='planning';next.revision++;for(const x of next.matches){x.server=null;x.ready=[];}if(this.#lease)this.#lease.releasePending();gen++;start=null;break;
      }
      case 'advance':
        next=apply(s,{type:'advance',revision:s.revision});start=null;break;
      default:reject('unknown command');
    }
    const response={tournament:this.#id,revision:next.revision,round:next.round,phase:next.phase,generation:gen,startAt:start};
    this.#state=next;this.#generation=gen;this.#startAt=start;this.#receipts.set(key,{body,response:clone(response)});return clone(response);
  }
}
// In-process transport contract only. Remote implementations must authenticate,
// serialize mutations and provide durable CAS/receipts; no Supabase calls here.
export function localTransport(coordinator,principal){
  return Object.freeze({send:async command=>coordinator.execute(principal,command),snapshot:async()=>coordinator.snapshot(principal),assignment:async()=>coordinator.assignment(principal)});
}
