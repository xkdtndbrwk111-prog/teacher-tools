const assert=require('node:assert/strict'),{registry,hojaSnapshot}=require('./board-games.js');
const r={roundId:'r1',classId:'c1',phase:'running',remainingSec:60,at:1000,studentUrl:'http://192.168.1.2:8000/'},state={round:r,status:{peerFresh:true,liveSupported:true},needsSync:false};
assert.equal(registry.filter(x=>x.enabled).length,2);assert.equal(hojaSnapshot(state,'r2'),null);
let s=hojaSnapshot(state,'r1',6000);assert.equal(s.remainingSec,55);assert.deepEqual(s.rows,[]);assert.equal(s.canInvite,true);
assert.equal(hojaSnapshot({...state,needsSync:true},'r1').canInvite,false);
const result={roundId:'r1',classId:'c1',results:[{slot:3,score:200,correct:2,answered:3,complete:true}]};
s=hojaSnapshot({...state,round:{...r,phase:'ended'},results:result},'r1');assert.equal(s.final,true);assert.equal(s.rows[0].score,200);assert.equal(s.rows[0].rank,1);assert.equal(s.canInvite,false);
assert.equal(hojaSnapshot({...state,round:{...r,phase:'ended'},results:{...result,roundId:'other'}},'r1').final,false);
assert.equal(hojaSnapshot({...state,round:{...r,phase:'ended'},results:{...result,results:[...result.results,...result.results]}},'r1'),null);
console.log('COMMON_GAME_REGISTRY_PASS, HOJA15_READONLY_ADAPTER_PASS');
const ties=hojaSnapshot({...state,round:{...r,phase:'ended'},results:{...result,results:[result.results[0],{...result.results[0],slot:2},{...result.results[0],slot:4,score:100}]}},'r1');assert.deepEqual(ties.rows.map(p=>[p.number,p.rank]),[[2,1],[3,1],[4,3]]);

const {ownMatch}=require('./board-display.js');const k1='a'.repeat(64),k2='b'.repeat(64);const first={matchKey:k1,status:'live',phase:'playing',classes:[{slot:1},{slot:2}]},second={matchKey:k2,status:'live',phase:'finished',classes:[{slot:1}]};const snapshot={matches:[first,second]};assert.equal(ownMatch(snapshot,k1,2),first);assert.equal(ownMatch(snapshot,k2,1),second);assert.equal(ownMatch(snapshot,k2,2),null);assert.equal(ownMatch(snapshot,null,1),null);assert.equal(ownMatch({matches:[first,first]},k1,1),null);assert.equal(ownMatch({matches:[{...first,status:'unavailable'}]},k1,1),null);console.log('DISPLAY_SESSION_SCOPE_PASS');
