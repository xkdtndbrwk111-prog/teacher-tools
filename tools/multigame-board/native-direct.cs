// Inject inside pinned NativeReadServer only under HOJA_MULTIGAME_TEST.
// No production route, discovery, new listener, process ownership or LAN admin exposure.
#if HOJA_MULTIGAME_TEST
 static readonly SemaphoreSlim MultiSlots=new SemaphoreSlim(2,2);
 static readonly Dictionary<string,string> MultiPaths=new Dictionary<string,string>(StringComparer.Ordinal){
  {"/api/multigame/status","teacher-status"},{"/api/multigame/setup","setup"},
  {"/api/multigame/invitations","invitations"},{"/api/multigame/start","prepare"},
  {"/api/multigame/release","release"},{"/api/multigame/results","results"}
 };
 // The operator configures one exact private student endpoint for this isolated lab.
 static bool MultiStudentBase(string value){
  var m=Regex.Match(value??"",@"\Ahttp://([0-9]{1,3})\.([0-9]{1,3})\.([0-9]{1,3})\.([0-9]{1,3}):([0-9]{1,5})/\z");
  if(!m.Success)return false;
  int[] parts=new int[5];for(int i=0;i<5;i++){if(!Int32.TryParse(m.Groups[i+1].Value,NumberStyles.None,CultureInfo.InvariantCulture,out parts[i])||parts[i].ToString(CultureInfo.InvariantCulture)!=m.Groups[i+1].Value||parts[i]>(i==4?65535:255))return false;}
  return parts[4]>=1024&&(parts[0]==10||parts[0]==172&&parts[1]>=16&&parts[1]<=31||parts[0]==192&&parts[1]==168);
 }
 static void MultigameDirect(Stream s,string path,string method,string site,string origin,byte[] payload){
  string expected="http://127.0.0.1:"+Port, alternate="http://localhost:"+Port;
  if(!coinWrites||!File.Exists(Path.Combine(labRoot,"multigame-direct-test.flag"))){Json(s,"404 Not Found","{\"error\":\"test bridge disabled\"}");return;}
  if(method!="POST"||site!="same-origin"||(origin!=expected&&origin!=alternate)){Json(s,"403 Forbidden","{\"error\":\"forbidden\"}");return;}
  if(path=="/api/multigame/display"){MultiDisplay(s,payload);return;}
  string action;
  if(!MultiPaths.TryGetValue(path,out action)){Json(s,"404 Not Found","{\"error\":\"unknown operation\"}");return;}
  if(payload.Length==0||payload.Length>(action=="setup"?65536:4096)){Json(s,"400 Bad Request","{\"error\":\"request size\"}");return;}
  try{if(Obj(Serializer().DeserializeObject(Utf8.GetString(payload)))==null)throw new FormatException();}
  catch(ArgumentException){Json(s,"400 Bad Request","{\"error\":\"invalid JSON\"}");return;}
  catch(FormatException){Json(s,"400 Bad Request","{\"error\":\"invalid JSON\"}");return;}
  catch(InvalidOperationException){Json(s,"400 Bad Request","{\"error\":\"invalid JSON\"}");return;}
  int port;string token=Environment.GetEnvironmentVariable("HOJA_TEST_GAME_TOKEN")??"";
  if(!Int32.TryParse(Environment.GetEnvironmentVariable("HOJA_TEST_GAME_PORT"),NumberStyles.None,CultureInfo.InvariantCulture,out port)||port<1024||port>65535||port==Port||!Regex.IsMatch(token,"^[a-f0-9]{48}$")){Json(s,"503 Service Unavailable","{\"error\":\"local game bridge not configured\"}");return;}
  if(!MultiSlots.Wait(0)){Json(s,"503 Service Unavailable","{\"error\":\"game bridge busy\"}");return;}
  try{
   var request=(HttpWebRequest)WebRequest.Create("http://127.0.0.1:"+port+"/api/admin/"+action);
   request.Method="POST";request.ContentType="application/json";request.Headers["Authorization"]="Bearer "+token;
   request.Proxy=null;request.AllowAutoRedirect=false;request.Timeout=3000;request.ReadWriteTimeout=3000;request.KeepAlive=false;request.ContentLength=payload.Length;
   HttpWebResponse response;
   try{using(var w=request.GetRequestStream()){w.Write(payload,0,payload.Length);}response=(HttpWebResponse)request.GetResponse();}
   catch(WebException e){response=e.Response as HttpWebResponse;if(response==null){Json(s,"503 Service Unavailable","{\"error\":\"game server unavailable\"}");return;}}
   using(response){
    int code=(int)response.StatusCode;
    if(code!=200&&code!=400&&code!=403&&code!=409&&code!=503){Json(s,"502 Bad Gateway","{\"error\":\"unexpected game response\"}");return;}
    if(response.ContentLength>2097152){Json(s,"502 Bad Gateway","{\"error\":\"game response too large\"}");return;}
    using(var input=response.GetResponseStream())using(var body=new MemoryStream()){
     byte[] buf=new byte[8192];int n;
     while((n=input.Read(buf,0,buf.Length))>0){if(body.Length+n>2097152){Json(s,"502 Bad Gateway","{\"error\":\"game response too large\"}");return;}body.Write(buf,0,n);}
     var obj=Obj(Serializer().DeserializeObject(Utf8.GetString(body.ToArray())));
     if(obj==null)throw new FormatException();
     // Never expose upstream response headers, credential or arbitrary destination.
     if(code==200&&action=="teacher-status"){
      string lan=Environment.GetEnvironmentVariable("HOJA_TEST_STUDENT_BASE")??"";
      if(lan.Length==0){obj["studentBase"]="http://127.0.0.1:"+port+"/";obj["fieldLan"]=false;}
      else{
       object claimed;
       if(!MultiStudentBase(lan)||!obj.TryGetValue("studentBase",out claimed)||!(claimed is string)||(string)claimed!=lan){Json(s,"502 Bad Gateway","{\"error\":\"student endpoint mismatch\"}");return;}
       obj["studentBase"]=lan;obj["fieldLan"]=true;
      }
     }
     string reason=code==200?"200 OK":code==400?"400 Bad Request":code==403?"403 Forbidden":code==409?"409 Conflict":"503 Service Unavailable";
     Reply(s,reason,"application/json; charset=utf-8",Utf8.GetBytes(Serializer().Serialize(obj)));
    }
   }
  }catch(Exception e){if(!(e is IOException||e is WebException||e is ArgumentException||e is InvalidOperationException||e is FormatException))throw;Json(s,"502 Bad Gateway","{\"error\":\"game bridge response failed\"}");}
  finally{MultiSlots.Release();}
 }
 // One native subscriber per process; browser sees only the bounded aggregate projection.
 static readonly object DisplayGate=new object();
 static bool DisplayStarted;
 static string DisplaySnapshot;
 static long DisplaySeen;
 static string DisplayFailure="initializing";
 static void DisplayReason(string v){lock(DisplayGate){DisplayFailure=v;}}
 static long DisplayTick(){return Stopwatch.GetTimestamp();}
 static void DisplayClear(){lock(DisplayGate){DisplaySnapshot=null;DisplaySeen=0;}}
 static void MultiDisplay(Stream s,byte[] payload){
  string endpoint=Environment.GetEnvironmentVariable("HOJA_TEST_DISPLAY_BASE")??"";
  string token=Environment.GetEnvironmentVariable("HOJA_TEST_DISPLAY_TOKEN")??"";
  string pin=Environment.GetEnvironmentVariable("HOJA_TEST_DISPLAY_PIN")??"";
  if(payload.Length!=2||Utf8.GetString(payload)!="{}"){Json(s,"400 Bad Request","{\"error\":\"display request\"}");return;}
  if(!endpoint.StartsWith("https://",StringComparison.Ordinal)||!MultiStudentBase("http://"+endpoint.Substring(8))||!Regex.IsMatch(token,@"\A[a-f0-9]{48}\z")||!Regex.IsMatch(pin,@"\A[a-f0-9]{64}\z")||token==(Environment.GetEnvironmentVariable("HOJA_TEST_GAME_TOKEN")??"")){
   Json(s,"200 OK","{\"connection\":\"disabled\",\"snapshot\":null}");return;
  }
  string value=null,reason;
  lock(DisplayGate){
   if(!DisplayStarted){DisplayStarted=true;var worker=new Thread(()=>DisplayLoop(endpoint,token,pin));worker.IsBackground=true;worker.Start();}
   if(DisplaySnapshot!=null&&(DisplayTick()-DisplaySeen)/(double)Stopwatch.Frequency<=7.0)value=DisplaySnapshot;
   reason=DisplayFailure;
  }
  Json(s,"200 OK",value==null?"{\"connection\":\"offline\",\"snapshot\":null,\"diagnostic\":\""+reason+"\"}":"{\"connection\":\"live\",\"snapshot\":"+value+"}");
 }
 static void DisplayLoop(string endpoint,string token,string pin){
  // Legacy .NET Framework defaults can otherwise negotiate TLS 1.0; P5 requires >=1.2.
  ServicePointManager.SecurityProtocol=ServicePointManager.SecurityProtocol|SecurityProtocolType.Tls12;
  while(true){
   try{
    DisplayReason("connecting");
    var req=(HttpWebRequest)WebRequest.Create(endpoint+"display/v1/events?hz=1");
    req.Method="GET";req.Proxy=null;req.AllowAutoRedirect=false;req.Timeout=4000;req.ReadWriteTimeout=7000;req.KeepAlive=false;
    req.Headers["Authorization"]="Bearer "+token;
    req.ServerCertificateValidationCallback=(sender,cert,chain,errors)=>{
     if(cert==null||(errors&System.Net.Security.SslPolicyErrors.RemoteCertificateNotAvailable)!=0){DisplayReason("certificate_missing");return false;}
     if((errors&System.Net.Security.SslPolicyErrors.RemoteCertificateNameMismatch)!=0){DisplayReason("certificate_ip_mismatch");return false;}
     using(var c=new System.Security.Cryptography.X509Certificates.X509Certificate2(cert)){bool valid=DateTime.UtcNow>=c.NotBefore.ToUniversalTime()&&DateTime.UtcNow<=c.NotAfter.ToUniversalTime()&&Sha(c.RawData)==pin;DisplayReason(valid?"certificate_ok":"certificate_pin_or_date");return valid;}
    };
    using(var res=(HttpWebResponse)req.GetResponse()){
     if(res.StatusCode!=HttpStatusCode.OK||!res.ContentType.StartsWith("text/event-stream",StringComparison.OrdinalIgnoreCase)){DisplayReason("invalid_response");throw new IOException("display response");}
     DisplayReason("stream_open");
     using(var input=res.GetResponseStream())using(var line=new MemoryStream()){
      if(input.CanTimeout)input.ReadTimeout=7000;
      int b;string pending=null;
      while((b=input.ReadByte())>=0){
       if(b!=10){if(line.Length>=262144)throw new IOException("display line limit");line.WriteByte((byte)b);continue;}
       string text=Utf8.GetString(line.ToArray()).TrimEnd('\r');line.SetLength(0);
       if(text.StartsWith("data: ",StringComparison.Ordinal)){
        if(pending!=null)throw new FormatException();
        var obj=Obj(Serializer().DeserializeObject(text.Substring(6)));
        if(obj==null||Convert.ToInt32(Val(obj,"schema"))!=1||Arr(Val(obj,"matches")).Length>10)throw new FormatException();
        pending=Serializer().Serialize(obj);
       }else if(text.Length==0){
        if(pending!=null){lock(DisplayGate){DisplaySnapshot=pending;DisplaySeen=DisplayTick();DisplayFailure="stream_live";}pending=null;}
       }else if(text==": heartbeat"){lock(DisplayGate){if(DisplaySnapshot!=null)DisplaySeen=DisplayTick();}}
       else throw new FormatException();
      }
     }
    }
   }catch(Exception e){if(!(e is IOException||e is WebException||e is ArgumentException||e is InvalidOperationException||e is FormatException||e is OverflowException||e is System.Security.Authentication.AuthenticationException))throw;
    lock(DisplayGate){if(!DisplayFailure.StartsWith("certificate_",StringComparison.Ordinal)||DisplayFailure=="certificate_ok"){var w=e as WebException;DisplayFailure=w==null?"stream_"+e.GetType().Name:"http_"+w.Status.ToString();}}
   }
   DisplayClear();Thread.Sleep(1000);
  }
 }
#endif
