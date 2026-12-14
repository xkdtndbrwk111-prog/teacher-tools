using System;
using System.IO;
using System.Collections.Generic;
using System.Diagnostics;
using System.Security.Cryptography;
using System.Text;
using System.Web.Script.Serialization;
internal static class Class22ReleaseTransaction {
 static void Need(bool ok,string reason){if(!ok)throw new IOException(reason);}
 static string Hash(byte[] b){using(var h=SHA256.Create())return BitConverter.ToString(h.ComputeHash(b)).Replace("-","").ToLowerInvariant();}
 static JavaScriptSerializer J=new JavaScriptSerializer{MaxJsonLength=524288,RecursionLimit=16};
 static byte[] Sign(byte[] raw,RSACryptoServiceProvider rsa){return Encoding.ASCII.GetBytes(J.Serialize(new Dictionary<string,object>{{"payload",Convert.ToBase64String(raw)},{"signature",Convert.ToBase64String(rsa.SignData(raw,"SHA256"))}}));}
 static bool Launch(string root,string smoke,string mode,string proof){
  if(File.Exists(proof))File.Delete(proof);
  var p=new ProcessStartInfo("powershell.exe","-NoProfile -File \""+smoke+"\" -Root \""+root+"\" -Mode "+mode+" -Proof \""+proof+"\""){UseShellExecute=false};
  using(var child=Process.Start(p)){Need(child!=null,"smoke start");if(!child.WaitForExit(120000)){child.Kill();throw new IOException("smoke timeout");}return child.ExitCode==0&&File.Exists(proof)&&File.ReadAllText(proof)=="board-ready";}
 }
 static int Main(string[] a){
  try{
   Need(a.Length==4&&Environment.GetEnvironmentVariable("GITHUB_ACTIONS")=="true","CI only");
   string root=Path.GetFullPath(a[0]),candidate=Path.GetFullPath(a[1]),smoke=Path.GetFullPath(a[2]),proof=Path.GetFullPath(a[3]);
   string temp=Path.GetFullPath(Environment.GetEnvironmentVariable("RUNNER_TEMP")).TrimEnd(Path.DirectorySeparatorChar)+Path.DirectorySeparatorChar;
   foreach(string p in new[]{root,candidate,proof})Need(p.StartsWith(temp,StringComparison.OrdinalIgnoreCase),"isolated CI path");
   var raw=File.ReadAllBytes(Path.Combine(candidate,"snapshot-TEST-KEY-ONLY.json"));var snap=J.Deserialize<Dictionary<string,object>>(Encoding.ASCII.GetString(raw));
   var files=(System.Collections.IList)snap["files"];var names=new List<string>();var blobs=new Dictionary<string,byte[]>();var before=new Dictionary<string,string>();
   foreach(Dictionary<string,object> f in files){string n=(string)f["path"],h=(string)f["sha256"];names.Add(n);byte[] bytes=File.ReadAllBytes(Path.Combine(candidate,"payload",n));Need(Hash(bytes)==h&&bytes.Length==(int)f["bytes"],"candidate blob");blobs[h]=bytes;before[n]=Hash(File.ReadAllBytes(Path.Combine(root,n)));}
   Need(names.Count==34&&((string)snap["version"])=="1.66.76","snapshot");
   string sentinel=Path.Combine(root,"local","TeacherToolsLocal","release76-ci-data.keep");
   File.WriteAllText(sentinel,"synthetic classroom data");
   string probe=Path.Combine(root,"update-profile-probe");File.WriteAllText(probe,"seed");Need(Launch(root,smoke,"base",proof),"75 real seed");
   File.WriteAllText(probe,"verify");
   var k=new NativeUpdateKernel(root,names,true);
   using(var rsa=new RSACryptoServiceProvider(2048)){
    rsa.PersistKeyInCsp=false;string key=rsa.ToXmlString(false);
    byte[] envelope=Sign(raw,rsa);
    Func<string,int,byte[]> fetch=(sha,len)=>blobs[sha];
    bool denied=false;try{k.Prepare(Encoding.ASCII.GetBytes("{}"),key,"1.66.75",fetch);}catch(IOException){denied=true;}Need(denied,"unsigned accepted");
    string token=k.Prepare(envelope,key,"1.66.75",fetch);k.Apply(token);
    Need(k.VerifyPendingSnapshot(key)=="1.66.76","pending snapshot");
    Need(k.Recover(),"interruption rollback");
    foreach(var f in before)Need(Hash(File.ReadAllBytes(Path.Combine(root,f.Key)))==f.Value,"rollback byte parity");
    Need(Launch(root,smoke,"base",proof),"75 reopened after rollback");
    Console.WriteLine("PASS actual 75 profile interrupted native 76 transaction rollback and memo reopen");
    // Break only the dashboard in a distinct test-signed snapshot; real server must start before failed WebView.
    var broken=J.Deserialize<Dictionary<string,object>>(Encoding.ASCII.GetString(raw));
    byte[] bad=Encoding.UTF8.GetBytes("<!doctype html><title>broken test only</title>");
    string bh=Hash(bad);blobs[bh]=bad;
    foreach(Dictionary<string,object> f in (System.Collections.IList)broken["files"])if((string)f["path"]=="local/TeacherToolsLocal/dashboard.html"){f["sha256"]=bh;f["bytes"]=bad.Length;}
    byte[] badEnvelope=Sign(Encoding.UTF8.GetBytes(J.Serialize(broken)),rsa);
    token=k.Prepare(badEnvelope,key,"1.66.75",fetch);k.Apply(token);
    Need(!Launch(root,smoke,"broken",proof)&&File.Exists(proof)&&File.ReadAllText(proof)=="server-ready","broken dashboard did not reach real server or unexpectedly opened");
    Need(k.Recover(),"broken board rollback");
    foreach(var f in before)Need(Hash(File.ReadAllBytes(Path.Combine(root,f.Key)))==f.Value,"broken rollback byte parity");
    Need(Launch(root,smoke,"base",proof),"75 reopened after broken board");
    Console.WriteLine("PASS broken real WebView rollback and original memo");
    token=k.Prepare(envelope,key,"1.66.75",fetch);k.Apply(token);
    Need(k.VerifyPendingSnapshot(key)=="1.66.76"&&Launch(root,smoke,"updated",proof),"76 real board and native broker readiness");
    k.Confirm(token,"1.66.76");
    Need(k.VerifyInstalledSnapshot(key)=="1.66.76"&&!k.Recover()&&File.ReadAllText(sentinel)=="synthetic classroom data","76 committed data");
    Need(Launch(root,smoke,"updated",proof),"76 reopen and memo");
    Console.WriteLine("PASS test-key 75 to exact release-shaped 76 update, real board/broker, synthetic classroom sentinel and actual memo");
   }
   return 0;
  }catch(Exception e){Console.Error.WriteLine("RELEASE76_TRANSACTION_FAIL "+e.GetType().Name+" "+e.Message);return 1;}
 }
}
