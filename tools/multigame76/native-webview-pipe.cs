using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Threading.Tasks;
using System.Web.Script.Serialization;
using Microsoft.Web.WebView2.Core;

// Candidate-only host adapter. Pairing must be invoked by native teacher UI,
// never by an arbitrary WebView message. No socket or credential in the DOM.
internal sealed class HojaNativePipe : IDisposable {
 readonly CoreWebView2 core; readonly Func<string,bool> boardDocument;
 readonly JavaScriptSerializer json=new JavaScriptSerializer{MaxJsonLength=131072,RecursionLimit=16};
 readonly string exe,profile; Process child; bool busy,disposed; long seq,epoch;
 public HojaNativePipe(CoreWebView2 c,Func<string,bool> allowed,string executable,string nativeProfile) {
  core=c;boardDocument=allowed;exe=Path.GetFullPath(executable);profile=Path.GetFullPath(nativeProfile).TrimEnd(Path.DirectorySeparatorChar);
  if(profile.Contains("\"")||!File.Exists(exe))throw new InvalidOperationException("native candidate missing");
  core.NavigationStarting+=OnNavigation;core.WebMessageReceived+=OnMessage;
 }
 void OnNavigation(object sender,CoreWebView2NavigationStartingEventArgs e){epoch++;}
 bool Own(string source){return !disposed&&boardDocument(source)&&boardDocument(core.Source);}
 static bool Keys(Dictionary<string,object> d,params string[] keys){if(d==null||d.Count!=keys.Length)return false;foreach(string key in keys)if(!d.ContainsKey(key))return false;return true;}
 static bool Hex(object o,int n){string s=o as string;if(s==null||s.Length!=n)return false;foreach(char c in s)if(!((c>='0'&&c<='9')||(c>='a'&&c<='f')))return false;return true;}
 static bool Int(object o,int min,int max){return o is int&&(int)o>=min&&(int)o<=max;}
 static bool Allowed(string op,Dictionary<string,object> a){
  switch(op){
   case "identity":case "current":case "retry":return Keys(a);
   case "open":return Keys(a,"seats","durationMs")&&Int(a["seats"],2,150)&&Int(a["durationMs"],10000,300000);
   case "setup":case "ready":case "start":return Keys(a,"roomId")&&Hex(a["roomId"],48);
   case "invitation":return Keys(a,"roomId","p5Boot")&&Hex(a["roomId"],48)&&Hex(a["p5Boot"],48);
   default:return false;
  }
 }
 void Start(){
  if(child!=null&&!child.HasExited)return;
  Stop();var pi=new ProcessStartInfo{FileName=exe,Arguments="--profile \""+profile+"\"",UseShellExecute=false,CreateNoWindow=true,RedirectStandardInput=true,RedirectStandardOutput=true,RedirectStandardError=true};
  child=Process.Start(pi);if(child==null)throw new InvalidOperationException("native unavailable");
  child.ErrorDataReceived+=(s,e)=>{};child.BeginErrorReadLine();seq=0;
 }
 void Stop(){var p=child;child=null;if(p==null)return;try{p.StandardInput.Close();if(!p.WaitForExit(200))p.Kill();}catch{}finally{p.Dispose();}}
 async Task<Dictionary<string,object>> Send(string op,Dictionary<string,object> args){
  Start();long id=++seq;var p=child;
  try{
   await p.StandardInput.WriteLineAsync(json.Serialize(new{ id=id,op=op,args=args }));await p.StandardInput.FlushAsync();
   var read=p.StandardOutput.ReadLineAsync();if(await Task.WhenAny(read,Task.Delay(42000))!=read)throw new TimeoutException();
   var raw=await read;if(raw==null||raw.Length>131072)throw new InvalidOperationException("invalid response");
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;if(d==null||!d.ContainsKey("id")||Convert.ToInt64(d["id"])!=id||!d.ContainsKey("ok")||!(d["ok"] is bool))throw new InvalidOperationException("invalid response");return d;
  }catch{Stop();throw;}
 }
 void Reply(long id,bool ok,object data){if(disposed)return;core.PostWebMessageAsJson(json.Serialize(new{kind="hoja-native-reply",id=id,ok=ok,data=data}));}
 async void OnMessage(object sender,CoreWebView2WebMessageReceivedEventArgs e){
  if(!Own(e.Source))return;long id=0;Dictionary<string,object> a;string op;
  try{
   string raw=e.TryGetWebMessageAsString();if(raw.Length>8192)return;
   var d=json.DeserializeObject(raw) as Dictionary<string,object>;
   if(!Keys(d,"kind","id","op","args")||!Object.Equals(d["kind"],"hoja-native-request")||!(d["id"] is int||d["id"] is long))return;
   id=Convert.ToInt64(d["id"]);if(id<1||id>9007199254740991L)return;
   op=d["op"] as string;a=d["args"] as Dictionary<string,object>;
  }catch{return;}
  if(busy||!Allowed(op,a)){Reply(id,false,null);return;}
  busy=true;long fence=epoch;string source=e.Source;bool ok=false;object data=null;
  try{var d=await Send(op,a);ok=(bool)d["ok"];if(ok)d.TryGetValue("data",out data);}
  catch{}
  finally{busy=false;}
  if(fence==epoch&&Own(source))Reply(id,ok,data);
 }
 // These methods are callable only by the native teacher UI, not the page.
 public async Task<object> PairRequest(string endpoint,string pin,string code){
  if(disposed||busy)throw new InvalidOperationException("native busy");busy=true;
  try{var d=await Send("pair-request",new Dictionary<string,object>{{"endpoint",endpoint},{"pin",pin},{"code",code}});if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");return d["data"];}finally{busy=false;}
 }
 public async Task PairClaim(){
  if(disposed||busy)throw new InvalidOperationException("native busy");busy=true;
  try{var d=await Send("pair-claim",new Dictionary<string,object>());if(!(bool)d["ok"])throw new InvalidOperationException("pairing unavailable");}finally{busy=false;}
  if(Own(core.Source))await core.ExecuteScriptAsync("window.dispatchEvent(new Event('hoja-native-paired'))");
 }
 public void Dispose(){if(disposed)return;disposed=true;epoch++;core.NavigationStarting-=OnNavigation;core.WebMessageReceived-=OnMessage;Stop();}
}
