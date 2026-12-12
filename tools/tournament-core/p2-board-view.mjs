// Read-only candidate projection for a trusted board-side bridge.
// No transport, provisioning, authentication, network listener or production board changes.
export function boardPoolView(registry,pool,game,{occupancyVerified=false}={}){
 if(!registry||typeof registry.status!=='function'||typeof registry.profiles!=='function'||!pool||typeof pool.snapshot!=='function'||typeof game!=='string'||!game)throw Error('invalid input');
 const statuses=registry.status(), approved=new Map(registry.profiles(game).map(p=>[p.id,p]));
 const reservations=new Map(pool.snapshot().map(p=>[p.id,p]));
 return statuses.map(s=>{
  const r=reservations.get(s.id),p=approved.get(s.id);
  if(!r)throw Error('inventory mismatch');
  const eligible=s.status==='authenticated'&&p?.authorized===true;
  const capacity=eligible?Math.min(r.capacity,p.capacity):null;
  return {id:s.id,status:s.status,configuredCapacity:r.capacity,reserved:r.reserved,external:r.external,
   game,qualifiedCapacity:capacity,available:eligible&&occupancyVerified?Math.max(0,capacity-r.reserved-r.external):null,
   reason:eligible?(occupancyVerified?'qualified':'occupancy_unverified'):s.status==='authenticated'?'unqualified':'unavailable'};
 });
}
