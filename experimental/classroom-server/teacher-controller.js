// Isolated teacher-side UI state prototype. NOT a server wire contract; no network or ledger access.
function createTeacherController(transport) {
  const phases = new Set(["idle","preparing","ready","lobby","running","paused","finished","error"]);
  const installs = new Set(["unknown","missing","installed","updateAvailable","preparing","error"]);
  const actions = new Set(["prepare","open","start","pause","resume","addTime","end","admission","delete"]);
  let state = {connected:false,phase:"idle",installation:"unknown",roundId:null,contentId:null,version:null,error:null};
  let pending = false;
  let generation=0;
  const listeners=new Set();
  const snapshot=()=>({...state,pending});
  const notify=()=>{for(const f of listeners)f(snapshot())};
  const id=v=>typeof v==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(v);
  function status(msg) {
    if(!msg||typeof msg!=="object")return false;
    // Explicit allowlist: no count, roster, score, position, progress or arbitrary error text.
    let s={...state};
    if(typeof msg.connected==="boolean")s.connected=msg.connected;
    if(phases.has(msg.phase))s.phase=msg.phase;
    if(installs.has(msg.installation))s.installation=msg.installation;
    for(const k of ["roundId","contentId","version","error"]){if(msg[k]===null||id(msg[k]))s[k]=msg[k]}
    if(!s.connected){s.phase="idle";s.roundId=null;}
    state=s;notify();return true;
  }
  function disconnect(){generation++;pending=false;state={connected:false,phase:"idle",installation:"unknown",roundId:null,contentId:null,version:null,error:null};notify();}
  async function command(action, options={}) {
    if(!actions.has(action))throw Error("UNKNOWN_ACTION");
    if(!state.connected)throw Error("DISCONNECTED");
    if(pending)throw Error("COMMAND_PENDING");
    const allowed={prepare:["idle","ready","finished","error"],open:["idle","ready","finished","error"],delete:["idle","ready","finished","error"],start:["lobby"],pause:["running"],resume:["paused"],addTime:["running","paused"],end:["lobby","running","paused"],admission:["lobby","running","paused"]};
    if(!allowed[action].includes(state.phase))throw Error("INVALID_PHASE");
    let payload={action};
    if(["prepare","open","delete"].includes(action)){
      if(!id(options.contentId))throw Error("INVALID_CONTENT");
      payload.contentId=options.contentId;
    }
    if(action==="open"){
      if(!Number.isInteger(options.durationSec)||options.durationSec<60||options.durationSec>7200)throw Error("INVALID_DURATION");
      if(!Array.isArray(options.cartridgeIds)||!options.cartridgeIds.length||options.cartridgeIds.length>100||!options.cartridgeIds.every(id))throw Error("INVALID_CARTRIDGE");
      payload.durationSec=options.durationSec;payload.cartridgeIds=[...new Set(options.cartridgeIds)];
    }
    if(["start","pause","resume","addTime","end","admission"].includes(action)){
      if(!id(state.roundId))throw Error("NO_ROUND");
      payload.roundId=state.roundId;
    }
    if(action==="addTime"){
      if(!Number.isInteger(options.deltaSec)||!options.deltaSec||Math.abs(options.deltaSec)>1800)throw Error("INVALID_TIME");
      payload.deltaSec=options.deltaSec;
    }
    if(action==="admission"){
      if(typeof options.open!=="boolean")throw Error("INVALID_ADMISSION");
      payload.open=options.open;
    }
    pending=true;const gen=generation;notify();
    try{
      const reply=await transport.request(payload);
      if(gen!==generation)throw Error("STALE_CONNECTION");
      if(!reply||reply.ok!==true)throw Error("COMMAND_REJECTED");
      if(reply.status)status(reply.status);
      return snapshot();
    }finally{if(gen===generation){pending=false;notify();}}
  }
  return {snapshot,status,disconnect,command,subscribe(f){listeners.add(f);return()=>listeners.delete(f)}};
}
if(typeof module!=="undefined")module.exports={createTeacherController};
