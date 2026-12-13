using System;
using System.IO;
using System.Collections.Generic;
using System.Web.Script.Serialization;
using System.Threading.Tasks;
using System.Windows.Forms;
using Microsoft.Web.WebView2.Core;
using Microsoft.Web.WebView2.WinForms;
internal sealed class NativePipeSmoke:Form{
 readonly WebView2 web=new WebView2();readonly string root,exe,profile,fixture;HojaNativePipe pipe;int result=1;
 NativePipeSmoke(string[] a){root=a[0];exe=a[1];profile=a[2];fixture=a.Length==4?a[3]:null;web.Dock=DockStyle.Fill;Controls.Add(web);Width=1000;Height=700;Shown+=async(s,e)=>{try{await Run();result=0;}catch(Exception x){Console.Error.WriteLine(x);result=1;}finally{Close();}};FormClosed+=(s,e)=>{if(pipe!=null)pipe.Dispose();};}
 async Task Run(){
  if(!HojaNativePairDialog.Valid("192.168.1.2:28864",new string('a',64),"12345678")||HojaNativePairDialog.Valid("127.0.0.1:28864",new string('a',64),"12345678")||HojaNativePairDialog.Valid("192.168.1.2:28864",new string('a',64),"1234abcd"))throw new Exception("native pairing validation");
  var env=await CoreWebView2Environment.CreateAsync(null,Path.Combine(profile,"webview"));await web.EnsureCoreWebView2Async(env);var c=web.CoreWebView2;
  c.SetVirtualHostNameToFolderMapping("board.test",root,CoreWebView2HostResourceAccessKind.DenyCors);
  pipe=new HojaNativePipe(c,s=>s=="https://board.test/index.html"||fixture!=null&&s=="https://board.test/pair.html",exe,Path.Combine(profile,"broker"),x=>Console.WriteLine("PIPE "+x));
  var nav=new TaskCompletionSource<bool>();c.NavigationCompleted+=(s,e)=>nav.TrySetResult(e.IsSuccess);
  c.Navigate("https://board.test/index.html");if(await Task.WhenAny(nav.Task,Task.Delay(15000))!=nav.Task||!nav.Task.Result)throw new Exception("navigation failed");
  var js=await c.ExecuteScriptAsync(@"(()=>{window.testResults=[];let id=0;chrome.webview.addEventListener('message',e=>window.testResults.push(e.data));window.send=(op,args)=>chrome.webview.postMessage(JSON.stringify({kind:'hoja-native-request',id:++id,op,args}));window.send('identity',{});return true;})()");
  if(js!="true")throw new Exception("test script initialization failed: "+js);
  await Wait(c,"testResults.length===1&&testResults[0].ok===true&&testResults[0].data.paired===false");
  await c.ExecuteScriptAsync("send('pair-request',{endpoint:'192.168.1.2:28864',pin:'x',code:'12345678'});");
  await Wait(c,"testResults.length===2&&testResults[1].ok===false");
  await c.ExecuteScriptAsync("send('current',{});");
  await Wait(c,"testResults.length===3&&testResults[2].ok===false");
  var wrong=new TaskCompletionSource<bool>();c.NavigationCompleted+=(sender,e)=>wrong.TrySetResult(e.IsSuccess);
  c.Navigate("https://board.test/other.html");if(await Task.WhenAny(wrong.Task,Task.Delay(15000))!=wrong.Task||!wrong.Task.Result)throw new Exception("wrong-document navigation failed");
  await c.ExecuteScriptAsync("window.wrongReplies=[];chrome.webview.addEventListener('message',e=>wrongReplies.push(e.data));chrome.webview.postMessage(JSON.stringify({kind:'hoja-native-request',id:1,op:'identity',args:{}}));");
  await Task.Delay(1000);if(await c.ExecuteScriptAsync("wrongReplies.length===0")!="true")throw new Exception("wrong document got native reply");
  Console.WriteLine("PASS actual WebView2 trusted top document to real Windows broker private pipe; no web pairing or wrong-document access");
  if(fixture!=null)await Paired(c);
 }
 async Task Paired(CoreWebView2 c){
  var nav=new TaskCompletionSource<bool>();c.NavigationCompleted+=(sender,e)=>nav.TrySetResult(e.IsSuccess);
  c.Navigate("https://board.test/pair.html");if(await Task.WhenAny(nav.Task,Task.Delay(15000))!=nav.Task||!nav.Task.Result)throw new Exception("pair page navigation");
  await Task.Delay(800);
  var f=new JavaScriptSerializer().Deserialize<Dictionary<string,string>>(File.ReadAllText(fixture));
  await pipe.PairRequest(f["endpoint"],f["pin"],f["code"]);
  bool denied=false;try{await pipe.PairClaim();}catch(InvalidOperationException){denied=true;}if(!denied)throw new Exception("claim before approval accepted");
  File.WriteAllText(fixture+".approved","yes");await pipe.PairClaim();
  await Wait(c,"!!window.HojaMultigameTransport?.roomWorkspace");
  await c.ExecuteScriptAsync(@"(async()=>{const a=window.HojaMultigameTransport.roomWorkspace,b=a.board;let v=await a.current(b);if(v.room!==null)throw Error('initial');await a.open(b,{game:'puzzle-bubble',scope:'private',mode:'individual',format:'normal',rounds:1,expected:25,durationSec:90});v=await a.current(b);if(v.room.nativePhase!=='reserved')throw Error('open');const id=v.room.id;await a.setup(b,id);v=await a.current(b);if(v.room.nativePhase!=='waiting'||v.room.joined!==2||v.room.rosterKnown!==false)throw Error('setup');let inv=await a.invitation(b,id);if(!inv.url.includes('/#entry='))throw Error('invite');await a.ready(b,id);v=await a.current(b);if(!v.room.canStart)throw Error('ready');await a.start(b,id);v=await a.current(b);if(v.room.phase!=='playing'||!v.room.rosterKnown||v.room.remainingSec!==87||v.room.classes[0].players.length!==2||v.room.classes[0].players[1].status!=='out'||v.room.classes[0].players[0].score!==12)throw Error('start/live roster');inv=await a.invitation(b,id);if(!inv.url.includes('/#entry='))throw Error('rejoin');window.pairedSmoke='pass';})().catch(e=>{window.pairedSmoke='fail';console.error(e.message)})");
  await Wait(c,"window.pairedSmoke==='pass'");
  Console.WriteLine("PASS actual WebView2 bootstrap, native pairing, DPAPI broker and room commands against isolated TLS wire fixture (not real P5)");
 }
 async Task Wait(CoreWebView2 c,string exp){for(int n=0;n<100;n++){if(await c.ExecuteScriptAsync(exp)=="true")return;await Task.Delay(100);}Console.WriteLine("SMOKE replies "+await c.ExecuteScriptAsync("JSON.stringify((window.testResults||[]).map(x=>({kind:x.kind,id:x.id,ok:x.ok,paired:x.data?.paired})))"));throw new Exception("assertion: "+exp);}
 [STAThread]static int Main(string[] args){if(args.Length!=3&&args.Length!=4)return 2;Application.EnableVisualStyles();var f=new NativePipeSmoke(args);Application.Run(f);return f.result;}
}
