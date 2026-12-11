  // Structured display metadata only. Transport names remain byte-for-byte unchanged.
  const selected = new Set();
  const picker=h('div',{class:'picker'});
  let grade=null, subject=null, publisher=null;
  const unique=xs=>[...new Set(xs)];
  const group=(label,items,value,onChange)=>h('div',{},h('div',{style:'font-weight:800;margin-top:8px'},label),h('div',{class:'row'},items.map(item=>h('button',{type:'button',class:'sub','aria-pressed':String(value===item),onclick:()=>{onChange(item);refreshPicker();}},typeof item==='number'?item+'학년':item))));
  function refreshPicker(){
    picker.replaceChildren(group('학년',unique(UNITS.map(u=>u.grade)).sort((a,b)=>a-b),grade,v=>{if(grade!==v){grade=v;subject=null;publisher=null;}}));
    const gradeRows=UNITS.filter(u=>u.grade===grade);
    if(grade!==null)picker.append(group('과목',['국어','수학','사회','과학','영어'].filter(s=>gradeRows.some(u=>u.subject===s)),subject,v=>{if(subject!==v){subject=v;publisher=null;}}));
    const subjectRows=gradeRows.filter(u=>u.subject===subject);
    if(subject==='영어')picker.append(group('출판사',unique(subjectRows.map(u=>u.publisher)),publisher,v=>{publisher=v;}));
    const visible=subjectRows.filter(u=>subject!=='영어'||u.publisher===publisher).sort((a,b)=>a.unit-b.unit||a.subunit-b.subunit||a.label.localeCompare(b.label,'ko'));
    const selection=h('div',{class:'selection','aria-live':'polite'},'선택 '+selected.size+'/5');
    for(const u of UNITS.filter(u=>selected.has(u.name)))selection.append(h('div',{class:'row'},u.grade+'학년 '+u.subject+(u.publisher?' '+u.publisher:'')+' '+u.number+'. '+u.label,h('button',{type:'button',class:'sub','aria-label':u.label+' 선택 해제',onclick:()=>{selected.delete(u.name);refreshPicker();}},'×')));
    picker.append(selection);
    unitBox.replaceChildren();
    if(!visible.length){unitBox.append(h('div',{style:'opacity:.7;padding:8px'},grade===null?'학년을 선택하세요.':subject===null?'과목을 선택하세요.':'출판사를 선택하세요.'));return;}
    for(const u of visible){
      const input=h('input',{type:'checkbox',value:u.name,onchange:e=>{if(e.target.checked&&selected.size>=5){e.target.checked=false;say('단원은 최대 5개까지 고를 수 있어요.');return;}if(e.target.checked)selected.add(u.name);else selected.delete(u.name);refreshPicker();}});
      input.checked=selected.has(u.name);unitBox.append(h('label',{},input,u.number+'. '+u.label));
    }
  }
  const chosen=()=>UNITS.filter(u=>selected.has(u.name)).map(u=>u.name);
  refreshPicker();
