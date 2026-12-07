using System;using System.IO;using System.Reflection;using System.Linq;using System.Collections.Generic;using System.Security.Cryptography;using System.Text;using System.Web.Script.Serialization;
class ExactLiveUpdateTest{
 static void Check(bool b,string reason){if(!b)throw new Exception(reason);}
 static byte[] Bytes(object x){return new UTF8Encoding(false).GetBytes(new JavaScriptSerializer().Serialize(x));}
 static string Hash(byte[] b){using(var h=SHA256.Create())return BitConverter.ToString(h.ComputeHash(b)).Replace("-","").ToLowerInvariant();}
 static Dictionary<string,object> Obj(object x){return (Dictionary<string,object>)x;}
 static List<Dictionary<string,object>> Entries(string p){return ((object[])Obj(new JavaScriptSerializer().DeserializeObject(File.ReadAllText(p)))["files"]).Select(Obj).ToList();}
 [STAThread] static void Main(string[] a){
  string root=a[0],target=a[1];var old=Entries(Path.Combine(root,"manifest.json"));var next=Entries(Path.Combine(target,"manifest.json"));
  var asm=Assembly.LoadFrom(Path.Combine(root,"Setup.exe"));var start=asm.GetType("OnlineNativeStart",true);var kernelType=asm.GetType("NativeUpdateKernel",true);
  var flags=BindingFlags.Static|BindingFlags.NonPublic;
  var manifest=start.GetMethod("Load",flags).Invoke(null,new object[]{Path.Combine(root,"manifest.json"),false});
  var kernel=Activator.CreateInstance(kernelType,BindingFlags.Instance|BindingFlags.Public|BindingFlags.NonPublic,null,new object[]{root,old.Select(x=>(string)x["path"]).ToList()},null);
  var live=start.GetMethod("RunWithLiveUpdates",flags);
  string release="local/TeacherToolsLocal/release.json",launch="bin/HOJA-Native-Launch-Lab.exe";
  string sentinel=Path.Combine(root,"local","TeacherToolsLocal","exact-update-data.keep");File.WriteAllText(sentinel,"preserved");
  string probe=Path.Combine(root,"update-profile-probe");File.WriteAllText(probe,"seed");
  start.GetMethod("Run",flags).Invoke(null,new object[]{root,true,"window",null,null,null,false});
  File.WriteAllText(probe,"verify");
  using(var key=new RSACryptoServiceProvider(2048)){
   key.PersistKeyInCsp=false;string xml=key.ToXmlString(false);
   var blobs=new Dictionary<string,byte[]>();foreach(var f in next){var b=File.ReadAllBytes(Path.Combine(target,"payload",(string)f["path"]));Check(Hash(b)==(string)f["sha256"],"candidate hash");blobs[Hash(b)]=b;}
   string oldHash=Hash(File.ReadAllBytes(Path.Combine(root,release)));string oldLaunch=Hash(File.ReadAllBytes(Path.Combine(root,launch)));
   Check(oldLaunch!=(string)next.Find(x=>(string)x["path"]==launch)["sha256"],"launcher not changed");
   for(int pass=0;pass<2;pass++){
    bool broken=pass==0;var entries=next.Select(f=>new Dictionary<string,object>(f)).ToList();
    if(broken){var f=entries.Find(x=>(string)x["path"]==launch);byte[] b=Encoding.UTF8.GetBytes("not an executable");f["sha256"]=Hash(b);f["bytes"]=b.Length;blobs[Hash(b)]=b;}
    byte[] raw=Bytes(new{schema="TT-NATIVE-SNAPSHOT-1",channel="online-pilot",kernel=1,version="1.66.52",bases=new[]{oldHash},files=entries});
    byte[] env=Bytes(new{payload=Convert.ToBase64String(raw),signature=Convert.ToBase64String(key.SignData(raw,"SHA256"))});
    Func<byte[]> feed=()=>env;Func<string,int,byte[]> fetch=(sha,n)=>blobs[sha];
    live.Invoke(null,new object[]{root,manifest,kernel,xml,true,"window",broken,feed,fetch,!broken});
    string status=File.ReadAllText(Path.Combine(root,"native-update-status.txt"));
    Check(status==(broken?"rolled-back-1.66.52":"updated-1.66.52"),"status "+status);
    foreach(var f in broken?old:next)Check(Hash(File.ReadAllBytes(Path.Combine(root,(string)f["path"])))==(string)f["sha256"],"payload mismatch "+f["path"]);
    Check(File.ReadAllText(sentinel)=="preserved","user data");
   }
   start.GetMethod("Run",flags).Invoke(null,new object[]{root,true,"wallpaper",null,null,null,false});
   Check((string)kernelType.GetMethod("VerifyInstalledSnapshot").Invoke(kernel,new object[]{xml})=="1.66.52","signed receipt");
  }
  File.Delete(probe);Console.WriteLine("PASS exact released 1.66.51 updater binary: signed broken native rollback, live manual update to exact 1.66.52, startup, memo and data preservation, wallpaper reopen");
 }
}
