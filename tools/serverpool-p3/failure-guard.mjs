// Trusted coordinator-side candidate only: no automatic game migration.
// Block routing immediately. Keep active reservations until an independent
// authority verifies both old-process fencing and durable-result acceptance.
export class FailureGuard {
 #blocked=new Set();#leases=new Map();#verify;
 constructor({verify}){if(typeof verify!=='function')throw Error('evidence verifier required');this.#verify=verify;}
 assertAdmissible(server,status){if(this.#blocked.has(server)||status!=='authenticated')throw Error('server unavailable');}
 quarantine(server,items){
  if(typeof server!=='string'||!server||!Array.isArray(items)||new Set(items.map(x=>x?.id)).size!==items.length||items.some(x=>!x||typeof x.id!=='string'||!x.lease||!['pending','active'].includes(x.phase)||this.#leases.has(x.id)))throw Error('invalid incident');
  this.#blocked.add(server); // precedes any lease operation
  for(const item of items){
   if(item.phase==='pending'){item.lease.releasePending();this.#leases.set(item.id,{server,done:true});}
   else this.#leases.set(item.id,{server,lease:item.lease,done:false});
  }
 }
 async settleActive(id,evidence){
  const x=this.#leases.get(id);if(!x||x.done||x.busy)throw Error('lease unavailable');x.busy=true;
  try{const valid=await this.#verify({server:x.server,id,evidence});if(valid!==true)throw Error('fencing and durable-result acceptance unverified');x.lease.finish();x.done=true;}
  finally{x.busy=false;}
 }
 // Lifting quarantine requires a separate trusted enrollment and qualification.
 // This candidate intentionally has no automatic unblock operation.
}
