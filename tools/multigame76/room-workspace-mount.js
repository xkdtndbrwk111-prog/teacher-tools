/* Wire the common workspace to the existing 76 chooser. No demo transport in native candidate. */
(function(root){"use strict";
const doc=root.document,chooser=doc.getElementById("hojaGameChooser"),W=root.HojaRoomWorkspace;
if(!chooser||!W)return;
const style=doc.createElement("style");style.textContent=W.css+"\n#hojaGameChooser .hoja-room-workspace{flex:1;overflow:auto}#hojaGameChooser.hoja-room-active>.hoja-mode-close{flex:none}";doc.head.append(style);
const panel=doc.createElement("section");panel.className="hoja-room-workspace";panel.hidden=true;chooser.insertBefore(panel,chooser.lastElementChild);
const open=doc.getElementById("hojaMultiOpen");let controller=null,api=null,board=null,legacy=false,visible=false,unsub=null,noticeTimer=null;
const notice=doc.createElement("button");notice.type="button";notice.hidden=true;notice.textContent="멀티게임 공개방";notice.style.cssText="position:fixed;right:24px;top:78px;z-index:9999;max-width:min(80vw,420px);padding:14px 18px;border-radius:12px;background:#365984;color:white;border:1px solid #a8c9f5;box-shadow:0 6px 24px #0005";doc.body.append(notice);
notice.onclick=()=>{notice.hidden=true;open?.click();};
function notify(room){if(chooser.open)return;notice.textContent=room.hostLabel+" · "+W.GAMES.find(g=>g[0]===room.game)?.[1]+" 공개방 열림";notice.hidden=false;clearTimeout(noticeTimer);noticeTimer=setTimeout(()=>notice.hidden=true,12000);}
function bind(){const next=root.HojaMultigameTransport?.roomWorkspace,identity=next?.board;if(next===api&&identity===board&&controller)return;controller?.dispose();unsub?.();api=next;board=identity;controller=W.mount(panel,{transport:api,board,onLegacy(){legacy=true;panel.hidden=true;chooser.classList.remove("hoja-room-active");},onNotify:notify});
 // Discovery while chooser is closed is transport-owned; only normalized public waiting rooms.
 if(api?.subscribe&&board)unsub=api.subscribe(()=>{if(!chooser.open)void controller.refresh();});
}
function sync(){if(chooser.open){if(!visible){visible=true;legacy=false;notice.hidden=true;bind();panel.hidden=false;chooser.classList.add("hoja-room-active");void controller.refresh();}}else if(visible){visible=false;panel.hidden=true;chooser.classList.remove("hoja-room-active");}}
new MutationObserver(sync).observe(chooser,{attributes:true,attributeFilter:["open"]});
chooser.addEventListener("close",sync);bind();sync();
 // The LAN adapter may be installed after document load; use event, not a fake connection.
 root.addEventListener("hoja-room-transport-ready",()=>{bind();if(chooser.open&&!legacy)void controller.refresh();});
})(window);
