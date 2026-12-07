using System;using System.IO;using System.Reflection;using System.Text;using System.Collections.Generic;using System.Web.Script.Serialization;
class BookRequestTest{
 static void Check(bool b,string reason){if(!b)throw new Exception(reason);}
 static int Main(string[] args){
  var a=Assembly.LoadFrom(args[0]);var t=a.GetType("NativeReadServer",true);
  string root=args[1];Directory.CreateDirectory(root);File.WriteAllText(Path.Combine(root,"field-pilot.flag"),"1");File.WriteAllText(Path.Combine(root,"field-book-live.flag"),"1");
  t.GetField("labRoot",BindingFlags.Static|BindingFlags.NonPublic).SetValue(null,root);
  var method=t.GetMethod("BookOpen",BindingFlags.Static|BindingFlags.NonPublic);
  var j=new JavaScriptSerializer();
  Action<string,string,bool,bool> test=(id,url,interactive,expected)=>{
   var q=new{url=url,id=id,title="Test",openId="",interactive=interactive,pages=4095,start=1,saved=0,layout=new{vw=1280,vh=720,x=0,y=0,w=1280,h=720,visible=1,immersive=1}};
   bool ok;try{method.Invoke(null,new object[]{Encoding.ASCII.GetBytes(Convert.ToBase64String(Encoding.UTF8.GetBytes(j.Serialize(q))))});ok=true;}catch(TargetInvocationException ex){if(!(ex.InnerException is FormatException))throw;ok=false;}
   Check(ok==expected,url);
  };
  test("OTHER","https://www.canva.com/design/OTHER/KEY/edit",true,true);
  test("DAHbOZ_XOJI","https://canva.link/9qxk3zuhh93ts2s",true,true);
  test("WRONG","https://www.canva.com/design/OTHER/KEY/edit",true,false);
  test("OTHER","https://www.canva.com/design/OTHER/KEY/view?embed",false,false);
  test("OTHER","https://www.canva.com/design/OTHER/KEY/edit?embed",true,false);
  test("OTHER","https://evil.example/design/OTHER/KEY/edit",true,false);
  test("OTHER","https://canva.link/9qxk3zuhh93ts2s",true,false);
  Console.WriteLine("PASS actual native server edit-only request validation and Almond compatibility");return 0;
 }
}
