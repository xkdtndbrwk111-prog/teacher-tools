import test from 'node:test';import assert from 'node:assert/strict';
import {CapacityPool} from '../tournament-core/capacity-pool.mjs';import {FailureGuard} from './failure-guard.mjs';
test('fault blocks admission, reclaims pending and retains active until verified fencing and result ACK',async()=>{
 const profile={id:'s25',capacity:30,used:0,authorized:true,measuredAt:100,p95:1,p99:1,loss:0,jitter:1};
 const pool=new CapacityPool({profiles:()=>[profile]}),policy={maxAgeMs:1000,p95:10,p99:10,loss:0,jitter:1};
 const pending=pool.register('pending'),active=pool.register('active');pending.replace(new Map([['s25',5]]),['s25'],policy,100);active.replace(new Map([['s25',10]]),['s25'],policy,100);active.activate(new Map([['s25',10]]),['s25'],policy,100);
 const guard=new FailureGuard({verify:async({evidence})=>evidence?.fenced===true&&evidence?.durableResult===true&&evidence?.accepted===true});
 guard.quarantine('s25',[{id:'pending',lease:pending,phase:'pending'},{id:'active',lease:active,phase:'active'}]);
 assert.throws(()=>guard.assertAdmissible('s25','authenticated'),/unavailable/);assert.equal(pool.snapshot()[0].reserved,10);
 await assert.rejects(guard.settleActive('active',{fenced:false,durableResult:true,accepted:true}));assert.equal(pool.snapshot()[0].reserved,10);
 await assert.rejects(guard.settleActive('active',{fenced:true,durableResult:false,accepted:true}));assert.equal(pool.snapshot()[0].reserved,10);
 await guard.settleActive('active',{fenced:true,durableResult:true,accepted:true});assert.equal(pool.snapshot()[0].reserved,0);
 await assert.rejects(guard.settleActive('active',{fenced:true,durableResult:true,accepted:true}));
});
