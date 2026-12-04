import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
const source=readFileSync(new URL('../hanja/question-pool.js',import.meta.url),'utf8');
const {buildQuestionPool,assertCapacity,drawQuestion}=await import('data:text/javascript;base64,'+Buffer.from(source).toString('base64'));
const make=(rows,type='single')=>rows.map(([text,meaning,reading,weight=60],i)=>({id:type+i,type,text,meaning,reading,weight,enabled:weight>0}));
const db=make([['山','메','산',100],['水','물','수',1],['火','불','화',1],['木','나무','목',1],['山','메','산',80],['土','흙','토',0]]);
const base={target:'single',direction:'both',mode:'choice',perStudent:4,choices:4};
const empty=()=>({entries:new Set(),prompts:new Set()});
function round(data,s,previous=new Set(),random=Math.random){const pool=buildQuestionPool(data,s);assertCapacity(pool,s);const used=empty();let last=null;const qs=[];for(let i=0;i<s.perStudent;i++){const q=drawQuestion(data,s,pool,used,last,previous,random);qs.push(q);last=q.key;assert(q.options.includes(q.answer));assert.equal(new Set(q.options).size,q.options.length)}assert.equal(used.entries.size,s.perStudent);assert.equal(used.prompts.size,s.perStudent);return qs;}
for(const direction of ['forward','reverse','both'])for(const mode of ['choice','manual'])for(const rng of [()=>0,()=>.999999,Math.random])for(let i=0;i<100;i++){const qs=round(db,{...base,direction,mode},new Set(),rng);assert.equal(new Set(qs.map(q=>q.entry.text)).size,4);assert(!qs.some(q=>q.entry.text==='土'))}
assert.throws(()=>assertCapacity(buildQuestionPool(db,base),{...base,perStudent:5}),/중복 없이/);
const first=round(db,{...base,perStudent:2},new Set(),()=>0);
const previous=new Set(first.map(q=>q.key));const second=round(db,{...base,perStudent:2},previous,()=>0);assert(second.every(q=>!previous.has(q.key)));
const retest=round(db,base,previous,()=>0);assert.equal(new Set(retest.map(q=>q.key)).size,4);
const words=make([['同音','동음','동음'],['冬音','겨울 소리','동음'],['山水','산과 물','산수']],'word');
const rev={...base,target:'word',direction:'reverse',perStudent:2};
assert.equal(buildQuestionPool(words,rev).length,2);assert.equal(new Set(round(words,rev).map(q=>q.prompt)).size,2);
const mixed=[...db,...words];round(mixed,{...base,target:'mixed',perStudent:7});
const asymmetric=make([['山','메','산',100],['水','메','산',100],['水','물','수',60]]);
for(let i=0;i<100;i++)round(asymmetric,{...base,perStudent:2});
// Adjacent students: all available fresh items must be used before any overlap.
for(const direction of ['forward','reverse','both'])for(const size of [1,2,3,4])for(let run=0;run<100;run++){
 const s={...base,direction,perStudent:size},pool=buildQuestionPool(db,s);
 const prev=empty(),current=empty();
 let last=null;
 for(let i=0;i<size;i++)last=drawQuestion(db,s,pool,prev,last,new Set(),Math.random).key;
 for(let i=0;i<size;i++){
  const q=drawQuestion(db,s,pool,current,last,new Set(),Math.random,prev);
  if(i<Math.min(size,pool.length-size))assert(!prev.entries.has(q.key),'Fresh question must precede reuse');
  last=q.key;
 }
 assert.equal([...current.entries].filter(k=>prev.entries.has(k)).length,Math.max(0,2*size-pool.length));
 assert.equal(current.entries.size,size);
}
console.log('PASS 1200 adjacent student rounds with minimum necessary overlap');
console.log('PASS 1800 weighted rounds, duplicate rows, both directions, retest preference, capacity, disabled items, reverse prompts and mixed mode');
