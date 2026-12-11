  // Candidate only: existing v1 commands and storage remain untouched.
  const stageLabel=h('span',{class:'stage-label',role:'status'});
  const settingsToggle=h('button',{type:'button',class:'sub',onclick:()=>{settingsBox.hidden=!settingsBox.hidden;settingsToggle.setAttribute('aria-expanded',String(!settingsBox.hidden));}},'서버폰 설정');
  const settingsBox=h('section',{class:'settings-box',hidden:true},h('h3',{},'교사용 서버폰 연결'),pairBox);
  settingsToggle.setAttribute('aria-expanded','false');
  const previous=h('button',{type:'button',class:'sub',onclick:()=>showBoard()},'지난 결과 보기');
  const setupView=h('div',{class:'stage-view setup-view','data-view':'setup'},
    h('section',{class:'setup-main'},h('h3',{},'단원 선택'),h('p',{class:'hint'},'학년과 과목을 선택하세요. 최대 5개 단원.'),picker,unitBox),
    h('section',{class:'setup-side'},h('h3',{},'게임 설정'),h('div',{class:'field-label'},'수업 시간 (분)'),minutes,h('div',{class:'field-label'},'최대 인원'),capacity,h('p',{class:'hint'},'게임 개설 후 학생 입장 QR이 표시됩니다.'),h('div',{class:'row'},bOpen),h('div',{class:'row'},previous)));
  const lobbyCanvas=h('canvas',{'aria-label':'학생 입장 QR'});
  const lobbyQr=h('section',{class:'lobby-qr'},h('h3',{},'학생 입장'),lobbyCanvas,h('p',{class:'hint'},'카메라로 QR을 찍고 자신의 번호를 선택하세요.'));
  const preparingHint=h('p',{class:'hint'},'서버폰의 응답을 기다리고 있어요. 연결이 끊겼다면 회차 상태를 확인하세요.');
  const activeControls=h('div',{class:'row control-row'},bStart,bPause,bResume,bPlus,bMinus,bAdm,bQr,bCancel,bEnd);
  const activeView=h('div',{class:'stage-view active-view','data-view':'active'},
    h('section',{class:'clock-card'},phaseText,clock,preparingHint,activeControls),lobbyQr);
  const resultWaiting=h('p',{class:'hint'},'학생 결과를 모으고 원장에 저장하는 중이에요. 저장 확인 후 회차를 닫아 주세요.');
  const resultView=h('div',{class:'stage-view result-view','data-view':'result'},h('section',{},h('h3',{},'최종 결과'),resultWaiting,resultsBox,h('div',{class:'row result-actions'},bBoard,bClose)));
  const panel = h('div',{id:'hojaCs'},
    h('div',{class:'top'},h('h2',{},'호자게임 1.5'),stageLabel,conn,bSync,settingsToggle,h('button',{type:'button',class:'sub',onclick:()=>panel.classList.remove('on')},'닫기')),
    h('div',{class:'notice-line',role:'status'},msg),
    h('div',{class:'body phase-body'},settingsBox,setupView,activeView,resultView));
  let layoutPhase=undefined,qrValue='';
  function updateStageView(p){
    const stage=!p?'setup':p==='ending'||p==='ended'?'result':'active';
    setupView.hidden=stage!=='setup';activeView.hidden=stage!=='active';resultView.hidden=stage!=='result';
    panel.dataset.stage=stage;panel.dataset.phase=p||'idle';
    stageLabel.textContent=({setup:'01 준비',active:p==='preparing'?'02 개설 중':p==='lobby'?'02 입장 대기':p==='paused'?'03 일시정지':'03 게임 진행',result:'04 결과'})[stage];
    settingsToggle.hidden=stage!=='setup';if(stage!=='setup'){settingsBox.hidden=true;settingsToggle.setAttribute('aria-expanded','false');}
    else if(layoutPhase!==p&&!pair){settingsBox.hidden=false;settingsToggle.setAttribute('aria-expanded','true');}
    bSync.hidden=!p;previous.hidden=!results;
    const lobby=p==='lobby',play=p==='running'||p==='paused';
    lobbyQr.hidden=!lobby||!round?.studentUrl;
    if(!lobbyQr.hidden&&qrValue!==round.studentUrl){qrValue=drawQr(lobbyCanvas,round.studentUrl,7)?round.studentUrl:'';}
    if(layoutPhase!==p&&(!p||['running','paused','ending','ended'].includes(p)))sq.classList.remove('on');
    preparingHint.hidden=p!=='preparing';
    bStart.hidden=!lobby;bPause.hidden=p!=='running';bResume.hidden=p!=='paused';
    bPlus.hidden=bMinus.hidden=bAdm.hidden=!(lobby||play);bQr.hidden=!(lobby||play);
    bCancel.hidden=!lobby;bEnd.hidden=!play;
    resultWaiting.hidden=!!results&&p==='ended';bBoard.hidden=!results;bClose.hidden=p!=='ended'&&!(p==='ending'&&results);
    layoutPhase=p;
  }
