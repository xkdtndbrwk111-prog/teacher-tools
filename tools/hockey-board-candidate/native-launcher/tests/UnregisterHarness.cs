// UNREGISTER-THIS-PC: HojaBoardSetup.DeleteRegistration on a scratch trial root.
// Compiled with dual-native-pair-dialog.cs + native-webview-pipe.cs (csc v4).
// Checks: only registration files go; settings, other files and the student
// data folder stay; a held profile lock (running broker) deletes nothing; a
// linked profile is refused; %USERPROFILE%\.android is not touched.
using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;

static class UnregisterHarness {
 static int fails;
 static void Check(bool ok,string what){if(!ok){fails++;Console.WriteLine("FAIL "+what);}}
 static string Snapshot(string dir){
  if(!Directory.Exists(dir))return "absent";
  return String.Join("|",new DirectoryInfo(dir).GetFiles().OrderBy(f=>f.Name).Select(f=>f.Name+":"+f.Length+":"+f.LastWriteTimeUtc.Ticks));
 }
 static string NewRoot(){
  string r=Path.Combine(Path.GetTempPath(),"hoja-unreg-"+Guid.NewGuid().ToString("N"));
  string p=Path.Combine(r,"dual-native-profile");Directory.CreateDirectory(p);
  Directory.CreateDirectory(Path.Combine(r,"local","TeacherToolsLocal"));
  File.WriteAllText(Path.Combine(r,"local","TeacherToolsLocal","seating.json"),"{}");
  foreach(var n in HojaBoardSetup.RegistrationFiles)File.WriteAllText(Path.Combine(p,n),"x");
  File.WriteAllText(Path.Combine(p,"intent-rebind-0a1b2c.dat"),"x");
  File.WriteAllText(Path.Combine(p,"transport-tuning.json"),"{}");
  File.WriteAllText(Path.Combine(p,"keep-me.txt"),"x");
  return r;
 }
 static int Main(){
  string android=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.UserProfile),".android");
  string before=Snapshot(android);
  // 1. Paired profile -> registration files removed, everything else kept.
  string r=NewRoot(),p=Path.Combine(r,"dual-native-profile");
  Check(HojaBoardSetup.Paired(r),"fixture paired");
  Check(HojaBoardSetup.RegistrationPaths(r).Count==HojaBoardSetup.RegistrationFiles.Length+1,"paths listed");
  Check(HojaBoardSetup.DeleteRegistration(r)==null,"delete ok");
  Check(!HojaBoardSetup.Paired(r),"not paired after");
  foreach(var n in HojaBoardSetup.RegistrationFiles)Check(!File.Exists(Path.Combine(p,n)),"removed "+n);
  Check(!File.Exists(Path.Combine(p,"intent-rebind-0a1b2c.dat")),"rebind archive removed");
  Check(File.Exists(Path.Combine(p,"transport-tuning.json"))&&File.Exists(Path.Combine(p,"keep-me.txt")),"other profile files kept");
  Check(File.Exists(Path.Combine(r,"local","TeacherToolsLocal","seating.json")),"class data kept");
  Check(HojaBoardSetup.DeleteRegistration(r)=="NONE","second run NONE");
  // 2. Broker running (profile lock held) -> nothing deleted.
  string r2=NewRoot(),p2=Path.Combine(r2,"dual-native-profile");
  using(new FileStream(Path.Combine(p2,"native-owner.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None)){
   Check(HojaBoardSetup.DeleteRegistration(r2)=="PROFILE_LOCK","lock held -> PROFILE_LOCK");
  }
  foreach(var n in HojaBoardSetup.RegistrationFiles)Check(File.Exists(Path.Combine(p2,n)),"kept under lock "+n);
  // 3. No profile -> NONE.
  string r3=Path.Combine(Path.GetTempPath(),"hoja-unreg-"+Guid.NewGuid().ToString("N"));Directory.CreateDirectory(r3);
  Check(HojaBoardSetup.DeleteRegistration(r3)=="NONE","no profile NONE");
  // 4. Linked profile (junction to another folder) -> refused, target kept.
  string r4=Path.Combine(Path.GetTempPath(),"hoja-unreg-"+Guid.NewGuid().ToString("N"));Directory.CreateDirectory(r4);
  string target=Path.Combine(r4,"elsewhere");Directory.CreateDirectory(target);File.WriteAllText(Path.Combine(target,"board.dat"),"x");File.WriteAllText(Path.Combine(target,"dual.dat"),"x");
  var mk=System.Diagnostics.Process.Start(new System.Diagnostics.ProcessStartInfo("cmd.exe","/c mklink /J \""+Path.Combine(r4,"dual-native-profile")+"\" \""+target+"\""){UseShellExecute=false,CreateNoWindow=true,RedirectStandardOutput=true});
  mk.WaitForExit();
  if(Directory.Exists(Path.Combine(r4,"dual-native-profile"))){
   Check(HojaBoardSetup.DeleteRegistration(r4)=="UNREGISTER_FAILED","linked profile refused");
   Check(File.Exists(Path.Combine(target,"board.dat")),"link target untouched");
  }else Check(false,"junction fixture");
  // 5. The user's own adb key folder is unchanged.
  Check(Snapshot(android)==before,"%USERPROFILE%\\.android unchanged");
  foreach(var d in new[]{r,r2,r3})try{Directory.Delete(d,true);}catch{}
  try{Directory.Delete(Path.Combine(r4,"dual-native-profile"));Directory.Delete(r4,true);}catch{}
  if(fails>0){Console.WriteLine("HOJA_RESULT UNREGISTER-THIS-PC FAIL "+fails);return 1;}
  Console.WriteLine("HOJA_RESULT UNREGISTER-THIS-PC PASS registration_files_only_lock_held_nothing_linked_refused_user_android_untouched");
  return 0;
 }
}
