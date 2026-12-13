  // Adapted from the actual v0.7-beta2 HOJA_CATALOG item/render/back implementation.
  // Server transport names, signed catalog metadata, selection limit and chosen() stay unchanged.
  const selectionTray=h('div',{class:'hcSelectedTray','aria-live':'polite'});
  const infoPanel=h('div',{class:'hcUnitInfoPanel',hidden:true,role:'dialog','aria-label':'카트리지 정보'});
  let stage='grade',infoOpener=null;
  function closeCartridgeInfo(){infoPanel.hidden=true;infoOpener?.focus();infoOpener=null;}
  function openCartridgeInfo(u,opener){
    infoOpener=opener;infoPanel.replaceChildren(h('div',{class:'hcUnitInfoBox'},
      h('div',{class:'hcUnitInfoKicker'},[u.grade+'학년',u.subject,u.publisher].filter(Boolean).join(' · ')),
      h('div',{class:'hcUnitInfoName'},u.number+'. '+u.label),
      h('button',{class:'hcAction',type:'button',onclick:closeCartridgeInfo},'닫기')));
    infoPanel.hidden=false;infoPanel.querySelector('button').focus();
  }
  function hcItem(label,sub,icon,activate,opts={}){
    const face=h('div',{class:'hcFace'});
    if(!opts.grade){
      const emblem=h('div',{class:'hcEmblem'});
      if(HOJA_BOARD_SUBJECT_ICONS[icon])emblem.append(h('img',{class:'hcSubjectIcon',src:HOJA_BOARD_SUBJECT_ICONS[icon],alt:'','aria-hidden':'true'}));
      else if(icon)emblem.textContent=icon;
      face.append(emblem);
    }
    face.append(h('strong',{class:opts.unit?'hcUnitName':'','data-full-label':opts.unit?label:null},label));
    if(opts.author)face.append(h('span',{class:'hcPublisherAuthor'},'('+opts.author+')'));
    if(sub&&!opts.grade)face.append(h('small',{},sub));
    return h('button',{type:'button',class:'hcPak'+(opts.grade?' isGrade':'')+(opts.unit?' isUnit':'')+(opts.selected?' isSelected':'')+(opts.publisher?' isPublisher':''),'data-pick':opts.pick,'data-value':opts.value,'aria-label':label+(opts.author?' '+opts.author:'')+(sub?' '+sub:''),'aria-pressed':opts.unit?String(!!opts.selected):null,title:opts.fullLabel||label,onclick:activate},face);
  }
  function hcBack(){
    if(!infoPanel.hidden){closeCartridgeInfo();return;}
    if(stage==='cartridge'){if(subject==='영어'){publisher=null;stage='publisher';}else{subject=null;stage='subject';}}
    else if(stage==='publisher'){subject=null;publisher=null;stage='subject';}
    else if(stage==='subject'){grade=null;subject=null;publisher=null;stage='grade';}
    refreshPicker();
  }
  function hcToggle(u){
    if(selected.has(u.name))selected.delete(u.name);
    else if(selected.size>=5){say('카트리지는 최대 5개까지 선택할 수 있어요.');selectionTray.dataset.limit='true';return;}
    else selected.add(u.name);
    say('');refreshPicker();
    const target=Array.from(unitBox.querySelectorAll('[data-pick="unit"]')).find(b=>b.dataset.value===u.id);target?.focus({preventScroll:true});
  }
  function fitCartridgeNames(){
    for(const e of unitBox.querySelectorAll('.hcUnitName')){
      const face=e.closest('.hcFace');if(!face?.clientHeight)continue;
      e.style.fontSize='';
      const max=parseFloat(getComputedStyle(e).fontSize)||18;
      // Never clip the title or alter the transport name. Reduce only display size.
      for(let size=max;size>=10;size--){e.style.fontSize=size+'px';if(face.scrollHeight<=face.clientHeight+1&&e.scrollWidth<=e.clientWidth+1)break;}
    }
  }
  function refreshPicker(){
    picker.className='picker hcHeader';
    unitBox.className='units hcRail';
    const titles={grade:'학년 선택',subject:'과목 선택',publisher:'영어 출판사 선택',cartridge:'단원 카트리지 선택'};
    const back=h('button',{type:'button',class:'hcBack',onclick:hcBack,hidden:stage==='grade'},'← 뒤로');
    const context=[grade===null?'':grade+'학년',subject,publisher].filter(Boolean).join('  ·  ');
    picker.replaceChildren(back,h('div',{class:'hcKicker'},'HOJA · CARTRIDGE SELECTION'),h('h3',{class:'hcTitle'},titles[stage]),h('div',{class:'hcContext'},context||'공용 카트리지'));
    const cards=[];
    const rows=UNITS.filter(u=>u.grade===grade);
    if(stage==='grade'){
      for(const g of unique(UNITS.map(u=>u.grade)).sort((a,b)=>a-b))cards.push(hcItem(g+'학년','','',()=>{grade=g;subject=null;publisher=null;stage='subject';refreshPicker();},{grade:true,pick:'grade',value:String(g)}));
    }else if(stage==='subject'){
      for(const s of unique(rows.map(u=>u.subject)).sort((a,b)=>a.localeCompare(b,'ko'))){
        cards.push(hcItem(s,rows.filter(u=>u.subject===s).length+'개 카트리지',s,()=>{subject=s;publisher=null;stage=s==='영어'?'publisher':'cartridge';refreshPicker();},{pick:'subject',value:s}));
      }
    }else if(stage==='publisher'){
      const english=rows.filter(u=>u.subject==='영어');
      for(const p of unique(english.map(u=>u.publisher)).sort((a,b)=>a.localeCompare(b,'ko'))){
        const parts=String(p).match(/^(.+?)\((.+)\)$/);
        cards.push(hcItem(parts?.[1]||p,english.filter(u=>u.publisher===p).length+'개 카트리지','영어',()=>{publisher=p;stage='cartridge';refreshPicker();},{publisher:true,author:parts?.[2]||'',pick:'publisher',value:p,fullLabel:p}));
      }
    }else{
      const visible=rows.filter(u=>u.subject===subject&&(subject!=='영어'||u.publisher===publisher)).sort((a,b)=>a.unit-b.unit||a.subunit-b.subunit||a.label.localeCompare(b.label,'ko'));
      visible.forEach((u,i)=>{
        const name=u.number+'. '+u.label,checked=selected.has(u.name);
        const b=hcItem(name,checked?'✓ 선택됨':'PAK '+String(i+1).padStart(2,'0'),subject,()=>hcToggle(u),{unit:true,selected:checked,pick:'unit',value:u.id,fullLabel:name});
        const info=h('button',{type:'button',class:'hcInfoBtn','aria-label':name+' · 카트리지 정보',title:'카트리지 정보',onclick:e=>openCartridgeInfo(u,e.currentTarget)},'ⓘ');
        cards.push(h('div',{class:'hcPakWrap','data-cartridge-id':u.id},b,info));
      });
    }
    unitBox.dataset.count=String(cards.length);
    unitBox.style.setProperty('--hc-cols',String(cards.length>5?Math.ceil(cards.length/2):Math.max(1,cards.length)));
    unitBox.replaceChildren(...(cards.length?cards:[h('p',{},'선택할 수 있는 카트리지가 없습니다.')]));
    const chips=h('div',{class:'hcSelectedChips'});
    const chosenRows=UNITS.filter(u=>selected.has(u.name));
    for(const u of chosenRows){
      const full=[u.grade+'학년',u.subject,u.publisher,u.number+'. '+u.label].filter(Boolean).join(' ');
      chips.append(h('button',{type:'button',class:'hcChip','data-remove-unit':u.id,title:full+' · 선택 해제','aria-label':full+' 선택 해제',onclick:()=>{selected.delete(u.name);refreshPicker();}},h('span',{},full),h('b',{'aria-hidden':'true'},'×')));
    }
    if(!chosenRows.length)chips.append(h('span',{class:'hcEmpty'},'선택한 카트리지가 여기에 표시됩니다.'));
    selectionTray.dataset.limit=String(selected.size>=5);
    selectionTray.replaceChildren(h('div',{class:'hcSelectionHeading'},h('strong',{},'선택 '+selected.size+'/5'),h('span',{},'여러 학년·과목에서 최대 5개')),chips,
      h('div',{class:'hcFoot'},h('button',{type:'button',class:'hcAction',disabled:!selected.size,onclick:()=>{minutes.focus();minutes.scrollIntoView({block:'nearest'});say('선택한 카트리지 '+selected.size+'개 · 게임 설정을 확인하세요.');}},'선택 완료 ('+selected.size+'/5)')));
    requestAnimationFrame(fitCartridgeNames);
  }
  window.addEventListener('resize',()=>requestAnimationFrame(fitCartridgeNames),{passive:true});
  document.fonts?.ready.then(fitCartridgeNames);
