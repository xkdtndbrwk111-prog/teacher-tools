using System;
using System.IO;
using System.Reflection;
using System.Security.Cryptography;
// Package component, integrity tied to launcher bytes. Does not change execution policy.
internal static class HojaEmbeddedBroker {
 const string Resource="Hoja.NativeBoard.Broker";
 static string Hash(Stream s){using(var h=SHA256.Create())return BitConverter.ToString(h.ComputeHash(s)).Replace("-","").ToLowerInvariant();}
 static Stream Open(){var s=Assembly.GetExecutingAssembly().GetManifestResourceStream(Resource);if(s==null||s.Length<2||s.Length>16*1024*1024)throw new IOException("Broker resource missing");return s;}
 static string Expected(){using(var s=Open())return Hash(s);}
 static void Plain(string path){if((File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)throw new IOException("Linked broker path");}
 static void DirectoryPlain(string path){Directory.CreateDirectory(path);Plain(path);}
 public static string Materialize(string root){
  root=Path.GetFullPath(root);Plain(root);string sha=Expected();
  string parent=Path.Combine(root,"multigame-native-broker");DirectoryPlain(parent);
  string dir=Path.Combine(parent,sha);DirectoryPlain(dir);
  string exe=Path.Combine(dir,"hoja-board-native-candidate.exe");
  if(!File.Exists(exe)){
   string tmp=Path.Combine(dir,Guid.NewGuid().ToString("N")+".tmp");
   try{using(var s=Open())using(var f=new FileStream(tmp,FileMode.CreateNew,FileAccess.Write,FileShare.None)){s.CopyTo(f);f.Flush(true);}using(var f=File.OpenRead(tmp)){if(Hash(f)!=sha)throw new IOException("Broker resource mismatch");}try{File.Move(tmp,exe);}catch(IOException){if(!File.Exists(exe))throw;}}
   finally{if(File.Exists(tmp))File.Delete(tmp);}
  }
  Verify(exe);return exe;
 }
 public static void Verify(string exe){
  exe=Path.GetFullPath(exe);string dir=Path.GetDirectoryName(exe),parent=Path.GetDirectoryName(dir),sha=Expected();
  if(Path.GetFileName(exe)!="hoja-board-native-candidate.exe"||Path.GetFileName(dir)!=sha||Path.GetFileName(parent)!="multigame-native-broker")throw new IOException("Broker path mismatch");
  Plain(Path.GetDirectoryName(parent));Plain(parent);Plain(dir);Plain(exe);using(var f=File.OpenRead(exe))if(Hash(f)!=sha)throw new IOException("Broker content mismatch");
 }
}
