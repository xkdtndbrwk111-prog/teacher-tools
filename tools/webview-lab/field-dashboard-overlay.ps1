param([Parameter(Mandatory=$true)][string]$Dashboard)
$ErrorActionPreference='Stop'
$utf8=[Text.UTF8Encoding]::new($false)
$d=[IO.File]::ReadAllText($Dashboard)
function Replace-Exact([string]$old,[string]$new){
 if(([regex]::Matches($script:d,[regex]::Escape($old))).Count -ne 1){throw ('Field overlay anchor mismatch: '+$old.Substring(0,[Math]::Min(90,$old.Length)))}
 $script:d=$script:d.Replace($old,$new)
}
Replace-Exact 'document.body.append(dialog);
const stage=$(''ttMediaStage'')' 'document.body.append(dialog);
// Field candidate: pause decorative work only while a media playback panel is open.
window.ttMediaFocusActive=()=>dialog.open&&dialog.classList.contains(''mm-playing'');
const focusStyle=document.createElement(''style'');focusStyle.textContent=`
body:has(> #ttMediaDialog[open].mm-playing) #ttBackdrop,
body:has(> #ttMediaDialog[open].mm-playing) #ttBackdropParticles,
body:has(> #ttMediaDialog[open].mm-playing) #ttPhotoParticles{visibility:hidden!important}
body:has(> #ttMediaDialog[open].mm-playing) main.grid *{animation-play-state:paused!important}
#ttMediaDialog[open].mm-playing{backdrop-filter:none!important;-webkit-backdrop-filter:none!important}
#ttMediaDialog[open].mm-playing::backdrop{background:#111!important;backdrop-filter:none!important;-webkit-backdrop-filter:none!important}
`;document.head.append(focusStyle);
const stage=$(''ttMediaStage'')'
Replace-Exact 'if(!cloudVisible||document.hidden||calm.matches)return;' 'if(!cloudVisible||document.hidden||calm.matches||window.ttMediaFocusActive?.())return;'
Replace-Exact 'if(document.hidden||!S.enabled||!S.particles||calm.matches||failed){' 'if(window.ttMediaFocusActive?.()){last=ts;return;}
  if(document.hidden||!S.enabled||!S.particles||calm.matches||failed){'
Replace-Exact 'requestAnimationFrame(tick);
  if((devicePixelRatio||1)!==DPR)' 'requestAnimationFrame(tick);
  if(window.ttMediaFocusActive?.()){tick.last=now;return;}
  if((devicePixelRatio||1)!==DPR)'
Replace-Exact 'requestAnimationFrame(loop);
  if(document.hidden)return;
  const dt=Math.min(.1,(now-lastT)/1000);' 'requestAnimationFrame(loop);
  if(document.hidden||window.ttMediaFocusActive?.()){lastT=now;return;}
  const dt=Math.min(.1,(now-lastT)/1000);'
Replace-Exact 'const foregroundLoading=Object.create(null),foregroundFailed=Object.create(null);' 'const foregroundLoading=Object.create(null),foregroundFailed=Object.create(null),foregroundRetries=Object.create(null);'
Replace-Exact 'delete foregroundLoading[season];syncBackground();
  }).catch(err=>{foregroundFailed[season]=err.message||''계절 배경 파일 오류'';delete foregroundLoading[season];syncBackground()});' 'delete foregroundLoading[season];delete foregroundFailed[season];delete foregroundRetries[season];syncBackground();
  }).catch(err=>{foregroundFailed[season]=err.message||''계절 배경 파일 오류'';delete foregroundLoading[season];syncBackground();const tries=(foregroundRetries[season]||0)+1;foregroundRetries[season]=tries;if(tries<=3)setTimeout(()=>{delete foregroundFailed[season];if(S.enabled&&activeSeason()===season)syncBackground()},[30000,120000,600000][tries-1])});'
Replace-Exact 'for(const k of [''sky'',''far'',''near''])cloudAssets[k]=null;cloudAssets.foreground={};' 'for(const k of [''sky'',''far'',''near''])cloudAssets[k]=null;'
Replace-Exact 'if(!cloudsReady||!cloudVisible)return;
  const season=activeSeason(),sc=sceneCtx,frame=windFrame();' 'if(!cloudVisible||window.ttMediaFocusActive?.())return;
  const season=activeSeason(),sc=sceneCtx;
  if(!cloudAssets.foreground[season])return;
  if(!cloudsReady){sc.fillStyle=''#182434'';sc.fillRect(0,0,768,256);sc.drawImage(cloudAssets.foreground[season],0,0);return;}
  const frame=windFrame();'
Replace-Exact 'const shouldShow=!!(museum&&cloudsReady&&cloudAssets.foreground[season]);' 'const shouldShow=!!(museum&&cloudAssets.foreground[season]);'
Replace-Exact 'lastOpenError=''Windows 재생기 시작 실패''+(data.reason?'' (''+String(data.reason).slice(0,48)+'')'':'''');' 'lastOpenError=''Windows 재생기 시작 실패''+(data.reason?'' (''+String(data.reason).slice(0,48)+'')'':'''')+(/^(WIN32_[0-9]+|HRESULT_[0-9A-F]{8})$/.test(data.diagnostic||'''')?'' [''+data.diagnostic+'']'':'''');'
Replace-Exact 'detail.textContent=(match?diagnoses[match[1]]+'' (''+match[1]+'')'':errorCode);' 'detail.textContent=(match?diagnoses[match[1]]+'' (''+match[1]+'')''+(errorCode.match(/\[(?:WIN32_[0-9]+|HRESULT_[0-9A-F]{8})\]/)?.[0]||''''):errorCode);'
[IO.File]::WriteAllText($Dashboard,$d,$utf8)
Write-Host 'PASS field dashboard overlay: scene recovery, media focus and reader diagnostics'
