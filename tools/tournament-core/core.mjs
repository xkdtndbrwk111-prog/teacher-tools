// Isolated reference engine. No network, storage or production integration.
export function createTournament(ids, shuffle) {
  if (!Array.isArray(ids) || ids.length < 2 || ids.length > 150 || ids.some(x=>typeof x!=='string'||!x)||new Set(ids).size!==ids.length) throw Error('invalid roster');
  const order=shuffle([...ids]);
  if(!Array.isArray(order)||order.length!==ids.length||new Set(order).size!==ids.length||order.some(x=>!ids.includes(x))) throw Error('invalid shuffle');
  return round(order,1,0);
}
function round(ids,n,revision) {
  const matches=[];
  for(let i=0;i+1<ids.length;i+=2) matches.push({id:n+':'+(i/2+1),players:ids.slice(i,i+2),server:null,winner:null,ready:[]});
  return {revision,round:n,phase:'planning',matches,bye:ids.length%2?ids.at(-1):null,champion:null};
}
export function plan(matches,servers,policy,now) {
  const eligible=servers.filter(s=>s.authorized===true&&Number.isFinite(s.measuredAt)&&now>=s.measuredAt&&now-s.measuredAt<=policy.maxAgeMs&&Number.isInteger(s.capacity)&&Number.isInteger(s.used)&&s.used>=0&&s.capacity>=s.used&&['p95','p99','loss','jitter'].every(k=>Number.isFinite(s[k])&&s[k]>=0&&s[k]<=policy[k])).map(s=>({...s,free:s.capacity-s.used}));
  if(new Set(eligible.map(s=>s.id)).size!==eligible.length) throw Error('duplicate server');
  const assignments={};
  for(const m of matches) {
    const choices=eligible.filter(s=>s.free>=2).sort((a,b)=>a.p95-b.p95||a.p99-b.p99||b.free-a.free||a.id.localeCompare(b.id));
    if(!choices.length)return null;
    assignments[m.id]=choices[0].id;choices[0].free-=2;
  }
  return assignments;
}
export function apply(state,command) {
  if(command.revision!==state.revision) throw Error('stale revision');
  const s=structuredClone(state);
  const m=s.matches.find(x=>x.id===command.match);
  switch(command.type) {
    case 'assign':
      if(s.phase!=='planning'||!command.assignments||s.matches.some(x=>typeof command.assignments[x.id]!=='string'||!command.assignments[x.id])) throw Error('invalid assignment');
      for(const x of s.matches)x.server=command.assignments[x.id];
      s.phase='ready';break;
    case 'ready':
      if(s.phase!=='ready'||!m||command.server!==m.server||!m.players.includes(command.player)) throw Error('invalid ready');
      if(!m.ready.includes(command.player))m.ready.push(command.player);break;
    case 'start':
      if(s.phase!=='ready'||s.matches.some(x=>x.ready.length!==2))throw Error('not ready');
      s.phase='playing';break;
    case 'result':
      if(s.phase!=='playing'||!m||command.server!==m.server||!m.players.includes(command.winner)||m.winner!==null)throw Error('invalid result');
      m.winner=command.winner;
      if(s.matches.every(x=>x.winner!==null))s.phase='complete';break;
    case 'advance':
      if(s.phase!=='complete')throw Error('round incomplete');
      const winners=s.matches.map(x=>x.winner);if(s.bye!==null)winners.push(s.bye);
      if(winners.length===1){s.phase='finished';s.champion=winners[0];break;}
      return round(winners,s.round+1,s.revision+1);
    default:throw Error('unknown command');
  }
  s.revision++;return s;
}
