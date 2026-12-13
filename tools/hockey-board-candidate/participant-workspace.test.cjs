const {test}=require('node:test'),assert=require('node:assert/strict'),R=require('../multigame76/shared-roster.js'),W=require('./hockey-workspace.js');
test('hockey workspace requires an even selection and passes the displayed snapshot',async()=>{
 const previous=globalThis.HojaSharedRoster;globalThis.HojaSharedRoster=R;
 class E{constructor(tag,doc){this.tagName=tag;this.ownerDocument=doc;this.children=[];this.textContent='';this.classList={add(){}}}append(...x){this.children.push(...x)}replaceChildren(){this.children=[]}}
 const d={createElement:t=>new E(t,d),createTextNode:t=>Object.assign(new E('#text',d),{textContent:t})},host=new E('root',d);
 const walk=e=>[e,...e.children.flatMap(walk)],button=()=>walk(host).find(e=>e.tagName==='button'&&e.textContent==='경기 개설'),boxes=()=>walk(host).filter(e=>e.tagName==='input'&&e.type==='checkbox');
 const roster={classId:'c1',revision:'a'.repeat(64),students:Array.from({length:25},(_,i)=>({number:i+1,name:'가상'+i,studentId:'private'+i}))};let config;
 const adapter={board:{classId:'c1'},async current(){return {room:null,controlReady:true}},async participants(){return roster},async open(b,c){config=c}};
 const ctrl=W.mount(host,{adapter,projection:{render(){}}}),tick=()=>new Promise(r=>setImmediate(r));
 try{await tick();assert.equal(button().disabled,true);let q=boxes();q[2].checked=true;q[2].onchange();assert.equal(button().disabled,true);q=boxes();q[24].checked=true;q[24].onchange();assert.equal(button().disabled,false);button().onclick();await tick();assert.equal(config.expected,2);assert.deepEqual(config.rosterChoice.selection,[3,25]);}
 finally{ctrl.destroy();globalThis.HojaSharedRoster=previous;}
});
