import test from 'node:test';import assert from 'node:assert/strict';import {boardPoolView} from './p2-board-view.mjs';
const pool={snapshot:()=>[{id:'phone',capacity:30,reserved:4,external:2}]};
test('unqualified or offline never displays configured capacity as verified free',()=>{
 const registry={status:()=>[{id:'phone',status:'authenticated'}],profiles:()=>[]};
 assert.deepEqual(boardPoolView(registry,pool,'game')[0],{id:'phone',status:'authenticated',configuredCapacity:30,reserved:4,external:2,game:'game',qualifiedCapacity:null,available:null,reason:'unqualified'});
});
test('only approved live game capacity minus all occupied seats is displayed',()=>{
 const registry={status:()=>[{id:'phone',status:'authenticated'}],profiles:()=>[{id:'phone',authorized:true,capacity:20}]};
 const unknown=boardPoolView(registry,pool,'game')[0];assert.equal(unknown.qualifiedCapacity,20);assert.equal(unknown.available,null);assert.equal(unknown.reason,'occupancy_unverified');const row=boardPoolView(registry,pool,'game',{occupancyVerified:true})[0];assert.equal(row.available,14);
 registry.status=()=>[{id:'phone',status:'offline'}];assert.equal(boardPoolView(registry,pool,'game')[0].available,null);
});
