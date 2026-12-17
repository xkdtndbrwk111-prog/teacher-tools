using System;
using System.Drawing;
using System.IO;
internal static class TeacherQrBitmapTest {
    static void Check(bool ok){if(!ok)throw new Exception("bitmap mismatch");}
    static void Main(string[] args){
        string[] rows=File.ReadAllLines(args[0]);int scale=8,n=rows.Length;
        using(Bitmap bmp=TeacherQrBitmap.Create(rows,scale)){
            Check(bmp.Width==(n+8)*scale&&bmp.Height==bmp.Width);
            for(int y=0;y<n+8;y++)for(int x=0;x<n+8;x++){
                bool dark=y>=4&&y<n+4&&x>=4&&x<n+4&&rows[y-4][x-4]=='1';
                Check(bmp.GetPixel(x*scale+scale/2,y*scale+scale/2).ToArgb()==(dark?Color.Black:Color.White).ToArgb());
            }
        }
        bool rejected=false;try{TeacherQrBitmap.Create(new string[]{"1"},scale);}catch(ArgumentException){rejected=true;}
        Check(rejected);Console.WriteLine("PASS native QR bitmap exact matrix and quiet zone");
    }
}
