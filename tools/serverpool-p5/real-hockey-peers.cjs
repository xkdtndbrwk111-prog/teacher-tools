'use strict';
const fs=require('node:fs'),{WebSocket}=require(process.env.HOJA_TEST_WS);
const {student,joins}=JSON.parse(fs.readFileSync(0,'utf8'));
if(!Array.isArray(joins)||joins.length!==2)process.exit(1);
const seen=new Set();const peers=joins.map((s,i)=>{
 const ws=new WebSocket(student.replace('http:','ws:')+'/match',{origin:student});
 ws.on('open',()=>ws.send(JSON.stringify({type:'hello',version:1,sessionId:s.sessionId,playerToken:s.playerToken})));
 ws.on('message',raw=>{const v=JSON.parse(raw);if(v.type==='welcome'&&v.view){seen.add(i);if(seen.size===2){console.log('READY');}}});
 ws.on('error',()=>process.exit(1));ws.on('close',()=>process.exit(1));return ws;
});
setTimeout(()=>{if(seen.size!==2)process.exit(1)},12000).unref();
