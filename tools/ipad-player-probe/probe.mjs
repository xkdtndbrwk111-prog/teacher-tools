// Browser player only. Clock is monotonic; RTT is measured by the initiating player.
// The server merely relays frames. This is not a gameplay or UDP benchmark.
export const rates=[10,20,30];
export function percentile(a,q){const v=[...a].sort((x,y)=>x-y);return v.length?v[Math.ceil(v.length*q)-1]:null;}
export function summarize(records){
 const good=records.filter(r=>r.status==='ok'),a=good.map(r=>r.rtt);
 const mean=a.length?a.reduce((x,y)=>x+y,0)/a.length:null;
 const diffs=a.slice(1).map((x,i)=>Math.abs(x-a[i]));
 return {planned:records.length,ok:good.length,timeout:records.filter(r=>r.status==='timeout').length,notSent:records.filter(r=>r.status==='not_sent').length,sendError:records.filter(r=>r.status==='send_error').length,mean,p50:percentile(a,.5),p95:percentile(a,.95),p99:percentile(a,.99),max:a.length?Math.max(...a):null,jitter:diffs.length?diffs.reduce((x,y)=>x+y,0)/diffs.length:null};
}
export class Probe {
 constructor({id,peer,run,rate,seconds,send,clock=()=>performance.now(),timeout=1500,maxPending=128}){
  if(!/^[A-Za-z0-9_-]{1,40}$/.test(id)||!/^[A-Za-z0-9_-]{1,40}$/.test(peer)||id===peer||!/^[a-z0-9-]{1,64}$/.test(run)||!rates.includes(rate)||!Number.isInteger(seconds)||seconds<5||seconds>300)throw Error('invalid trial');
  Object.assign(this,{id,peer,run,rate,seconds,send,clock,timeout,maxPending});this.records=[];this.pending=new Map();this.startAt=null;this.next=0;this.finished=false;
 }
 start(){if(this.startAt!==null)throw Error('already started');this.startAt=this.clock();}
 tick(){
  if(this.startAt===null||this.finished)return;
  const now=this.clock(),step=1000/this.rate,total=this.rate*this.seconds;
  for(const [seq,p] of this.pending)if(now-p.sent>=this.timeout){p.status='timeout';this.pending.delete(seq);}
  while(this.next<total&&now>=this.startAt+this.next*step){
   const seq=this.next++,due=this.startAt+seq*step,p={seq,due:due-this.startAt,sent:null,rtt:null,status:'not_sent'};
   this.records.push(p);
   if(now-due>=step||this.pending.size>=this.maxPending)continue;
   p.sent=now;p.status='pending';this.pending.set(seq,p);
   try{this.send({v:1,type:'ping',run:this.run,from:this.id,to:this.peer,seq});}catch{p.status='send_error';this.pending.delete(seq);}
  }
  this.finished=this.next===total&&this.pending.size===0;
 }
 receive(m){
  if(!m||m.v!==1||m.run!==this.run||m.from!==this.peer||m.to!==this.id||!Number.isSafeInteger(m.seq)||m.seq<0||m.seq>=this.rate*this.seconds)return false;
  if(m.type==='ping'){this.send({v:1,type:'pong',run:this.run,from:this.id,to:this.peer,seq:m.seq});return true;}
  if(m.type!=='pong')return false;
  const p=this.pending.get(m.seq);if(!p)return false;
  const age=this.clock()-p.sent;if(age<0||age>=this.timeout){p.status='timeout';this.pending.delete(m.seq);return false;}
  p.rtt=age;p.status='ok';this.pending.delete(m.seq);return true;
 }
 stop(){for(const p of this.pending.values())p.status='timeout';this.pending.clear();while(this.next<this.rate*this.seconds){const seq=this.next++;this.records.push({seq,due:seq*1000/this.rate,sent:null,rtt:null,status:'not_sent'});}this.finished=true;}
 report(){return {schema:1,run:this.run,player:this.id,peer:this.peer,rate:this.rate,seconds:this.seconds,started:this.startAt!==null,finished:this.finished,summary:summarize(this.records),records:this.records.map(p=>({...p,sent:p.sent===null?null:p.sent-this.startAt}))};}
}
