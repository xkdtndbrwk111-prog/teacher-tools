// Single-process, synchronous capacity authority. No network or durable storage.
// capacity/used come from one trusted inventory; used excludes every pool lease.
// A lease represents occupied seats, not a measured device performance guarantee.
const fail=m=>{throw Error(m);};
const validInt=n=>Number.isSafeInteger(n)&&n>=0;
function countsOf(counts){if(!(counts instanceof Map)||!counts.size)fail('invalid reservation');for(const [id,n] of counts)if(typeof id!=='string'||!id||!validInt(n)||!n)fail('invalid reservation');return new Map(counts);}
export class CapacityPool {
 #source; #gameSource; #leases=new Map(); #ids=new Set();
 constructor({profiles,gameProfiles=null}){if(typeof profiles!=='function'||(gameProfiles!==null&&typeof gameProfiles!=='function'))fail('invalid inventory');this.#source=profiles;this.#gameSource=gameProfiles;}
 #inventory(){
  const a=this.#source();
  if(!Array.isArray(a)||a.some(s=>!s||typeof s.id!=='string'||!s.id||!validInt(s.capacity)||!validInt(s.used)||s.used>s.capacity)||new Set(a.map(s=>s.id)).size!==a.length)fail('invalid inventory');
  return a;
 }
 #others(id,server){let n=0;for(const [k,v] of this.#leases)if(k!==id)n+=v.counts.get(server)||0;return n;}
 #available(id,scope,game){
  if(!Array.isArray(scope)||new Set(scope).size!==scope.length||scope.some(x=>typeof x!=='string'||!x))fail('invalid scope');
  const base=this.#inventory().filter(s=>scope.includes(s.id));
  const qualified=this.#gameSource?new Map(this.#gameSource(game).map(s=>[s.id,s])):null;
  return base.map(s=>{
   const q=qualified?.get(s.id);
   const merged=qualified?{...s,...q,id:s.id,authorized:s.authorized===true&&q?.authorized===true&&![...this.#leases].some(([k,v])=>k!==id&&v.counts.has(s.id)&&v.game!==game),capacity:Math.min(s.capacity,q?.capacity??0)}:s;
   return {...merged,used:s.used+this.#others(id,s.id)};
  });
 }
 #check(id,counts,scope,policy,now,game){
  if(!Number.isSafeInteger(now)||now<0||!policy||!['maxAgeMs','p95','p99','loss','jitter'].every(k=>Number.isFinite(policy[k])&&policy[k]>=0)||policy.loss>1)fail('invalid policy');
  const byId=new Map(this.#available(id,scope,game).map(s=>[s.id,s]));
  for(const [server,n] of counts){
   const s=byId.get(server);
   if(!s||s.authorized!==true||!Number.isFinite(s.measuredAt)||s.measuredAt>now||now-s.measuredAt>policy.maxAgeMs||s.used+n>s.capacity||!['p95','p99','loss','jitter'].every(k=>Number.isFinite(s[k])&&s[k]>=0&&s[k]<=policy[k]))fail('insufficient qualified capacity');
  }
 }
 register(id,{game=null}={}){
  if(typeof id!=='string'||!id||this.#ids.has(id))fail('duplicate lease owner');
  if(this.#gameSource&&(typeof game!=='string'||!game))fail('game required');
  this.#ids.add(id);
  // Handles stay inside a trusted coordinator; callers cannot select another owner's lease.
  return Object.freeze({
   available:scope=>this.#available(id,scope,game),
   replace:(requested,scope,policy,now)=>{
    if(this.#leases.get(id)?.active)fail('active reservation locked');
    const counts=countsOf(requested);this.#check(id,counts,scope,policy,now,game);
    this.#leases.set(id,{counts,active:false,game});
   },
   activate:(requested,scope,policy,now)=>{
    const counts=countsOf(requested),v=this.#leases.get(id);
    if(!v||v.active||counts.size!==v.counts.size||[...counts].some(([k,n])=>v.counts.get(k)!==n))fail('reservation mismatch');
    this.#check(id,counts,scope,policy,now,game);v.active=true;
   },
   releasePending:()=>{if(this.#leases.get(id)?.active)fail('active reservation locked');this.#leases.delete(id);},
   finish:()=>{if(!this.#leases.get(id)?.active)fail('no active reservation');this.#leases.delete(id);}
  });
 }
 // Trusted administrator only. Overcapacity after a profile downgrade is reported, not migrated.
 snapshot(){return this.#inventory().map(s=>{const reserved=this.#others(null,s.id);return {id:s.id,capacity:s.capacity,external:s.used,reserved,free:Math.max(0,s.capacity-s.used-reserved),overcommitted:Math.max(0,s.used+reserved-s.capacity)};});}
}
