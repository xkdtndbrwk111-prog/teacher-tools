// /proc stat accounting: percentage is relative to one core, not the whole device.
export function procTicks(stat){
 const end=stat.lastIndexOf(')');if(end<0)throw Error('invalid process stat');const fields=stat.slice(end+1).trim().split(/\s+/);const user=Number(fields[11]),system=Number(fields[12]);if(!Number.isSafeInteger(user)||!Number.isSafeInteger(system)||user<0||system<0)throw Error('invalid process ticks');return user+system;
}
export function cpuPercent(previous,current,hz){
 if(!previous||!current||!Number.isFinite(hz)||hz<=0||current.uptime<=previous.uptime||current.ticks<previous.ticks)return null;
 return (current.ticks-previous.ticks)*100/(hz*(current.uptime-previous.uptime));
}
