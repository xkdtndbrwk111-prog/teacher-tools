package kr.hoja.serverpool.p3;
import android.app.*;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.ServiceInfo;
import android.os.*;
import java.io.File;
import java.io.FileWriter;
import java.io.InputStream;
import java.lang.Process;
import java.nio.file.Files;
import org.json.JSONObject;

/** Debug-only process owner: private state, no Supabase and no release app access. */
public final class TestService extends Service {
 private volatile Process child;private volatile boolean stopping;private PowerManager.WakeLock wake;
 private Thread worker;
 @Override public IBinder onBind(Intent i){return null;}
 @Override public void onCreate(){super.onCreate();getSystemService(NotificationManager.class).createNotificationChannel(new NotificationChannel("hoja-p3","HOJA P3 시험",NotificationManager.IMPORTANCE_LOW));}
 @Override public int onStartCommand(Intent i,int flags,int startId){
  if(i==null){stopSelf();return START_NOT_STICKY;}
  Notification n=new Notification.Builder(this,"hoja-p3").setSmallIcon(android.R.drawable.ic_menu_info_details).setContentTitle("HOJA P3 시험 서버").setContentText("실제 학생 데이터 없이 연결을 검증합니다.").setOngoing(true).build();
  if(Build.VERSION.SDK_INT>=29)startForeground(28800,n,ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE);else startForeground(28800,n);
  if(worker!=null)return START_NOT_STICKY;
  final String ip=i.getStringExtra("ip");stopping=false;
  worker=new Thread(()->{
   try{
    PowerManager pm=getSystemService(PowerManager.class);wake=pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK,"HOJA:P3-test");wake.setReferenceCounted(false);wake.acquire(10800000L);
    File dir=getFilesDir();File executable=new File(getApplicationInfo().nativeLibraryDir,"libhoja_server.so");File config=new File(dir,"serverpool-test-config.json");
    ProcessBuilder pb=new ProcessBuilder(executable.getAbsolutePath(),"-ip",ip,"-config",config.getAbsolutePath());
    pb.directory(dir);pb.environment().put("HOME",dir.getAbsolutePath());pb.environment().put("XDG_CONFIG_HOME",dir.getAbsolutePath());pb.environment().put("HOJA_POOL_DEV_CONFIG",config.getAbsolutePath());pb.redirectErrorStream(true);
    if(stopping)return;Process p=pb.start();child=p;if(stopping){p.destroyForcibly();return;}
    new Thread(()->sampleResources(p),"hoja-p3-resources").start();
    // Drain without logging server output: it may contain a temporary local admin URL.
    try(InputStream input=p.getInputStream()){byte[] buf=new byte[4096];while(input.read(buf)!=-1){}}
    p.waitFor();
   }catch(Exception e){if(!stopping)android.util.Log.w("HojaP3","test server failed: "+e.getClass().getSimpleName());}
   finally{child=null;PowerManager.WakeLock w=wake;wake=null;if(w!=null&&w.isHeld())w.release();new Handler(Looper.getMainLooper()).post(this::stopSelf);}
  },"hoja-p3-server");worker.start();return START_NOT_STICKY;
 }
 private static String read(String path) throws Exception{return new String(Files.readAllBytes(new File(path).toPath()),java.nio.charset.StandardCharsets.UTF_8);}
 private int serverPid() throws Exception{
  File[] entries=new File("/proc").listFiles();if(entries==null)throw new Exception("proc unavailable");
  for(File entry:entries)try{
   if(!entry.getName().matches("[0-9]+"))continue;
   String stat=read(entry+"/stat");String[] fields=stat.substring(stat.lastIndexOf(')')+2).split(" ");
   if(Integer.parseInt(fields[1])==android.os.Process.myPid()&&read(entry+"/cmdline").contains("libhoja_server.so"))return Integer.parseInt(entry.getName());
  }catch(Exception ignored){}
  throw new Exception("test server process unavailable");
 }
 private void sampleResources(Process p){
  while(!stopping && p.isAlive()){
   try{
    Intent battery=registerReceiver(null,new IntentFilter(Intent.ACTION_BATTERY_CHANGED));
    JSONObject row=new JSONObject();row.put("epoch_ms",System.currentTimeMillis());row.put("elapsed_ms",SystemClock.elapsedRealtime());
    row.put("plugged",battery.getIntExtra(BatteryManager.EXTRA_PLUGGED,-1));row.put("battery_status",battery.getIntExtra(BatteryManager.EXTRA_STATUS,-1));row.put("battery_level",battery.getIntExtra(BatteryManager.EXTRA_LEVEL,-1));row.put("temperature_tenths_c",battery.getIntExtra(BatteryManager.EXTRA_TEMPERATURE,-1));
    row.put("interactive",getSystemService(PowerManager.class).isInteractive());row.put("wake_lock_held",wake!=null&&wake.isHeld());
    int pid=serverPid();row.put("app_stat",read("/proc/self/stat").trim());row.put("server_stat",read("/proc/"+pid+"/stat").trim());
    row.put("app_status",read("/proc/self/status").replaceAll("(?m)^(?!VmRSS:|Threads:).*(\\R|$)",""));
    row.put("server_status",read("/proc/"+pid+"/status").replaceAll("(?m)^(?!VmRSS:|Threads:).*(\\R|$)",""));
    try(FileWriter f=new FileWriter(new File(getFilesDir(),"p3-telemetry.jsonl"),true)){f.write(row.toString()+"\n");}
   }catch(Exception e){android.util.Log.w("HojaP3","resource sample failed: "+e.getClass().getSimpleName());}
   try{Thread.sleep(5000);}catch(InterruptedException e){Thread.currentThread().interrupt();return;}
  }
 }
 @Override public void onDestroy(){stopping=true;Process p=child;if(p!=null)p.destroyForcibly();PowerManager.WakeLock w=wake;wake=null;if(w!=null&&w.isHeld())w.release();stopForeground(STOP_FOREGROUND_REMOVE);super.onDestroy();}
}
