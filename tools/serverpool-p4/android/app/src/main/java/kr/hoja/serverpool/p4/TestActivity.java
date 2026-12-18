package kr.hoja.serverpool.p4;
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
  super.onCreate(state);TextView t=new TextView(this);t.setText("HOJA 서버풀 P4 시험 전용");setContentView(t);
  Intent in=getIntent();String action=in.getAction();
  if("kr.hoja.serverpool.p4.STOP".equals(action)){stopService(new Intent(this,TestService.class));finish();return;}
  if(!"kr.hoja.serverpool.p4.START".equals(action)){finish();return;}
  int size=in.getIntExtra("size",0);
  try{
   if(size!=10&&size!=20&&size!=30&&size!=40&&size!=60)throw new IllegalArgumentException();
   Intent svc=new Intent(this,TestService.class).putExtra("size",size);
   if(Build.VERSION.SDK_INT>=26)startForegroundService(svc);else startService(svc);
  }catch(Exception ex){android.util.Log.w("HojaP4","test start rejected");}
  finish();
 }
}
