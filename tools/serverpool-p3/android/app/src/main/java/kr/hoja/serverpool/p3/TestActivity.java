package kr.hoja.serverpool.p3;
import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.os.Build;
import android.widget.TextView;
import java.net.Inet4Address;
import java.net.InetAddress;

/** Explicit ADB-driven, isolated test activity; does not operate the production package. */
public final class TestActivity extends Activity {
 @Override public void onCreate(Bundle state){
  super.onCreate(state);TextView t=new TextView(this);t.setText("HOJA 서버풀 P2 시험 전용");setContentView(t);
  Intent in=getIntent();String action=in.getAction();
  if("kr.hoja.serverpool.p3.STOP".equals(action)){stopService(new Intent(this,TestService.class));finish();return;}
  if(!"kr.hoja.serverpool.p3.START".equals(action)){finish();return;}
  String ip=in.getStringExtra("ip");
  try{
   if(ip==null||!ip.matches("[0-9.]{7,15}"))throw new IllegalArgumentException();
   InetAddress addr=InetAddress.getByName(ip);if(!(addr instanceof Inet4Address)||!addr.isSiteLocalAddress())throw new IllegalArgumentException();
   Intent svc=new Intent(this,TestService.class).putExtra("ip",ip);
   if(Build.VERSION.SDK_INT>=26)startForegroundService(svc);else startService(svc);
  }catch(Exception ex){android.util.Log.w("HojaP3","test start rejected");}
  finish();
 }
}
