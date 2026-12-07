using System;using System.Drawing;using System.Reflection;
class GeometryTest{
 static void Main(string[] a){
  var asm=Assembly.LoadFrom(a[0]);var t=asm.GetType("NativeBoardLaunch",true);var m=t.GetMethod("ChooseBoardArea",BindingFlags.Static|BindingFlags.NonPublic);
  var full=new Rectangle(-1920,0,1920,1080);
  foreach(var work in new[]{full,new Rectangle(-1920,0,1920,1040),new Rectangle(-1870,0,1870,1080),new Rectangle(-1920,40,1920,1040),new Rectangle(-1920,0,1870,1080)}){
   if((Rectangle)m.Invoke(null,new object[]{full,work,false})!=work||(Rectangle)m.Invoke(null,new object[]{full,work,true})!=full)throw new Exception("monitor geometry");
  }
  if((Rectangle)m.Invoke(null,new object[]{full,Rectangle.Empty,false})!=full)throw new Exception("fallback");
  Console.WriteLine("PASS compiled native geometry: no taskbar, four edges, negative monitor coordinates, full media, fallback");
 }
}
