using System;
using System.Collections;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Net;
using System.Net.WebSockets;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;
using System.Threading;
using System.Web.Script.Serialization;

// First gate: standalone, disposable CI-only proof of a native browser exporter.
// No Node or Playwright dependency in this executable; never open the source profile.
internal static class LegacyBrowserExport {
 const string Origin="http://127.0.0.1:17439";
 static readonly JavaScriptSerializer Json=new JavaScriptSerializer(){MaxJsonLength=16*1024*1024,RecursionLimit=100};
 static void Need(bool ok,string why){if(!ok)throw new IOException(why);}
 static Dictionary<string,object> Obj(object o){var d=o as Dictionary<string,object>;Need(d!=null,"CDP object");return d;}
 static string Str(Dictionary<string,object> d,string k){object v;return d.TryGetValue(k,out v)?v as string:null;}
 static string Hash(byte[] b){using(var sha=SHA256.Create())return BitConverter.ToString(sha.ComputeHash(b)).Replace("-","").ToLowerInvariant();}
 static void Plain(string p){Need((File.GetAttributes(p)&FileAttributes.ReparsePoint)==0,"Linked migration path");}
 static string Quote(string s){Need(s.IndexOf('"')<0,"Invalid argument");return "\""+s+"\"";}
 static string ReadUrl(string url){
  var req=(HttpWebRequest)WebRequest.Create(url);req.Proxy=null;req.AllowAutoRedirect=false;req.Timeout=3000;req.ReadWriteTimeout=3000;
  using(var r=(HttpWebResponse)req.GetResponse())using(var input=r.GetResponseStream())using(var output=new MemoryStream()){
   Need(r.StatusCode==HttpStatusCode.OK,"CDP discovery status");
   byte[] buf=new byte[4096];int n;while((n=input.Read(buf,0,buf.Length))>0){Need(output.Length+n<=1024*1024,"CDP discovery size");output.Write(buf,0,n);}
   return Encoding.UTF8.GetString(output.ToArray());
  }
 }
 static bool OwnsListener(Process p,int port){
  if(p.HasExited)return false;
  using(var net=Process.Start(new ProcessStartInfo{FileName=Path.Combine(Environment.SystemDirectory,"netstat.exe"),Arguments="-ano -p TCP",UseShellExecute=false,CreateNoWindow=true,RedirectStandardOutput=true})){
   string output=net.StandardOutput.ReadToEnd();if(!net.WaitForExit(5000)||net.ExitCode!=0)return false;
   int count=0;foreach(string line in output.Split('\n')){
    var m=Regex.Match(line,@"^\s*TCP\s+127\.0\.0\.1:"+port+@"\s+\S+\s+LISTENING\s+([0-9]+)\s*$");
    if(m.Success){if(m.Groups[1].Value!=p.Id.ToString())return false;count++;}
   }return count==1&&!p.HasExited;
  }
 }
 sealed class Session:IDisposable{
  readonly ClientWebSocket ws=new ClientWebSocket();
  readonly CancellationTokenSource timeout=new CancellationTokenSource(TimeSpan.FromMinutes(3));
  readonly string chunks;
  readonly HashSet<string> seen=new HashSet<string>(StringComparer.Ordinal);
  long total;int sequence;
  public Session(Uri url,string chunks){this.chunks=chunks;ws.Options.Proxy=new WebProxy();ws.ConnectAsync(url,timeout.Token).GetAwaiter().GetResult();}
  int Send(string method,object parameters){
   int id=++sequence;
   byte[] b=Encoding.UTF8.GetBytes(Json.Serialize(new{ id=id,method=method,@params=parameters }));
   ws.SendAsync(new ArraySegment<byte>(b),WebSocketMessageType.Text,true,timeout.Token).GetAwaiter().GetResult();return id;
  }
  Dictionary<string,object> Receive(){
   using(var stream=new MemoryStream()){
    var buf=new byte[65536];WebSocketReceiveResult r;
    do{r=ws.ReceiveAsync(new ArraySegment<byte>(buf),timeout.Token).GetAwaiter().GetResult();Need(r.MessageType==WebSocketMessageType.Text&&stream.Length+r.Count<=16*1024*1024,"CDP message");stream.Write(buf,0,r.Count);}while(!r.EndOfMessage);
    return Obj(Json.DeserializeObject(Encoding.UTF8.GetString(stream.ToArray())));
   }
  }
  void Event(Dictionary<string,object> d){
   string method=Str(d,"method");
   if(method=="Fetch.requestPaused"){
    var v=Obj(d["params"]);var request=Obj(v["request"]);string id=Str(v,"requestId");
    if(Str(request,"url")==Origin+"/__lab_migration"&&Str(request,"method")=="GET")
     Send("Fetch.fulfillRequest",new{requestId=id,responseCode=200,responseHeaders=new[]{new{name="Content-Type",value="text/html; charset=utf-8"},new{name="Cache-Control",value="no-store"}},body=Convert.ToBase64String(Encoding.UTF8.GetBytes("<!doctype html><title>isolated browser export</title>"))});
    else Send("Fetch.failRequest",new{requestId=id,errorReason="BlockedByClient"});
   }else if(method=="Runtime.bindingCalled"){
    var v=Obj(d["params"]);Need(Str(v,"name")=="__ttExportChunk","Unexpected CDP binding");
    var data=Obj(Json.DeserializeObject(Str(v,"payload")));string sha=Str(data,"sha"),encoded=Str(data,"b64");
    Need(sha!=null&&Regex.IsMatch(sha,@"\A[a-f0-9]{64}\z")&&encoded!=null&&encoded.Length<=6*1024*1024,"Chunk envelope");
    byte[] bytes=Convert.FromBase64String(encoded);
    Need(bytes.Length>0&&bytes.Length<=4*1024*1024&&Hash(bytes)==sha,"Chunk integrity");
    if(seen.Add(sha)){total+=bytes.Length;Need(total<=1024L*1024*1024&&seen.Count<=4096,"Export limit");using(var f=new FileStream(Path.Combine(chunks,sha+".bin"),FileMode.CreateNew,FileAccess.Write,FileShare.None)){f.Write(bytes,0,bytes.Length);f.Flush(true);}}
    else Need(Hash(File.ReadAllBytes(Path.Combine(chunks,sha+".bin")))==sha,"Duplicate chunk integrity");
   }
  }
  public Dictionary<string,object> Call(string method,object args){
   int id=Send(method,args);
   for(;;){var d=Receive();object value;
    if(d.TryGetValue("id",out value)&&Convert.ToInt32(value)==id){Need(!d.ContainsKey("error"),"CDP method failed: "+method);return Obj(d["result"]);}
    if(d.ContainsKey("method"))Event(d);
   }
  }
  public object Eval(string expression){
   var d=Call("Runtime.evaluate",new{expression=expression,awaitPromise=true,returnByValue=true});
   Need(!d.ContainsKey("exceptionDetails"),"Browser evaluation failed");
   var result=Obj(d["result"]);object value;return result.TryGetValue("value",out value)?value:null;
  }
  public void CloseBrowser(){try{Send("Browser.close",new{});}catch{}}
  public void Dispose(){ws.Dispose();timeout.Dispose();}
 }
 static int Main(string[] args){
  Process browser=null;Session session=null;
  try{
   Need(args.Length==4,"Exporter arguments");
   bool authorized=false;
#if NATIVE_PACKAGED_EXPORT
   if(!String.IsNullOrEmpty(Environment.GetEnvironmentVariable("HOJA_MIGRATION_TRANSACTION"))){
    string installedRoot=Path.GetDirectoryName(Path.GetFullPath(AppDomain.CurrentDomain.BaseDirectory).TrimEnd(Path.DirectorySeparatorChar));
    Need(MigrationTransactionGuard.Valid(installedRoot,args[0],args[2],"HOJA-Legacy-Export.exe"),"Invalid migration transaction");authorized=true;
   }
#endif
   Need(authorized||Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","Disposable CI or installed migration transaction only");
   string source=args[0],exe=Path.GetFullPath(args[1]),stage=Path.GetFullPath(args[2]),output=Path.GetFullPath(args[3]);
   Need(source=="chrome"||source=="edge","Browser identity");
   Need(Path.GetFileName(exe).Equals(source=="chrome"?"chrome.exe":"msedge.exe",StringComparison.OrdinalIgnoreCase),"Executable identity");
   Plain(exe);Plain(stage);Plain(Path.GetDirectoryName(stage));
   string parent=Path.GetDirectoryName(stage),name=Path.GetFileName(stage);
   bool fixture=name=="migration-copy-"+source&&Path.GetFileName(parent).StartsWith("hoja-webview-lab-",StringComparison.Ordinal);
   bool nativeStage=Regex.IsMatch(name,@"\Am-[a-f0-9]{32}\z")&&Path.GetFileName(parent)=="TeacherToolsWebView2OnlinePilotNative";
   Need((!authorized&&fixture)||nativeStage,"Disposable profile identity");
   if(nativeStage){
    string pin=Path.Combine(stage,"source.txt");Plain(pin);
    Need(new FileInfo(pin).Length<=32&&File.ReadAllText(pin).Trim()==source,"Staged browser identity");
    Plain(Path.Combine(stage,"Default"));Plain(Path.Combine(stage,"Default","Local Storage"));
   }
   string expectedOutput=fixture?"native-export-"+source:"e-"+name.Substring(2);
   Need(Path.GetDirectoryName(output)==parent&&Path.GetFileName(output)==expectedOutput&&!Directory.Exists(output)&&!File.Exists(output),"Output identity");
   string portFile=Path.Combine(stage,"DevToolsActivePort");Need(!File.Exists(portFile),"Stale debug port");
   Directory.CreateDirectory(output);string chunks=Path.Combine(output,"blobs");Directory.CreateDirectory(chunks);
   string script=File.ReadAllText(Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"migration-transfer.js"));
   browser=Process.Start(new ProcessStartInfo{FileName=exe,UseShellExecute=false,CreateNoWindow=true,Arguments="--headless=new --no-first-run --no-default-browser-check --disable-background-networking --disable-component-update --disable-sync --remote-debugging-address=127.0.0.1 --remote-debugging-port=0 "+Quote("--user-data-dir="+stage)+" "+Quote("--host-resolver-rules=MAP * ~NOTFOUND, EXCLUDE 127.0.0.1")+" about:blank"});
   Need(browser!=null,"Browser launch");var handle=browser.Handle;
   // The file may appear before Chromium finishes writing it or before
   // netstat sees the loopback listener. Poll readiness, never repeat export.
   var timer=Stopwatch.StartNew();int port=0;string pending="CDP port file absent";
   while(timer.ElapsedMilliseconds<30000){
    Need(!browser.HasExited,"Browser exited before CDP");
    if(File.Exists(portFile)){
     Plain(portFile);Need(new FileInfo(portFile).Length<1024,"CDP port file");
     string[] lines=null;
     try{lines=File.ReadAllLines(portFile);}catch(IOException){pending="CDP port file busy";}
     int candidate;
     if(lines!=null){
      if(lines.Length>=2&&Int32.TryParse(lines[0],out candidate)&&candidate>1024&&candidate<65536&&Regex.IsMatch(lines[1],@"\A/devtools/browser/[A-Za-z0-9-]+\z")){
       pending="CDP listener ownership not ready";
       if(OwnsListener(browser,candidate)){port=candidate;break;}
      }else pending="CDP port file incomplete";
     }
    }
    Thread.Sleep(200);
   }
   Need(port!=0,"CDP readiness timeout: "+pending);
   Console.WriteLine("PASS owned browser debug listener ready");
   var list=Json.DeserializeObject(ReadUrl("http://127.0.0.1:"+port+"/json/list")) as object[];
   Need(list!=null,"CDP targets");string target=null;
   foreach(object item in list){var d=Obj(item);if(Str(d,"type")=="page"){Need(target==null,"Ambiguous page target");target=Str(d,"webSocketDebuggerUrl");}}
   Uri ws;Need(Uri.TryCreate(target,UriKind.Absolute,out ws)&&ws.Scheme=="ws"&&ws.Host=="127.0.0.1"&&ws.Port==port&&ws.UserInfo==""&&Regex.IsMatch(ws.AbsolutePath,@"\A/devtools/page/[A-Za-z0-9-]+\z")&&ws.Query==""&&ws.Fragment=="","CDP target identity");
   Need(OwnsListener(browser,port),"CDP listener changed");
   session=new Session(ws,chunks);
   session.Call("Fetch.enable",new{patterns=new[]{new{urlPattern="*"}}});
   session.Call("Runtime.enable",new{});session.Call("Runtime.addBinding",new{name="__ttExportChunk"});
   session.Call("Page.navigate",new{url=Origin+"/__lab_migration"});
   bool loaded=false;for(int i=0;i<100;i++){if(Object.Equals(session.Eval("location.href==='"+Origin+"/__lab_migration'&&document.readyState==='complete'"),true)){loaded=true;break;}Thread.Sleep(100);}
   Need(loaded,"Neutral origin navigation");
   session.Eval(script);
   string exported=session.Eval("(async()=>JSON.stringify(await ttMigration.snapshot(async(sha,b64)=>__ttExportChunk(JSON.stringify({sha,b64})))))()") as string;
   Need(!String.IsNullOrEmpty(exported)&&exported.Length<=16*1024*1024,"Export metadata");
   var doc=Obj(Json.DeserializeObject(exported));Need(Str(doc,"format")=="hoja-lab-browser-transfer"&&Convert.ToInt32(doc["version"])==2,"Export format");
   File.WriteAllText(Path.Combine(output,"snapshot.json"),exported,new UnicodeEncoding(false,false));
   session.CloseBrowser();session.Dispose();session=null;
   Need(browser.WaitForExit(15000),"Browser close timeout");Console.WriteLine("PASS native CDP export "+source);return 0;
  }catch(Exception e){Console.Error.WriteLine("Native export failed: "+e.GetType().Name+": "+e.Message);return 1;}
  finally{
   if(session!=null){session.CloseBrowser();session.Dispose();}
   if(browser!=null){try{if(!browser.HasExited&&!browser.WaitForExit(3000)){browser.Kill();browser.WaitForExit(5000);}}finally{browser.Dispose();}}
  }
 }
}
