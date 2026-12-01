using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.IO;
using System.Runtime.InteropServices;
using System.Security.Cryptography;
using System.Text.RegularExpressions;
using System.Web.Script.Serialization;

// Scope packaged helpers to a single live installer transaction. This is
// defense against accidental direct invocation, not a same-user ACL boundary.
internal static class MigrationTransactionGuard {
 const string Parent="TeacherToolsWebView2OnlinePilotNative";
 const string Install="hoja-webview-lab-8e9c39e709d14f2c9bf1dfd77f6ad5e1";
 static void Need(bool ok){if(!ok)throw new IOException("Migration transaction identity");}
 static bool Same(string a,string b){return !String.IsNullOrEmpty(a)&&!String.IsNullOrEmpty(b)&&Path.IsPathRooted(a)&&Path.IsPathRooted(b)&&String.Equals(Path.GetFullPath(a).TrimEnd('\\'),Path.GetFullPath(b).TrimEnd('\\'),StringComparison.OrdinalIgnoreCase);}
 static void Plain(string path){Need((File.GetAttributes(path)&FileAttributes.ReparsePoint)==0);}
 static Dictionary<string,object> Read(string path,int max){Plain(path);Need(new FileInfo(path).Length<=max);return new JavaScriptSerializer().Deserialize<Dictionary<string,object>>(File.ReadAllText(path));}
 static string Text(Dictionary<string,object> d,string k){object v;return d.TryGetValue(k,out v)?v as string:null;}
 static string Hash(string path){Plain(path);using(var sha=SHA256.Create())using(var f=File.OpenRead(path))return Convert.ToBase64String(sha.ComputeHash(f));}
 static bool Locked(string path){
  Plain(path);
  try{using(var f=new FileStream(path,FileMode.Open,FileAccess.Read,FileShare.ReadWrite))return false;}
  catch(IOException ex){int code=Marshal.GetHRForException(ex)&0xffff;return code==32||code==33;}
 }
 public static bool Valid(string root,string source,string stageArgument,string helper){
  try{
   Need(source=="chrome"||source=="edge");Need(!String.IsNullOrEmpty(root)&&Path.IsPathRooted(root));
   root=Path.GetFullPath(root).TrimEnd('\\');
   string parent=Path.GetDirectoryName(root),local=Path.GetDirectoryName(parent);
   Need(Path.GetFileName(root)==Install&&Path.GetFileName(parent)==Parent);
   Plain(local);Plain(parent);Plain(root);Plain(Path.Combine(root,"bin"));
   Need(Same(Process.GetCurrentProcess().MainModule.FileName,Path.Combine(root,"bin",helper)));
   string token=Environment.GetEnvironmentVariable("HOJA_MIGRATION_TRANSACTION");
   Need(token!=null&&Regex.IsMatch(token,@"\A[a-f0-9]{32}\z"));
   var proof=Read(Path.Combine(root,"migration-transaction.json"),8192);
   Need(Text(proof,"schema")=="hoja-migration-transaction-v1"&&Text(proof,"token")==token&&Text(proof,"source")==source);
   string stage=Text(proof,"stage");Need(!String.IsNullOrEmpty(stage)&&Path.IsPathRooted(stage)&&Same(Path.GetDirectoryName(stage),parent)&&Regex.IsMatch(Path.GetFileName(stage),@"\Am-[a-f0-9]{32}\z"));
   if(stageArgument!=null)Need(Same(stage,stageArgument));
   Plain(stage);string pin=Path.Combine(stage,"source.txt");Plain(pin);Need(new FileInfo(pin).Length<=32&&File.ReadAllText(pin).Trim()==source);
   var journal=Read(Path.Combine(parent,"legacy-retirement.pending.json"),65536);
   Need(Text(journal,"schema")=="legacy-retirement-v1"&&Object.Equals(journal["committed"],false)&&Same(Text(journal,"original"),Path.Combine(local,"TeacherToolsLocal")));
   string backup=Text(journal,"backup");Need(!String.IsNullOrEmpty(backup)&&Path.IsPathRooted(backup)&&Path.GetFileName(backup)=="TeacherToolsLocal");
   string baseBackup=Path.GetDirectoryName(backup);Need(Same(Path.GetDirectoryName(baseBackup),parent)&&Regex.IsMatch(Path.GetFileName(baseBackup),@"\Alegacy-retired-[0-9]{8}-[0-9]{6}-[a-f0-9]{32}\z"));
   Plain(baseBackup);Plain(backup);Need(Directory.Exists(backup)&&!Directory.Exists(Path.Combine(local,"TeacherToolsLocal")));
   Need(Locked(Path.Combine(parent,"pilot.lock")));
   int pid=Convert.ToInt32(proof["pid"]);long ticks;Need(Int64.TryParse(Text(proof,"startTicks"),out ticks));
   using(var owner=Process.GetProcessById(pid)){
    var handle=owner.Handle;Need(!owner.HasExited&&owner.StartTime.ToUniversalTime().Ticks==ticks);
    string path=owner.MainModule.FileName;Need(Path.GetFileName(path).Equals("Setup.exe",StringComparison.OrdinalIgnoreCase)&&Hash(path)==Hash(Path.Combine(root,"Setup.exe")));
    Need(!owner.HasExited);
   }
   return true;
  }catch{return false;}
 }
}
