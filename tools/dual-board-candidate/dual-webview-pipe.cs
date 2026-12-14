using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Text;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using Microsoft.Web.WebView2.Core;

// Candidate-only host adapter. Pairing must be invoked by native teacher UI,
// never by an arbitrary WebView message. No socket or credential in the DOM.
internal sealed class HojaNativePipe : IDisposable {
 readonly CoreWebView2 core; readonly Func<string,bool> boardDocument;
 readonly JavaScriptSerializer json=new JavaScriptSerializer{MaxJsonLength=131072,RecursionLimit=16};
 readonly string exe,profile; readonly Action<string> trace; Process child; bool busy,disposed,pairWaiting; long seq,epoch;
 public HojaNativePipe(CoreWebView2 c,Func<string,bool> allowed,string executable,string nativeProfile,Action<string> diagnostic=null) {
  core=c;boardDocument=allowed;trace=diagnostic??(x=>{});exe=Path.GetFullPath(executable);profile=Path.GetFullPath(nativeProfile).TrimEnd(Path.DirectorySeparatorChar);
  if(profile.Contains("\"")||!File.Exists(exe))throw new InvalidOperationException("native candidate missing");
  core.NavigationStarting+=OnNavigation;core.WebMessageReceived+=OnMessage;
 }
 void OnNavigation(object sender,CoreWebView2NavigationStartingEventArgs e){epoch++;}
 bool Own(string source){return !disposed&&boardDocument(source)&&boardDocument(core.Source);}
 static bool Keys(Dictionary<string,object> d,params string[] keys){if(d==null||d.Count!=keys.Length)return false;foreach(string key in keys)if(!d.ContainsKey(key))return false;return true;}
 static bool Hex(object o,int n){string s=o as string;if(s==null||s.Length!=n)return false;foreach(char c in s)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 static bool Int(object o,int min,int max){return o is int&&(int)o>=min&&(int)o<=max;}
 static bool LinkedRoster(Dictionary<string,object> a,string game,int maxSeats){
  if(!Keys(a,"game","seats","durationMs","roster")||!Object.Equals(a["game"],game)||!Int(a["seats"],2,maxSeats)||!Int(a["durationMs"],10000,300000))return false;
  if(game=="air-hockey"&&((int)a["seats"]%2!=0||(int)a["durationMs"]!=90000))return false;
  var r=a["roster"] as Dictionary<string,object>;if(!Keys(r,"classId","students"))return false;
  var cls=r["classId"] as string;if(String.IsNullOrEmpty(cls)||cls.Length>64)return false;foreach(char c in cls)if(!((c>='0'&&c<='9')||(c>='a'&&c<='z')||(c>='A'&&c<='Z')||c=='-'||c=='_'))return false;
  var rows=r["students"] as System.Collections.IList;if(rows==null||rows.Count!=(int)a["seats"])return false;
  var seen=new HashSet<int>();foreach(object row in rows){var v=row as Dictionary<string,object>;if(!Keys(v,"number","name")||!Int(v["number"],1,150)||!seen.Add((int)v["number"]))return false;var n=v["name"] as string;if(String.IsNullOrWhiteSpace(n)||n.Length>64||n!=n.Trim())return false;foreach(char c in n)if(Char.IsControl(c))return false;}
  return true;
 }
 static bool Allowed(string op,Dictionary<string,object> a){
  switch(op){
   case "identity":case "current":case "retry":case "recover":return Keys(a);
   case "open-linked":return LinkedRoster(a,"puzzle-bubble",22)||LinkedRoster(a,"air-hockey",22);
#if NATIVE_EMBEDDED_BROKER
   case "open":return Keys(a,"game","seats","durationMs")&&Int(a["seats"],2,22)&&Int(a["durationMs"],10000,300000)&&(Object.Equals(a["game"],"puzzle-bubble")||(Object.Equals(a["game"],"air-hockey")&&(int)a["seats"]%2==0&&(int)a["durationMs"]==90000));
#else
   case "open":return (Keys(a,"seats","durationMs")&&Int(a["seats"],2,150)&&Int(a["durationMs"],10000,300000))||(Keys(a,"game","seats","durationMs")&&((Object.Equals(a["game"],"infinite-stairs")&&Int(a["seats"],2,30)&&Int(a["durationMs"],40000,40000))||(Object.Equals(a["game"],"fish-bread")&&(Int(a["seats"],2,2)||Int(a["seats"],4,4))&&Int(a["durationMs"],120000,120000))||(Object.Equals(a["game"],"dance")&&Int(a["seats"],2,2)&&Int(a["durationMs"],63000,63000))));
#endif
   case "setup":case "ready":case "start":return Keys(a,"roomId")&&Hex(a["roomId"],48);
   case "confirm-result-review":return Keys(a,"roomId","resultId","p5Boot")&&Hex(a["roomId"],48)&&Hex(a["p5Boot"],48)&&a["resultId"] is string&&((string)a["resultId"]).Length==50&&((string)a["resultId"]).EndsWith("-1",StringComparison.Ordinal)&&Hex(((string)a["resultId"]).Substring(0,48),48);
   case "invitation":return Keys(a,"roomId","p5Boot")&&Hex(a["roomId"],48)&&Hex(a["p5Boot"],48);
   default:return false;
  }
 }
 void Start(){
  if(child!=null&&!child.HasExited)return;
  Stop();
#if NATIVE_EMBEDDED_BROKER
  HojaEmbeddedBroker.Verify(exe);
#endif
  var pi=new ProcessStartInfo{FileName=exe,Arguments="--profile \""+profile+"\"",UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,StandardOutputEncoding=new UTF8Encoding(false,true),StandardErrorEncoding=new UTF8Encoding(false,true)};
  child=Process.Start(pi);if(child==null)throw new InvalidOperationException("native unavailable");
  child.ErrorDataReceived+=(s,e)=>{if(e.Data!=null){switch(e.Data){case "NATIVE_BOARD_UNAVAILABLE PROFILE_ARGUMENT":case "NATIVE_BOARD_UNAVAILABLE PROFILE_LOCK":case "NATIVE_BOARD_UNAVAILABLE PROFILE_OPEN":case "NATIVE_BOARD_UNAVAILABLE PIPE_FRAME":trace(e.Data);break;default:trace("child stderr received");break;}}};child.BeginErrorReadLine();seq=0;trace("child started");
 }
 void Stop(){var p=child;child=null;if(p==null)return;try{p.StandardInput.Close();if(!p.WaitForExit(200))p.Kill();}catch{}finally{p.Dispose();}}
 async Task<Dictionary<string,object>> Send(string op,Dictionary<string,object> args){
  Start();long id=++seq;var p=child;
  try{
   // Explicit UTF-8 without BOM; console code page is not a pipe protocol.
   byte[] frame=new UTF8Encoding(false,true).GetBytes(json.Serialize(new{ id=id,op=op,args=args })+"\n");
   await p.StandardInput.BaseStream.WriteAsync(frame,0,frame.Length);await p.StandardInput.BaseStream.FlushAsync();trace("frame sent");
   var read=p.StandardOutput.ReadLineAsync();if(await Task.WhenAny(read,Task.Delay(42000))!=read)throw new TimeoutException();
   var raw=await read;trace(raw==null?"child EOF":"child reply received");if(raw==null||raw.Length>131072)throw new InvalidOperationException("invalid response");
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;if(d==null||!d.ContainsKey("id")||Convert.ToInt64(d["id"])!=id||!d.ContainsKey("ok")||!(d["ok"] is bool))throw new InvalidOperationException("invalid response");return d;
  }catch(Exception e){trace("pipe error "+e.GetType().Name);Stop();throw;}
 }
 void Reply(long id,bool ok,object data){if(disposed)return;core.PostWebMessageAsJson(json.Serialize(new{kind="hoja-native-reply",id=id,ok=ok,data=data}));}
 async void OnMessage(object sender,CoreWebView2WebMessageReceivedEventArgs e){
  trace("web message received");if(!Own(e.Source)){trace("document denied");return;}long id=0;Dictionary<string,object> a;string op;
  try{
   string raw=e.TryGetWebMessageAsString();if(raw.Length>49152)return;
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;
   if(!Keys(d,"kind","id","op","args")||!Object.Equals(d["kind"],"hoja-native-request")||!(d["id"] is int||d["id"] is long)){trace("invalid envelope");return;}
   id=Convert.ToInt64(d["id"]);if(id<1||id>9007199254740991L)return;
   op=d["op"] as string;a=d["args"] as Dictionary<string,object>;if(raw.Length>8192&&op!="open-linked")return;
  }catch(Exception ex){trace("web parse error "+ex.GetType().Name);return;}
  if(busy||pairWaiting||!Allowed(op,a)){trace("operation denied");Reply(id,false,null);return;}
  busy=true;long fence=epoch;string source=e.Source;bool ok=false;object data=null;
  try{
   if(op=="confirm-result-review"){
    var clock=Stopwatch.StartNew();
    var decision=System.Windows.Forms.DialogResult.No;
#if HOJA_REVIEW_E2E
    if(Environment.GetEnvironmentVariable("GITHUB_ACTIONS")!="true")throw new InvalidOperationException("CI only");
    string fixture=Environment.GetEnvironmentVariable("HOJA_CI_REAL_HOST_INFO");
    if(String.IsNullOrEmpty(fixture)||!File.Exists(fixture+".review-decision"))throw new InvalidOperationException("missing CI decision");
    string choice=File.ReadAllText(fixture+".review-decision");File.Delete(fixture+".review-decision");
    if(choice=="yes")decision=System.Windows.Forms.DialogResult.Yes;else if(choice!="no")throw new InvalidOperationException("invalid CI decision");
#else
    decision=System.Windows.Forms.MessageBox.Show("현재 경기의 최종 결과를 확인했습니까?\n확인 기록만 저장합니다. 학생 정보는 삭제하지 않습니다.","경기 결과 확인",System.Windows.Forms.MessageBoxButtons.YesNo,System.Windows.Forms.MessageBoxIcon.Question,System.Windows.Forms.MessageBoxDefaultButton.Button2);
#endif
    if(decision!=System.Windows.Forms.DialogResult.Yes||clock.ElapsedMilliseconds>30000||fence!=epoch||!Own(source))throw new InvalidOperationException("review cancelled or expired");
   }
   var d=await Send(op,a);ok=(bool)d["ok"];if(ok)d.TryGetValue("data",out data);
  }
  catch(Exception ex){trace("operation error "+ex.GetType().Name);}
  finally{busy=false;}
  if(fence==epoch&&Own(source)){try{Reply(id,ok,data);trace(ok?"web reply success":"web reply rejected");}catch(Exception ex){trace("web reply error "+ex.GetType().Name);}}else trace("navigation fence denied reply");
 }
 // Native pairing has priority over a single in-flight page read. Never retry
 // a mutation or overlap pipe frames; reject new web operations while waiting.
 async Task EnterPair(){
  if(disposed||pairWaiting)throw new InvalidOperationException("native pairing unavailable");
  pairWaiting=true;
  try{
   var clock=Stopwatch.StartNew();
   while(busy&&!disposed&&clock.ElapsedMilliseconds<45000)await Task.Delay(20);
   if(disposed||busy)throw new InvalidOperationException("native busy");
   busy=true;
  }catch{pairWaiting=false;throw;}
 }
 void LeavePair(){busy=false;pairWaiting=false;}
 // These methods are callable only by the native teacher UI, not the page.
 public async Task<object> PairRequest(string endpoint,string pin,string code){
  await EnterPair();
  try{var d=await Send("pair-request",new Dictionary<string,object>{{"endpoint",endpoint},{"pin",pin},{"code",code}});if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");return d["data"];}finally{LeavePair();}
 }
 public async Task PairClaim(){
  await EnterPair();
  try{var d=await Send("pair-claim",new Dictionary<string,object>());if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");}finally{LeavePair();}
  if(Own(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event('hoja-native-paired'))");
 }
 public void Dispose(){if(disposed)return;disposed=true;epoch++;core.NavigationStarting-=OnNavigation;core.WebMessageReceived-=OnMessage;Stop();}
}
