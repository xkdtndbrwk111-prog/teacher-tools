function canonical(value){return String(value??'').normalize('NFKC').trim().replace(/\s+/g,' ')}

function entryKey(e){return JSON.stringify([e.type,canonical(e.text)])}

function answerFor(e,d){return d==='reverse'?e.text:e.type==='single'?`${e.meaning} ${e.reading}`:e.reading}

function promptFor(e,d){return d==='forward'?e.text:answerFor(e,'forward')}

function promptKey(e,d){return JSON.stringify([e.type,d,canonical(promptFor(e,d))])}

function shuffle(items,random=Math.random){const a=[...items];for(let i=a.length-1;i>0;i--){const j=Math.floor(random()*(i+1));[a[i],a[j]]=[a[j],a[i]]}return a}

export function buildQuestionPool(data,s){
 const active=data.filter(e=>e.enabled&&e.weight>0),entries=new Map();
 for(const e of active){if(s.target!=='mixed'&&s.target!==e.type)continue;const key=entryKey(e);if(!entries.has(key)||entries.get(key).weight<e.weight)entries.set(key,e)}
 const directions=s.direction==='both'?['forward','reverse']:[s.direction],pool=[],reverseOnly=new Map();
 for(const [key,entry] of entries){
  const dirs=directions.filter(d=>s.mode!=='choice'||active.some(e=>e.type===entry.type&&entryKey(e)!==key&&canonical(answerFor(e,d))!==canonical(answerFor(entry,d))));
  if(!dirs.length)continue;
  const item={key,entry,dirs};
  if(dirs.length===1&&dirs[0]==='reverse'){const k=promptKey(entry,'reverse');if(!reverseOnly.has(k)||reverseOnly.get(k).entry.weight<entry.weight)reverseOnly.set(k,item)}
  else pool.push(item);
 }
 // Reserve prompts for entries that have no valid forward alternative.
 for(const item of pool)if(item.dirs.includes('forward')&&reverseOnly.has(promptKey(item.entry,'reverse')))item.dirs=item.dirs.filter(d=>d!=='reverse');
 return [...pool,...reverseOnly.values()];
}

export function assertCapacity(pool,s){if(!pool.length)throw Error('출제 가능한 활성 한자/한자어가 없습니다. 객관식은 서로 다른 답이 2개 이상 필요합니다.');if(pool.length<s.perStudent)throw Error(`중복 없이 출제할 수 있는 문제는 ${pool.length}개입니다. 학생당 문제 수(${s.perStudent}개)를 줄이거나 한자/한자어를 추가해 주세요.`)}

export function drawQuestion(data,s,pool,used,lastKey=null,previous=new Set(),random=Math.random,previousStudent=null){
 let candidates=pool.filter(x=>!used.entries.has(x.key)).map(x=>({...x,dirs:x.dirs.filter(d=>!used.prompts.has(promptKey(x.entry,d)))})).filter(x=>x.dirs.length);
 if(!candidates.length)throw Error('학생에게 중복 없이 출제할 문제가 부족합니다.');
 // The immediate previous student's entire turn is the primary exclusion.
 if(previousStudent){
  const fresh=candidates.filter(x=>!previousStudent.entries.has(x.key)).map(x=>({...x,dirs:x.dirs.filter(d=>!previousStudent.prompts.has(promptKey(x.entry,d)))})).filter(x=>x.dirs.length);
  if(fresh.length)candidates=fresh;
  else{
   const different=candidates.filter(x=>!previousStudent.entries.has(x.key));
   if(different.length)candidates=different;
  }
 }
 if(candidates.some(x=>!previous.has(x.key)))candidates=candidates.filter(x=>!previous.has(x.key));
 if(candidates.some(x=>x.key!==lastKey))candidates=candidates.filter(x=>x.key!==lastKey);
 let n=random()*candidates.reduce((sum,x)=>sum+x.entry.weight,0),item=candidates[candidates.length-1];for(const x of candidates){n-=x.entry.weight;if(n<0){item=x;break}}
 const entry=item.entry,direction=item.dirs[Math.floor(random()*item.dirs.length)],answer=answerFor(entry,direction);
 const seen=new Set([canonical(answer)]),distractors=[];
 for(const e of data){if(!e.enabled||e.weight<=0||e.type!==entry.type||entryKey(e)===item.key)continue;const a=answerFor(e,direction),k=canonical(a);if(!seen.has(k)){seen.add(k);distractors.push(a)}}
 const options=shuffle([answer,...shuffle(distractors,random).slice(0,s.choices-1)],random);
 if(s.mode==='choice'&&options.length<2)throw Error('같은 종류의 서로 다른 답이 2개 이상 필요합니다.');
 used.entries.add(item.key);used.prompts.add(promptKey(entry,direction));
 return {id:entry.id,key:item.key,entry,direction,prompt:promptFor(entry,direction),answer,options};
}
