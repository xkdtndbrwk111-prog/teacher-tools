// Install only inside an authenticated board host. No credentials are persisted.
export function makeBoardStatusReader({fetchStatus}){
 if(typeof fetchStatus!=='function')throw Error('authenticated bridge required');
 return Object.freeze({async readStatus(){const value=await fetchStatus();if(value?.kind!=='candidate-only'||!Array.isArray(value.servers))throw Error('invalid candidate response');return value;}});
}
