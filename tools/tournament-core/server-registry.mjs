// Discovery and admission reference, no network listener or production credentials.
// Trusted administrator calls enroll/approve; the transport must verify observed endpoint.
// Proof authenticates device possession, not network performance or capacity.
import {randomBytes,createHmac,timingSafeEqual} from 'node:crypto';
import {isIPv4} from 'node:net';
const fail=m=>{throw Error(m);};
const idOK=x=>typeof x==='string'&&/^[a-zA-Z0-9_-]{1,80}$/.test(x);
const int=x=>Number.isSafeInteger(x)&&x>=0;
const metrics=['mean','p95','p99','loss','jitter'];
const grades=[['S',{mean:5,p95:10,p99:20,loss:0,jitter:3}],['A',{mean:15,p95:30,p99:50,loss:.001,jitter:10}],['B',{mean:50,p95:100,p99:200,loss:.005,jitter:30}]];
export function grade(m){if(!m||!metrics.every(k=>Number.isFinite(m[k])&&m[k]>=0)||m.loss>1||m.p99<m.p95)fail('invalid metrics');return grades.find(([,t])=>metrics.every(k=>m[k]<=t[k]))?.[0]||'C';}
function endpointOK(e){if(!e||!isIPv4(e.ip)||!Number.isInteger(e.port)||e.port<1||e.port>65535)return false;const [a,b]=e.ip.split('.').map(Number);return a===10||(a===172&&b>=16&&b<=31)||(a===192&&b===168);}
function proofBody(c){return JSON.stringify(['hoja-pool-discovery-v1',c.id,c.nonce,c.expiresAt,c.endpoint.ip,c.endpoint.port,c.boot,c.build,c.network]);}
export function signChallenge(secret,c){return createHmac('sha256',secret).update(proofBody(c)).digest('hex');}
export class ServerRegistry{
 #clock; #devices=new Map(); #pending=new Map(); #ttl; #evidenceTTL;
 constructor({clock=Date.now,heartbeatTTL=15000,evidenceTTL=86400000}={}){if(typeof clock!=='function'||!int(heartbeatTTL)||heartbeatTTL===0||!int(evidenceTTL)||evidenceTTL===0)fail('invalid config');this.#clock=clock;this.#ttl=heartbeatTTL;this.#evidenceTTL=evidenceTTL;}
 #now(){const t=this.#clock();if(!int(t))fail('invalid clock');return t;}
 enroll({id,secret,capacityLimit}){if(!idOK(id)||this.#devices.has(id)||!Buffer.isBuffer(secret)||secret.length<32||!int(capacityLimit)||capacityLimit<1||capacityLimit>150)fail('invalid enrollment');this.#devices.set(id,{id,secret:Buffer.from(secret),capacityLimit,revoked:false,session:null,approved:new Map(),observed:new Map()});}
 revoke(id){const d=this.#devices.get(id);if(!d)fail('unknown server');d.revoked=true;d.approved.clear();this.#pending.delete(id);}
 challenge({id,endpoint,boot,build,network}){const d=this.#devices.get(id);if(!d||d.revoked||!endpointOK(endpoint)||![boot,build,network].every(idOK))fail('discovery refused');const now=this.#now();const c={id,endpoint:{...endpoint},boot,build,network,nonce:randomBytes(24).toString('hex'),expiresAt:now+5000};this.#pending.set(id,c);return structuredClone(c);}
 authenticate({id,proof},observedEndpoint){const c=this.#pending.get(id),d=this.#devices.get(id),now=this.#now();if(!c||!d||d.revoked||now>=c.expiresAt||!endpointOK(observedEndpoint)||observedEndpoint.ip!==c.endpoint.ip||observedEndpoint.port!==c.endpoint.port||typeof proof!=='string'||!/^[a-f0-9]{64}$/.test(proof))fail('authentication refused');
  const expected=signChallenge(d.secret,c);if(!timingSafeEqual(Buffer.from(expected,'hex'),Buffer.from(proof,'hex')))fail('authentication refused');
  this.#pending.delete(id);
  const fingerprint=JSON.stringify([c.boot,c.build,c.network,c.endpoint.ip,c.endpoint.port]);
  if(d.session?.fingerprint!==fingerprint){d.approved.clear();d.observed.clear();}
  d.session={fingerprint,boot:c.boot,build:c.build,network:c.network,endpoint:{...c.endpoint},seen:now};return {id,authenticated:true};
 }
 #live(d,now){return !!d&&!d.revoked&&!!d.session&&now>=d.session.seen&&now-d.session.seen<=this.#ttl;}
 // A trusted measurement agent submits evidence; not an untrusted phone self-report.
 // Approval is a separate explicit administrator action. Synthetic evidence stays non-eligible.
 record({id,game,source,transport,seats,metrics:m,measuredAt,sessionFingerprint,evidenceId}){
  const d=this.#devices.get(id),now=this.#now();if(!this.#live(d,now)||!idOK(game)||!idOK(evidenceId)||!['synthetic','field'].includes(source)||!['http','websocket','udp','tcp'].includes(transport)||!int(seats)||seats<1||seats>d.capacityLimit||!int(measuredAt)||measuredAt>now||now-measuredAt>this.#evidenceTTL||sessionFingerprint!==d.session.fingerprint)fail('invalid evidence');
  const g=grade(m);if(d.observed.has(evidenceId))fail('duplicate evidence');
  if(d.observed.size>=1000)fail('evidence limit');
  d.observed.set(evidenceId,{game,source,transport,seats,metrics:Object.fromEntries(metrics.map(k=>[k,m[k]])),measuredAt,grade:g,fingerprint:sessionFingerprint});
  return {grade:g,eligible:false};
 }
 approve({id,evidenceId,game,transport,capacity}){
  const d=this.#devices.get(id),now=this.#now(),e=d?.observed.get(evidenceId);
  if(!this.#live(d,now)||!e||e.source!=='field'||e.fingerprint!==d.session.fingerprint||now-e.measuredAt>this.#evidenceTTL||e.game!==game||e.transport!==transport||!int(capacity)||capacity<1||capacity>e.seats||capacity>d.capacityLimit)fail('approval refused');
  d.approved.set(game,{...e,capacity,evidenceId});
 }
 session(id){const d=this.#devices.get(id);return d?.session?structuredClone(d.session):null;}
 inventory(){const now=this.#now();return [...this.#devices.values()].map(d=>({id:d.id,capacity:d.capacityLimit,used:0,authorized:this.#live(d,now)}));}
 profiles(game){const now=this.#now();return [...this.#devices.values()].flatMap(d=>{const e=d.approved.get(game);if(!this.#live(d,now)||!e||e.fingerprint!==d.session.fingerprint||now-e.measuredAt>this.#evidenceTTL)return [];return [{id:d.id,authorized:true,capacity:e.capacity,used:0,measuredAt:e.measuredAt,transport:e.transport,grade:e.grade,...structuredClone(e.metrics)}];});}
 status(){const now=this.#now();return [...this.#devices.values()].map(d=>({id:d.id,status:d.revoked?'revoked':this.#live(d,now)?'authenticated':d.session?'offline':'enrolled',games:[...d.approved.keys()].filter(g=>this.profiles(g).some(x=>x.id===d.id))}));}
}
