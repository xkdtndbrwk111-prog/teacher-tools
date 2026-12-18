  // Read-only pool status; bridge must be provided by an authenticated board host.
  const poolText=h('p',{class:'hint',role:'status'},'서버풀 연결 전');
  const poolRefresh=h('button',{type:'button',class:'sub',onclick:async()=>{
    const source=window.HojaServerpoolCandidate;
    if(!source||typeof source.readStatus!=='function'){poolText.textContent='서버풀 상태 연결 전';return;}
    try{
      const data=await source.readStatus();
      if(!data||!Array.isArray(data.servers))throw new Error('invalid status');
      poolText.textContent=data.servers.length?data.servers.map(s=>{
        const state=({authenticated:'인증됨',offline:'연결 끊김',enrolled:'등록됨',revoked:'사용 중지'})[s.status]||'상태 미확인';
        const free=Number.isInteger(s.available)&&s.available>=0?`가용 ${s.available}석`:'가용 인원 미검증';
        return `${s.id} · ${state} · ${free}`;
      }).join(' / '):'등록된 시험 서버가 없습니다.';
    }catch{poolText.textContent='서버풀 상태를 불러올 수 없습니다.';}
  }},'서버풀 상태 확인');
  const poolSection=h('section',{class:'pool-status'},h('h3',{},'서버풀 상태 (시험판)'),poolText,poolRefresh);
  const settingsBox=h('section',{class:'settings-box',hidden:true},h('h3',{},'교사용 서버폰 연결'),pairBox,poolSection);
  settingsToggle.setAttribute('aria-expanded','false');
