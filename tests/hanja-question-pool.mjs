import assert from 'node:assert/strict';
import {buildQuestionPool,assertCapacity,drawQuestion} from '../hanja/question-pool.js';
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
console.log('PASS 1800 weighted rounds, duplicate rows, both directions, retest preference, capacity, disabled items, reverse prompts and mixed mode');
