const {test}=require('node:test'),assert=require('node:assert/strict'),{connect}=require('./dual-bootstrap.js');
function host(replies){const sent=[];let listener=null;return {sent,web:{postMessage(raw){const m=JSON.parse(raw);sent.push(m.op);const data=replies.shift();queueMicrotask(()=>listener({data:JSON.stringify({kind:'hoja-native-reply',id:m.id,ok:true,data})}));},addEventListener(_,f){listener=f},removeEventListener(){}}};}
test('board started without USB keeps asking identity; adapter only after a real identity',async()=>{
 const h=host([{usbWaiting:true},{usbWaiting:true},{boardId:'a'.repeat(48),classId:'A'}]);let created=0,ready=0;
 const link=connect(h.web,{create:id=>{created++;assert.equal(id.classId,'A');return {}}},()=>ready++);
 assert.equal(await link.initialize(),null);assert.equal(created,0);
 assert.equal(await link.initialize(),null);assert.equal(created,0);
 assert.equal(await link.initialize(),true);assert.equal(created,1);assert.equal(ready,1);
 assert.deepEqual(h.sent,['identity','identity','identity']);link.close();
 console.log('HOJA_RESULT DUAL-BOOT-USB-WAIT-RETRY PASS waiting_identity_not_an_adapter_retry_then_ready');
});
test('usbWaiting with any other field is not treated as waiting',async()=>{
 const h=host([{usbWaiting:true,paired:false}]);let created=0;
 const link=connect(h.web,{create:()=>{created++;return {}}},()=>{});
 assert.equal(await link.initialize(),false);assert.equal(created,0);link.close();
});
