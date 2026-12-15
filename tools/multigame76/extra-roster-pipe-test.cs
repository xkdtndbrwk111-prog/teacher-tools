using System;
using System.Collections.Generic;
using System.Reflection;
using System.Runtime.Serialization;
internal static class ExtraRosterPipeTest {
 static Dictionary<string,object> Args(string game,int n,int ms,bool linked){
  var a=new Dictionary<string,object>{{"game",game},{"seats",n},{"durationMs",ms}};
  if(linked){var rows=new List<object>();for(int i=0;i<n;i++)rows.Add(new Dictionary<string,object>{{"number",i+3},{"name","가상학생"}});a.Add("roster",new Dictionary<string,object>{{"classId","class-a"},{"students",rows}});}return a;
 }
 static void Check(bool b){if(!b)throw new Exception("allowlist gate");}
 public static void Main(){
  var p=(HojaNativePipe)FormatterServices.GetUninitializedObject(typeof(HojaNativePipe));
  var f=typeof(HojaNativePipe).GetField("dualTrial",BindingFlags.Instance|BindingFlags.NonPublic);var m=typeof(HojaNativePipe).GetMethod("Allowed",BindingFlags.Instance|BindingFlags.NonPublic);
  Func<string,Dictionary<string,object>,bool> allowed=(op,a)=>(bool)m.Invoke(p,new object[]{op,a});
  foreach(bool dual in new[]{false,true}){f.SetValue(p,dual);
#if NATIVE_EXTRA_ROSTER_TRIAL
   bool expected=dual;
#else
   bool expected=false;
#endif
   foreach(bool linked in new[]{false,true}){string op=linked?"open-linked":"open";
    Check(allowed(op,Args("infinite-stairs",30,40000,linked))==expected);
    Check(allowed(op,Args("fish-bread",2,120000,linked))==expected);
    Check(allowed(op,Args("fish-bread",4,120000,linked))==expected);
    Check(allowed(op,Args("dance",2,63000,linked))==expected);
    Check(!allowed(op,Args("fish-bread",3,120000,linked)));
    Check(!allowed(op,Args("dance",4,63000,linked)));
    Check(!allowed(op,Args("infinite-stairs",31,40000,linked)));
    Check(!allowed(op,Args("infinite-stairs",2,41000,linked)));
   }
   Check(allowed("open-linked",Args("puzzle-bubble",2,90000,true)));
   Check(allowed("open-linked",Args("air-hockey",2,90000,true))==dual);
   var bad=Args("fish-bread",2,120000,true);((Dictionary<string,object>)((List<object>)((Dictionary<string,object>)bad["roster"])["students"])[1])["number"]=3;Check(!allowed("open-linked",bad));
   Check(!allowed("arbitrary",Args("dance",2,63000,true)));
  }Console.WriteLine("EXTRA_PIPE_ALLOWLIST_PASS");
 }
}