using System;
using System.IO;
using System.Linq;
using System.Collections.Generic;
using System.Security.Cryptography;
using System.Web.Script.Serialization;
class ExactNativeUpdateTest {
 static void Check(bool ok,string reason){if(!ok)throw new Exception(reason);}
 static string Hash(string p){using(var h=SHA256.Create())return BitConverter.ToString(h.ComputeHash(File.ReadAllBytes(p))).Replace("-","").ToLowerInvariant();}
 static Dictionary<string,object> Obj(object o){return (Dictionary<string,object>)o;}
 static List<Dictionary<string,object>> Entries(string file){
  var j=new JavaScriptSerializer{MaxJsonLength=524288};return ((object[])Obj(j.DeserializeObject(File.ReadAllText(file)))["files"]).Select(Obj).ToList();
 }
 static void Verify(string root,List<Dictionary<string,object>> entries){
  foreach(var f in entries)Check(Hash(Path.Combine(root,(string)f["path"]))==(string)f["sha256"],"Inventory mismatch "+f["path"]);
 }
 public static int Main(string[] args){
  // The caller supplies a disposable exact copy of the 1.66.48 payload.
  var baseline=args.Length>6?args[6]:"1.66.48";
  var root=args[0];var old=Entries(args[1]);var target=Entries(args[2]);
  var envelope=File.ReadAllBytes(args[3]);var key=File.ReadAllText(args[4]);var blobs=args[5];
  var k=new NativeUpdateKernel(root,old.Select(f=>(string)f["path"]));
  var sentinel=Path.Combine(root,"local","TeacherToolsLocal","release-test-sentinel.txt");
  File.WriteAllText(sentinel,"classroom-data");
  Verify(root,old);Check(k.TargetVersion(envelope,key,baseline)=="1.66.49","target");
  Func<string,int,byte[]> fetch=(sha,len)=>File.ReadAllBytes(Path.Combine(blobs,sha+".bin"));
  bool rejected=false;
  try{k.Prepare(envelope,key,baseline,(sha,len)=>new byte[len]);}catch(IOException){rejected=true;}
  Check(rejected,"tamper accepted");Verify(root,old);k.ClearCompleted();
  var token=k.Prepare(envelope,key,baseline,fetch);k.Apply(token);Verify(root,target);
  Check(k.Recover(),"rollback missing");Verify(root,old);
  Check(File.ReadAllText(sentinel)=="classroom-data","rollback lost data");
  token=k.Prepare(envelope,key,baseline,fetch);k.Apply(token);k.Confirm(token,"1.66.49");
  Check(!k.Recover()&&k.VerifyInstalledSnapshot(key)=="1.66.49","commit invalid");
  Verify(root,target);Check(File.ReadAllText(sentinel)=="classroom-data","commit lost data");
  Console.WriteLine("PASS exact production-signed "+baseline+" -> 1.66.49 update, tamper rejection, rollback, confirmation and data preservation.");
  return 0;
 }
}
