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
 readonly string exe,profile; readonly Action<string> trace; readonly bool dualTrial; readonly Action<string> verifyTrial; Process child; bool busy,disposed; long seq,epoch;
 public HojaNativePipe(CoreWebView2 c,Func<string,bool> allowed,string executable,string nativeProfile,Action<string> diagnostic=null,bool dualTrial=false,Action<string> verifyTrial=null) {
  this.dualTrial=dualTrial;this.verifyTrial=verifyTrial;if(dualTrial&&verifyTrial==null)throw new InvalidOperationException("dual trial verifier required");
  core=c;boardDocument=allowed;trace=diagnostic??(x=>{});exe=Path.GetFullPath(executable);profile=Path.GetFullPath(nativeProfile).TrimEnd(Path.DirectorySeparatorChar);
  if(profile.Contains("\"")||!File.Exists(exe))throw new InvalidOperationException("native candidate missing");
  core.NavigationStarting+=OnNavigation;core.WebMessageReceived+=OnMessage;
 }
 void OnNavigation(object sender,CoreWebView2NavigationStartingEventArgs e){epoch++;}
 bool Own(string source){return !disposed&&boardDocument(source)&&boardDocument(core.Source);}
 static bool Keys(Dictionary<string,object> d,params string[] keys){if(d==null||d.Count!=keys.Length)return false;foreach(string key in keys)if(!d.ContainsKey(key))return false;return true;}
 static bool Hex(object o,int n){string s=o as string;if(s==null||s.Length!=n)return false;foreach(char c in s)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 static bool Int(object o,int min,int max){return o is int&&(int)o>=min&&(int)o<=max;}
 static bool ExtraGameConfig(Dictionary<string,object> a){
  if(a==null||!a.ContainsKey("game")||!a.ContainsKey("seats")||!a.ContainsKey("durationMs"))return false;
  return (Object.Equals(a["game"],"infinite-stairs")&&Int(a["seats"],2,30)&&Int(a["durationMs"],40000,40000))||(Object.Equals(a["game"],"fish-bread")&&(Int(a["seats"],2,2)||Int(a["seats"],4,4))&&Int(a["durationMs"],120000,120000))||(Object.Equals(a["game"],"dance")&&Int(a["seats"],2,2)&&Int(a["durationMs"],63000,63000));
 }
 bool ExtraAllowed(string op,Dictionary<string,object> a){
#if NATIVE_EXTRA_ROSTER_TRIAL
  if(!dualTrial||!ExtraGameConfig(a))return false;
  if(op=="open")return Keys(a,"game","seats","durationMs");
  if(op=="open-linked")return LinkedRoster(a,(string)a["game"],30);
#endif
  return false;
 }
 static bool LinkedRoster(Dictionary<string,object> a,string game,int maxSeats){
  if(!Keys(a,"game","seats","durationMs","roster")||!Object.Equals(a["game"],game)||!Int(a["seats"],2,maxSeats)||!Int(a["durationMs"],10000,300000))return false;
  if(game=="air-hockey"&&((int)a["seats"]%2!=0||(int)a["durationMs"]!=90000))return false;
  var r=a["roster"] as Dictionary<string,object>;if(!Keys(r,"classId","students"))return false;
  var cls=r["classId"] as string;if(String.IsNullOrEmpty(cls)||cls.Length>64)return false;foreach(char c in cls)if(!((c>='0'&&c<='9')||(c>='a'&&c<='z')||(c>='A'&&c<='Z')||c=='-'||c=='_'))return false;
  var rows=r["students"] as System.Collections.IList;if(rows==null||rows.Count!=(int)a["seats"])return false;
  var seen=new HashSet<int>();foreach(object row in rows){var v=row as Dictionary<string,object>;if(!Keys(v,"number","name")||!Int(v["number"],1,150)||!seen.Add((int)v["number"]))return false;var n=v["name"] as string;if(String.IsNullOrWhiteSpace(n)||n.Length>64||n!=n.Trim())return false;foreach(char c in n)if(Char.IsControl(c))return false;}
  return true;
 }
 bool Allowed(string op,Dictionary<string,object> a){
  switch(op){
   case "identity":case "current":case "retry":case "recover":return Keys(a);
   case "minimal-refresh":return dualTrial&&Keys(a);
   case "minimal-action":return dualTrial&&Keys(a,"roomId","action")&&Hex(a["roomId"],48)&&(Object.Equals(a["action"],"setup")||Object.Equals(a["action"],"ready")||Object.Equals(a["action"],"start"));
   case "open-linked":return LinkedRoster(a,"puzzle-bubble",dualTrial?22:20)||(dualTrial&&LinkedRoster(a,"air-hockey",22))||ExtraAllowed(op,a);
#if NATIVE_EMBEDDED_BROKER
   case "open":return ExtraAllowed(op,a)||(((Keys(a,"seats","durationMs"))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"puzzle-bubble")))&&Int(a["seats"],2,dualTrial?22:20)&&Int(a["durationMs"],10000,300000))||(dualTrial&&Keys(a,"game","seats","durationMs")&&Object.Equals(a["game"],"air-hockey")&&Int(a["seats"],2,22)&&(int)a["seats"]%2==0&&Int(a["durationMs"],90000,90000));
#else
   case "open":return (Keys(a,"seats","durationMs")&&Int(a["seats"],2,150)&&Int(a["durationMs"],10000,300000))||(Keys(a,"game","seats","durationMs")&&((Object.Equals(a["game"],"infinite-stairs")&&Int(a["seats"],2,30)&&Int(a["durationMs"],40000,40000))||(Object.Equals(a["game"],"fish-bread")&&(Int(a["seats"],2,2)||Int(a["seats"],4,4))&&Int(a["durationMs"],120000,120000))||(Object.Equals(a["game"],"dance")&&Int(a["seats"],2,2)&&Int(a["durationMs"],63000,63000))));
#endif
   case "setup":case "ready":case "start":return Keys(a,"roomId")&&Hex(a["roomId"],48);
   case "invitation":return Keys(a,"roomId","p5Boot")&&Hex(a["roomId"],48)&&Hex(a["p5Boot"],48);
   default:return false;
  }
 }
 void Start(){
  if(child!=null&&!child.HasExited)return;
  Stop();
#if NATIVE_EMBEDDED_BROKER
  if(dualTrial)verifyTrial(exe);else HojaEmbeddedBroker.Verify(exe);
#endif
  var pi=new ProcessStartInfo{FileName=exe,Arguments="--profile \""+profile+"\""+(dualTrial?" --dual-trial":""),UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true,StandardOutputEncoding=new UTF8Encoding(false,true),StandardErrorEncoding=new UTF8Encoding(false,true)};
  child=Process.Start(pi);if(child==null)throw new InvalidOperationException("native unavailable");
  child.ErrorDataReceived+=(s,e)=>{if(e.Data!=null){switch(e.Data){case "NATIVE_BOARD_UNAVAILABLE PROFILE_ARGUMENT":case "NATIVE_BOARD_UNAVAILABLE PROFILE_LOCK":case "NATIVE_BOARD_UNAVAILABLE PROFILE_OPEN":case "NATIVE_BOARD_UNAVAILABLE PIPE_FRAME":trace(e.Data);break;default:trace("child stderr received");break;}}};child.BeginErrorReadLine();seq=0;trace("child started");
 }
 void Stop(){var p=child;child=null;if(p==null)return;try{p.StandardInput.Close();if(!p.WaitForExit(dualTrial?5000:200))p.Kill();}catch{}finally{p.Dispose();}}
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
  if(busy||!Allowed(op,a)){trace("operation denied");Reply(id,false,null);return;}
  busy=true;long fence=epoch;string source=e.Source;bool ok=false;object data=null;
  try{var d=await Send(op,a);ok=(bool)d["ok"];if(ok)d.TryGetValue("data",out data);}
  catch(Exception ex){trace("operation error "+ex.GetType().Name);}
  finally{busy=false;}
  if(fence==epoch&&Own(source)){try{Reply(id,ok,data);trace(ok?"web reply success":"web reply rejected");}catch(Exception ex){trace("web reply error "+ex.GetType().Name);}}else trace("navigation fence denied reply");
 }
 // These methods are callable only by the native teacher UI, not the page.
 public async Task<object> PairRequest(string endpoint,string pin,string code){
  if(disposed||busy||dualTrial)throw new InvalidOperationException("native busy or pairing disabled");busy=true;
  try{var d=await Send("pair-request",new Dictionary<string,object>{{"endpoint",endpoint},{"pin",pin},{"code",code}});if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");return d["data"];}finally{busy=false;}
 }
 public async Task PairClaim(){
  if(disposed||busy||dualTrial)throw new InvalidOperationException("native busy or pairing disabled");busy=true;
  try{var d=await Send("pair-claim",new Dictionary<string,object>());if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");}finally{busy=false;}
  if(Own(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event('hoja-native-paired'))");
 }
 public void Dispose(){if(disposed)return;disposed=true;epoch++;core.NavigationStarting-=OnNavigation;core.WebMessageReceived-=OnMessage;Stop();}
}
