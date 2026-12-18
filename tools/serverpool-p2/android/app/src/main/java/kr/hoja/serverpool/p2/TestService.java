package kr.hoja.serverpool.p2;
import android.app.*;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.*;
import java.io.File;
import java.io.InputStream;
import java.lang.Process;

/** Debug-only process owner: private state, no Supabase and no release app access. */
public final class TestService extends Service {
 private volatile Process child;private volatile boolean stopping;private PowerManager.WakeLock wake;
 private Thread worker;
 @Override public IBinder onBind(Intent i){return null;}
 @Override public void onCreate(){super.onCreate();getSystemService(NotificationManager.class).createNotificationChannel(new NotificationChannel("hoja-p2","HOJA P2 시험",NotificationManager.IMPORTANCE_LOW));}
 @Override public int onStartCommand(Intent i,int flags,int startId){
  if(i==null){stopSelf();return START_NOT_STICKY;}
  Notification n=new Notification.Builder(this,"hoja-p2").setSmallIcon(android.R.drawable.ic_menu_info_details).setContentTitle("HOJA P2 시험 서버").setContentText("실제 학생 데이터 없이 연결을 검증합니다.").setOngoing(true).build();
  if(Build.VERSION.SDK_INT>=29)startForeground(28800,n,ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE);else startForeground(28800,n);
  if(worker!=null)return START_NOT_STICKY;
  final String ip=i.getStringExtra("ip");stopping=false;
  worker=new Thread(()->{
   try{
    PowerManager pm=getSystemService(PowerManager.class);wake=pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK,"HOJA:P2-test");wake.setReferenceCounted(false);wake.acquire(3600000L);
    File dir=getFilesDir();File executable=new File(getApplicationInfo().nativeLibraryDir,"libhoja_server.so");File config=new File(dir,"serverpool-test-config.json");
    ProcessBuilder pb=new ProcessBuilder(executable.getAbsolutePath(),"-role","mac","-ip",ip,"-port","28771","-student-port","28772","-no-open","-rt-test-url","http://127.0.0.1:28775");
    pb.directory(dir);pb.environment().put("HOME",dir.getAbsolutePath());pb.environment().put("XDG_CONFIG_HOME",dir.getAbsolutePath());pb.environment().put("HOJA_POOL_DEV_CONFIG",config.getAbsolutePath());pb.redirectErrorStream(true);
    if(stopping)return;Process p=pb.start();child=p;if(stopping){p.destroyForcibly();return;}
    // Drain without logging server output: it may contain a temporary local admin URL.
    try(InputStream input=p.getInputStream()){byte[] buf=new byte[4096];while(input.read(buf)!=-1){}}
    p.waitFor();
   }catch(Exception e){if(!stopping)android.util.Log.w("HojaP2","test server failed: "+e.getClass().getSimpleName());}
   finally{child=null;PowerManager.WakeLock w=wake;wake=null;if(w!=null&&w.isHeld())w.release();new Handler(Looper.getMainLooper()).post(this::stopSelf);}
  },"hoja-p2-server");worker.start();return START_NOT_STICKY;
 }
 @Override public void onDestroy(){stopping=true;Process p=child;if(p!=null)p.destroyForcibly();PowerManager.WakeLock w=wake;wake=null;if(w!=null&&w.isHeld())w.release();stopForeground(STOP_FOREGROUND_REMOVE);super.onDestroy();}
}
